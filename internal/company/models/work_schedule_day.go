package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/company/responses"
	"example.com/jkerp/erp/backend/utils"
)

type WorkScheduleDayModel struct{ Cache utils.Cache }

func NewWorkScheduleDayModel(cache utils.Cache) *WorkScheduleDayModel {
	return &WorkScheduleDayModel{Cache: cache}
}

// cache prefixes
const (
	WorkScheduleDayPrefixDetail = "work-schedule-day"
	WorkScheduleDayPrefixList   = "work-schedule-days"
)

// short cols
var sortWorkScheduleDayCols = map[string]string{
	"weekday":      "d.weekday",
	"start_time":   "d.start_time",
	"end_time":     "d.end_time",
	"created_at":   "d.created_at",
	"updated_at":   "d.updated_at",
	"max_late_min": "d.max_late_minutes",
	"extend_min":   "d.extend_minutes",
}

// GetOne ...
func (m WorkScheduleDayModel) GetOne(ctx context.Context, id uuid.UUID) (responses.WorkScheduleDay, error) {
	// get prefix
	key := utils.DetailKey(WorkScheduleDayPrefixDetail, id)

	// get struct response
	var one responses.WorkScheduleDay
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.WorkSchedulesID != uuid.Nil {
		return one, nil
	}

	// query
	q := `
	SELECT d.*,
				json_build_object('id', ws.id, 'name', ws.name) AS work_schedule
	FROM sc_company.work_schedules_days d
	LEFT JOIN sc_company.work_schedules ws ON ws.id = d.work_schedules_id
	WHERE d.id = $1
	LIMIT 1`
	var list []responses.WorkScheduleDay
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.WorkScheduleDay{}, err
	}
	if len(list) == 0 {
		return responses.WorkScheduleDay{}, sql.ErrNoRows
	}

	// set cache
	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	// return
	return list[0], nil
}

// GetAll ...
func (m WorkScheduleDayModel) GetAll(ctx context.Context, q responses.WorkScheduleDayQuery) (items []responses.WorkScheduleDay, meta utils.PageMeta, err error) {
	// params
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	// filter
	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(d.weekday::text ILIKE $%d)", len(args)+1), "%"+s+"%")
	}
	if q.WorkSchedulesID != nil {
		add(fmt.Sprintf("d.work_schedules_id = $%d", len(args)+1), *q.WorkSchedulesID)
	}
	if s := strings.ToUpper(strings.TrimSpace(q.Weekday)); s != "" {
		add(fmt.Sprintf("d.weekday::text = $%d", len(args)+1), s)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	// cache keys
	wsIDPart := ""
	if q.WorkSchedulesID != nil {
		wsIDPart = q.WorkSchedulesID.String()
	}
	kList := utils.ListKey(WorkScheduleDayPrefixList, strings.TrimSpace(q.Search), wsIDPart, strings.TrimSpace(q.Weekday), fmt.Sprintf("%d", q.Page), fmt.Sprintf("%d", q.PerPage), strings.ToLower(strings.TrimSpace(q.Sort)), strings.ToLower(strings.TrimSpace(q.Order)))
	kCount := utils.CountListKey(WorkScheduleDayPrefixList, strings.TrimSpace(q.Search), wsIDPart, strings.TrimSpace(q.Weekday))

	// count (cached)
	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_company.work_schedules_days d LEFT JOIN sc_company.work_schedules ws ON ws.id = d.work_schedules_id" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortWorkScheduleDayCols, "d.created_at")

	// list (cached)
	var cached struct {
		Items []responses.WorkScheduleDay
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	// query
	sqlList := `
	SELECT 
	d.*,
	json_build_object('id', ws.id, 'name', ws.name) AS work_schedule
	FROM sc_company.work_schedules_days d
	LEFT JOIN sc_company.work_schedules ws ON ws.id = d.work_schedules_id` + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)
	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	// set query
	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.WorkScheduleDay
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	// return
	return items, meta, nil
}
