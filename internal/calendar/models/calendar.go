package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/jkerp/erp/backend/db"
	calpayload "example.com/jkerp/erp/backend/internal/calendar/payloads"
	calresp "example.com/jkerp/erp/backend/internal/calendar/responses"
	"example.com/jkerp/erp/backend/utils"
)

// CalendarModel ...
type CalendarModel struct {
	cache utils.Cache
}

// NewCalendarModel ...
func NewCalendarModel(cache utils.Cache) *CalendarModel {
	return &CalendarModel{cache: cache}
}

// prefix ...
const (
	CalendarDayPrefixDetail = "calendar_day"
	CalendarDayPrefixList   = "calendar_days"
	CalendarYearPrefixList  = "calendar_years"
)

// sortDayCols ...
var sortDayCols = map[string]string{
	"date":       "d.date",
	"year":       "d.year",
	"month":      "d.month",
	"day":        "d.day",
	"created_at": "d.created_at",
	"updated_at": "d.updated_at",
}

// sortYearCols ...
var sortYearCols = map[string]string{
	"year":              "year",
	"total_days":        "total_days",
	"working_days":      "working_days",
	"holidays":          "holidays",
	"national_holidays": "national_holidays",
	"joint_leaves":      "joint_leaves",
}

// dayDetailKey ...
func dayDetailKey(date time.Time) string {
	return CalendarDayPrefixDetail + ":" + date.Format("2006-01-02")
}

// dayNameFromDOW ...
func dayNameFromDOW(d int) string {
	switch d {
	case 0:
		return "Minggu"
	case 1:
		return "Senin"
	case 2:
		return "Selasa"
	case 3:
		return "Rabu"
	case 4:
		return "Kamis"
	case 5:
		return "Jumat"
	case 6:
		return "Sabtu"
	default:
		return ""
	}
}

// GenerateYear ...
func (m CalendarModel) GenerateYear(ctx context.Context, year int) error {
	if year < 1900 || year > 2100 {
		return errors.New("invalid_year")
	}

	var exists bool
	if err := db.GetDB().Db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM sc_calendar.days
			WHERE year = $1
		)
	`, year).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return errors.New("year_already_generated")
	}

	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO sc_calendar.days (
			date,
			year,
			month,
			day,
			day_of_week,
			is_weekend,
			is_working_day,
			is_holiday,
			is_national_holiday,
			is_joint_leave,
			description,
			source,
			ref,
			created_at,
			updated_at
		)
		SELECT
			d::date                                AS date,
			EXTRACT(YEAR  FROM d)::int            AS year,
			EXTRACT(MONTH FROM d)::int            AS month,
			EXTRACT(DAY   FROM d)::int            AS day,
			EXTRACT(DOW   FROM d)::int            AS day_of_week,
			(EXTRACT(DOW FROM d)::int IN (0, 6))  AS is_weekend,
			CASE
				WHEN EXTRACT(DOW FROM d)::int IN (0, 6) THEN FALSE
				ELSE TRUE
			END                                   AS is_working_day,
			FALSE                                  AS is_holiday,
			FALSE                                  AS is_national_holiday,
			FALSE                                  AS is_joint_leave,
			''                                     AS description,
			'SYSTEM'                               AS source,
			''                                     AS ref,
			NOW(),
			NOW()
		FROM generate_series(
			make_date($1, 1, 1),
			make_date($1, 12, 31),
			interval '1 day'
		) AS d
	`, year)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	utils.InvalidateLists(m.cache, ctx, CalendarYearPrefixList)
	utils.InvalidateLists(m.cache, ctx, CalendarDayPrefixList)

	return nil
}

// GetYears ...
func (m CalendarModel) GetYears(ctx context.Context, qy calresp.YearQuery) (items []calresp.YearSummary, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}

	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(fmt.Sprintf("CAST(year AS TEXT) ILIKE $%d", len(args)+1), "%"+s+"%")
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	listKeyParts := []string{
		strings.TrimSpace(qy.Search),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		fmt.Sprint(qy.Page),
		fmt.Sprint(qy.PerPage),
	}
	kList := utils.ListKey(CalendarYearPrefixList, listKeyParts...)
	kCount := utils.CountListKey(CalendarYearPrefixList, listKeyParts...)

	var total int64
	if ok, _ := m.cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `SELECT COUNT(DISTINCT year) FROM sc_calendar.days` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.cache.SetJSON(ctx, kCount, total, utils.WithJitter(120*time.Second, 20))
	}

	usePagination := qy.Page != 0 || qy.PerPage != 0

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page:    qy.Page,
		PerPage: qy.PerPage,
		Sort:    qy.Sort,
		Order:   qy.Order,
	})
	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, sortYearCols, "year")

	var cached struct {
		Items []calresp.YearSummary
		Meta  utils.PageMeta
	}
	if ok, _ := m.cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
		SELECT
			year,
			COUNT(*)                                            AS total_days,
			COUNT(*) FILTER (WHERE is_working_day)             AS working_days,
			COUNT(*) FILTER (WHERE is_holiday)                 AS holidays,
			COUNT(*) FILTER (WHERE is_national_holiday)        AS national_holidays,
			COUNT(*) FILTER (WHERE is_joint_leave)             AS joint_leaves
		FROM sc_calendar.days
	` + ws + `
		GROUP BY year
		ORDER BY ` + col + ` ` + dir

	if usePagination {
		sqlList += `
		LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)
	}

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.cache.SetJSON(ctx, kList, struct {
		Items []calresp.YearSummary
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(60*time.Second, 20))

	return items, meta, nil
}

// GetDay ...
func (m CalendarModel) GetDay(ctx context.Context, date time.Time) (calresp.Day, error) {
	key := dayDetailKey(date)
	var one calresp.Day
	if ok, _ := m.cache.GetJSON(ctx, key, &one); ok && !one.Date.IsZero() {
		if one.DayName == "" {
			one.DayName = dayNameFromDOW(one.DayOfWeek)
		}
		return one, nil
	}

	q := `
		SELECT
			date,
			year,
			month,
			day,
			day_of_week,
			is_weekend,
			is_working_day,
			is_holiday,
			is_national_holiday,
			is_joint_leave,
			description,
			source,
			ref,
			created_at,
			updated_at
		FROM sc_calendar.days
		WHERE date = $1
		LIMIT 1
	`

	var list []calresp.Day
	if _, err := db.GetDB().Select(&list, q, date); err != nil {
		return calresp.Day{}, err
	}
	if len(list) == 0 {
		return calresp.Day{}, sql.ErrNoRows
	}

	list[0].DayName = dayNameFromDOW(list[0].DayOfWeek)

	_ = m.cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	return list[0], nil
}

// GetDays ...
func (m CalendarModel) GetDays(ctx context.Context, qy calresp.DayQuery) (items []calresp.Day, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}

	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(fmt.Sprintf("d.description ILIKE $%d", len(args)+1), "%"+s+"%")
	}
	if qy.Year != nil {
		add(fmt.Sprintf("d.year = $%d", len(args)+1), *qy.Year)
	}
	if qy.Month != nil {
		add(fmt.Sprintf("d.month = $%d", len(args)+1), *qy.Month)
	}
	if qy.From != nil {
		add(fmt.Sprintf("d.date >= $%d", len(args)+1), *qy.From)
	}
	if qy.To != nil {
		add(fmt.Sprintf("d.date <= $%d", len(args)+1), *qy.To)
	}
	if qy.IsWorkingDay != nil {
		add(fmt.Sprintf("d.is_working_day = $%d", len(args)+1), *qy.IsWorkingDay)
	}
	if qy.IsHoliday != nil {
		add(fmt.Sprintf("d.is_holiday = $%d", len(args)+1), *qy.IsHoliday)
	}
	if qy.IsNationalHoliday != nil {
		add(fmt.Sprintf("d.is_national_holiday = $%d", len(args)+1), *qy.IsNationalHoliday)
	}
	if qy.IsJointLeave != nil {
		add(fmt.Sprintf("d.is_joint_leave = $%d", len(args)+1), *qy.IsJointLeave)
	}
	if qy.IsWeekend != nil {
		add(fmt.Sprintf("d.is_weekend = $%d", len(args)+1), *qy.IsWeekend)
	}

	tt := strings.ToLower(strings.TrimSpace(qy.Type))
	switch tt {
	case "national":
		add("d.is_national_holiday = TRUE")
	case "company":
		add("d.is_holiday = TRUE AND d.is_national_holiday = FALSE")
	case "joint":
		add("d.is_joint_leave = TRUE")
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	boolStr := func(b *bool) string {
		if b == nil {
			return ""
		}
		if *b {
			return "true"
		}
		return "false"
	}

	listKeyParts := []string{
		strings.TrimSpace(qy.Search),
		func() string {
			if qy.Year == nil {
				return ""
			}
			return fmt.Sprint(*qy.Year)
		}(),
		func() string {
			if qy.Month == nil {
				return ""
			}
			return fmt.Sprint(*qy.Month)
		}(),
		utils.TimeOrNil(qy.From),
		utils.TimeOrNil(qy.To),
		boolStr(qy.IsWorkingDay),
		boolStr(qy.IsHoliday),
		boolStr(qy.IsNationalHoliday),
		boolStr(qy.IsJointLeave),
		boolStr(qy.IsWeekend),
		tt,
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		fmt.Sprint(qy.Page),
		fmt.Sprint(qy.PerPage),
	}
	kList := utils.ListKey(CalendarDayPrefixList, listKeyParts...)
	kCount := utils.CountListKey(CalendarDayPrefixList, listKeyParts...)

	var total int64
	if ok, _ := m.cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `SELECT COUNT(1) FROM sc_calendar.days d` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	usePagination := qy.Page != 0 || qy.PerPage != 0

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page:    qy.Page,
		PerPage: qy.PerPage,
		Sort:    qy.Sort,
		Order:   qy.Order,
	})
	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, sortDayCols, "d.date")

	var cached struct {
		Items []calresp.Day
		Meta  utils.PageMeta
	}
	if ok, _ := m.cache.GetJSON(ctx, kList, &cached); ok {
		for i := range cached.Items {
			if cached.Items[i].DayName == "" {
				cached.Items[i].DayName = dayNameFromDOW(cached.Items[i].DayOfWeek)
			}
		}
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
		SELECT
			d.date,
			d.year,
			d.month,
			d.day,
			d.day_of_week,
			d.is_weekend,
			d.is_working_day,
			d.is_holiday,
			d.is_national_holiday,
			d.is_joint_leave,
			d.description,
			d.source,
			d.ref,
			d.created_at,
			d.updated_at
		FROM sc_calendar.days d
	` + ws + `
		ORDER BY ` + col + ` ` + dir

	if usePagination {
		sqlList += `
		LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)
	}

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	for i := range items {
		items[i].DayName = dayNameFromDOW(items[i].DayOfWeek)
	}

	_ = m.cache.SetJSON(ctx, kList, struct {
		Items []calresp.Day
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}

// UpdateDay ...
func (m CalendarModel) UpdateDay(ctx context.Context, date time.Time, p calpayload.UpdateDayForm) (calresp.Day, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return calresp.Day{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var cur calresp.Day
	err = tx.QueryRowContext(ctx, `
		SELECT
			date,
			year,
			month,
			day,
			day_of_week,
			is_weekend,
			is_working_day,
			is_holiday,
			is_national_holiday,
			is_joint_leave,
			description,
			source,
			ref,
			created_at,
			updated_at
		FROM sc_calendar.days
		WHERE date = $1
		LIMIT 1
	`, date).Scan(
		&cur.Date,
		&cur.Year,
		&cur.Month,
		&cur.Day,
		&cur.DayOfWeek,
		&cur.IsWeekend,
		&cur.IsWorkingDay,
		&cur.IsHoliday,
		&cur.IsNationalHoliday,
		&cur.IsJointLeave,
		&cur.Description,
		&cur.Source,
		&cur.Ref,
		&cur.CreatedAt,
		&cur.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return calresp.Day{}, sql.ErrNoRows
		}
		return calresp.Day{}, err
	}

	newIsHoliday := cur.IsHoliday
	if p.IsHoliday != nil {
		newIsHoliday = *p.IsHoliday
	}

	newIsNationalHoliday := cur.IsNationalHoliday
	if p.IsNationalHoliday != nil {
		newIsNationalHoliday = *p.IsNationalHoliday
	}

	newIsJointLeave := cur.IsJointLeave
	if p.IsJointLeave != nil {
		newIsJointLeave = *p.IsJointLeave
	}

	newDescription := cur.Description
	if p.Description != nil {
		newDescription = strings.TrimSpace(*p.Description)
	}

	newSource := cur.Source
	if p.Source != nil {
		newSource = strings.TrimSpace(*p.Source)
	}

	newRef := cur.Ref
	if p.Ref != nil {
		newRef = strings.TrimSpace(*p.Ref)
	}

	newIsWorkingDay := !cur.IsWeekend &&
		!newIsHoliday &&
		!newIsNationalHoliday &&
		!newIsJointLeave

	res, err := tx.ExecContext(ctx, `
		UPDATE sc_calendar.days
		SET
			is_holiday          = $2,
			is_national_holiday = $3,
			is_joint_leave      = $4,
			is_working_day      = $5,
			description         = $6,
			source              = $7,
			ref                 = $8,
			updated_at          = NOW()
		WHERE date = $1
	`, date, newIsHoliday, newIsNationalHoliday, newIsJointLeave, newIsWorkingDay, newDescription, newSource, newRef)
	if err != nil {
		return calresp.Day{}, err
	}

	aff, _ := res.RowsAffected()
	if aff == 0 {
		return calresp.Day{}, sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return calresp.Day{}, err
	}

	utils.InvalidateDetail(m.cache, ctx, dayDetailKey(date))
	utils.InvalidateLists(m.cache, ctx, CalendarDayPrefixList)
	utils.InvalidateLists(m.cache, ctx, CalendarYearPrefixList)

	return m.GetDay(ctx, date)
}

// DeleteDay ...
func (m CalendarModel) DeleteDay(ctx context.Context, date time.Time) error {
	res, err := db.GetDB().Db.ExecContext(ctx, `
		DELETE FROM sc_calendar.days WHERE date = $1
	`, date)
	if err != nil {
		return err
	}

	aff, _ := res.RowsAffected()
	if aff == 0 {
		return sql.ErrNoRows
	}

	utils.InvalidateDetail(m.cache, ctx, dayDetailKey(date))
	utils.InvalidateLists(m.cache, ctx, CalendarDayPrefixList)
	utils.InvalidateLists(m.cache, ctx, CalendarYearPrefixList)

	return nil
}
