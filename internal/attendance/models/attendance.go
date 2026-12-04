package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AttendanceModel ...
type AttendanceModel struct{ Cache utils.Cache }

// NewAttendanceModel ...
func NewAttendanceModel(cache utils.Cache) *AttendanceModel { return &AttendanceModel{Cache: cache} }

const (
	AttendanceCachePrefixDetail = "attendance"
	AttendanceCachePrefixList   = "attendances"
)

var sortAttendanceCols = map[string]string{
	"date":       "a.date",
	"status":     "a.punch_status",
	"created_at": "a.created_at",
	"updated_at": "a.updated_at",
}

var wibLoc = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return loc
}()

// assumeWIB ...
func assumeWIB(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), wibLoc)
}

// toWIBDate ...
func toWIBDate(t time.Time) time.Time {
	tt := t.In(wibLoc)
	y, m, d := tt.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, wibLoc)
}

// weekdayKey ...
func weekdayKey(t time.Time) string { return strings.ToUpper(t.In(wibLoc).Weekday().String()[:3]) }

// uuidKey ...
func uuidKey(u *uuid.UUID) string {
	if u == nil {
		return ""
	}
	return u.String()
}

// timeKey ...
func timeKey(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}

// scheduleSnapshot ...
type scheduleSnapshot struct {
	Mode                string
	DayID               *uuid.UUID
	Start               *time.Time
	End                 *time.Time
	MaxLate             *int
	Extend              *int
	LateDeduction       *float64
	AbsenceDeduction    *float64
	EarlyLeaveDeduction *float64
}

// attendancePresence ...
type attendancePresence struct {
	Attendance  *responses.Attendance
	HasCheckIn  bool
	HasCheckOut bool

	CheckInAt  *time.Time
	CheckOutAt *time.Time

	DayStatus string
	Status    string
}

// attendanceAbsentMode ...
type attendanceAbsentMode string

const (
	attendanceAbsentModeFullAbsent  attendanceAbsentMode = "FULL_ABSENT"
	attendanceAbsentModeCheckInOnly attendanceAbsentMode = "CHECKIN_ONLY"
	attendanceAbsentModeComplete    attendanceAbsentMode = "COMPLETE"
	attendanceAbsentModeInvalid     attendanceAbsentMode = "INVALID"
)

// getTodaySchedule ...
func (m AttendanceModel) getTodaySchedule(ctx context.Context, userID uuid.UUID, wkd string) (scheduleSnapshot, error) {
	var s scheduleSnapshot
	q := `
SELECT
  c.attendance_mode,
  wsd.id,
  wsd.start_time,
  wsd.end_time,
  wsd.max_late_minutes,
  wsd.extend_minutes,
  wsd.late_deduction_percent,
  wsd.absence_deduction_percent,
  wsd.early_leave_deduction_percent
FROM sc_contract.contracts c
LEFT JOIN sc_company.work_schedules ws ON ws.id = c.work_schedules_id
LEFT JOIN sc_company.work_schedules_days wsd
  ON wsd.work_schedules_id = ws.id
 AND wsd.weekday = $2::sc_company.weekday
WHERE c.user_id = $1
  AND c.status = 'ACTIVE'
  AND (c.start_date IS NOT NULL AND c.start_date <= CURRENT_DATE)
  AND (c.end_date   IS NULL OR c.end_date   >= CURRENT_DATE)
ORDER BY c.start_date DESC NULLS LAST, c.created_at DESC
LIMIT 1`
	err := db.GetDB().Db.QueryRowContext(ctx, q, userID, wkd).
		Scan(&s.Mode, &s.DayID, &s.Start, &s.End, &s.MaxLate, &s.Extend, &s.LateDeduction, &s.AbsenceDeduction, &s.EarlyLeaveDeduction)
	if err != nil {
		if err == sql.ErrNoRows {
			return s, errors.New("no_active_contract")
		}
		return s, err
	}
	return s, nil
}

// hasWorkSchedule ...
func hasWorkSchedule(s scheduleSnapshot) bool {
	return s.DayID != nil && s.Start != nil && s.End != nil
}

// statusOnCheckIn ...
func statusOnCheckIn(now time.Time, sched scheduleSnapshot) string {
	max := 0
	if sched.MaxLate != nil {
		max = *sched.MaxLate
	}
	n := now.In(wibLoc)
	nowMin := n.Hour()*60 + n.Minute()
	stMin := sched.Start.Hour()*60 + sched.Start.Minute()
	if nowMin > stMin+max {
		return "LATE"
	}
	return "ON_TIME"
}

// derivedAttendanceStatusExpr ...
func derivedAttendanceStatusExpr(dateExpr, punchExpr, checkInExpr, checkOutExpr string) string {
	return fmt.Sprintf(`
CASE
  WHEN %s IS NOT NULL
   AND %s IS NULL
   AND %s < CURRENT_DATE
  THEN 'go_home_early'
  ELSE %s::text
END
`, checkInExpr, checkOutExpr, dateExpr, punchExpr)
}

// attendanceUserJSON ...
func attendanceUserJSON(userExpr string) string {
	return fmt.Sprintf(`
SELECT row_to_json(x.*)
FROM (
	SELECT
		u.id,
		u.auth_id,
		u.nip,
		u.first_name,
		u.last_name,
		u.photo_url,
		CASE
			WHEN p.id IS NULL THEN NULL
			ELSE json_build_object('id', p.id, 'name', p.name)
		END AS position
	FROM sc_user.users u
	LEFT JOIN LATERAL (
		SELECT position_id
		FROM sc_contract.contracts c
		WHERE c.user_id = u.id
		  AND c.status = 'ACTIVE'
		  AND (c.start_date IS NULL OR c.start_date <= CURRENT_DATE)
		  AND (c.end_date IS NULL OR c.end_date >= CURRENT_DATE)
		ORDER BY c.start_date DESC NULLS LAST, c.created_at DESC
		LIMIT 1
	) act ON TRUE
	LEFT JOIN sc_company.positions p ON p.id = act.position_id
	WHERE u.id = %s
	LIMIT 1
) x
`, userExpr)
}

// preserveSpecialDayStatusExpr ...
func preserveSpecialDayStatusExpr(alias string) string {
	return fmt.Sprintf(`
CASE
  WHEN %s.day_status IS NULL THEN 'PRESENT'::sc_attendance.day_tag
  WHEN %s.day_status IN ('ABSENT'::sc_attendance.day_tag, 'PRESENT'::sc_attendance.day_tag) THEN 'PRESENT'::sc_attendance.day_tag
  ELSE %s.day_status
END
`, alias, alias, alias)
}

// getAttendancePresenceByUserDate ...
func (m AttendanceModel) getAttendancePresenceByUserDate(_ context.Context, userID uuid.UUID, d time.Time) (*attendancePresence, error) {
	d = toWIBDate(d)

	q := `
SELECT
  a.id,
  a.date::text AS date,
  a.punch_status AS status,
  a.day_status,
  a.note,
  a.work_minutes,
  a.is_corrected,
  a.correction_request_id,
  a.correction_approved_at,
  a.correction_approved_by,
  json_build_object(
    'id', u.id,
    'auth_id', u.auth_id,
    'nip', u.nip,
    'first_name', u.first_name,
    'last_name', u.last_name,
    'position_id', ec_latest.position_id
  ) AS "user",
  json_build_object(
    'id', a.schedule_day_id,
    'start', a.scheduled_start_time,
    'end', a.scheduled_end_time,
    'max', a.max_late_minutes,
    'extend', a.extend_minutes
  ) AS schedule,
  (
    SELECT row_to_json(ci.*) FROM (
      SELECT
        latitude_in  AS latitude,
        longitude_in AS longitude,
        photo_in     AS photo,
        taken_at     AS taken_at
      FROM sc_attendance.attendance_checkins
      WHERE attendance_id = a.id
      LIMIT 1
    ) ci
  ) AS check_in,
  (
    SELECT row_to_json(co.*) FROM (
      SELECT
        latitude_out  AS latitude,
        longitude_out AS longitude,
        photo_out     AS photo,
        taken_at      AS taken_at
      FROM sc_attendance.attendance_checkouts
      WHERE attendance_id = a.id
      LIMIT 1
    ) co
  ) AS check_out,
  json_build_object(
    'category', a.penalty_category,
    'percent',  a.penalty_percent
  ) AS penalty,
  a.updated_at,
  a.created_at,
  ci.taken_at AS checkin_taken_at,
  co.taken_at AS checkout_taken_at
FROM sc_attendance.attendances a
JOIN sc_user.users u ON u.id = a.user_id
LEFT JOIN sc_attendance.attendance_checkins ci ON ci.attendance_id = a.id
LEFT JOIN sc_attendance.attendance_checkouts co ON co.attendance_id = a.id
LEFT JOIN LATERAL (
  SELECT position_id
  FROM sc_contract.contracts c
  WHERE c.user_id = a.user_id
    AND c.status = 'ACTIVE'
    AND (c.start_date IS NOT NULL AND c.start_date <= CURRENT_DATE)
    AND (c.end_date   IS NULL OR c.end_date   >= CURRENT_DATE)
  ORDER BY c.start_date DESC NULLS LAST, c.created_at DESC
  LIMIT 1
) ec_latest ON true
WHERE a.user_id = $1
  AND a.date = $2::date
  AND a.session_no = 1
LIMIT 1
`

	type row struct {
		responses.Attendance
		CheckInTakenAt  *time.Time `db:"checkin_taken_at"`
		CheckOutTakenAt *time.Time `db:"checkout_taken_at"`
	}

	var rows []row
	if _, err := db.GetDB().Select(&rows, q, userID, d.Format("2006-01-02")); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return &attendancePresence{
			Attendance:  nil,
			HasCheckIn:  false,
			HasCheckOut: false,
			CheckInAt:   nil,
			CheckOutAt:  nil,
			DayStatus:   "",
			Status:      "",
		}, nil
	}

	r := rows[0]
	out := &attendancePresence{
		Attendance:  &r.Attendance,
		HasCheckIn:  r.CheckInTakenAt != nil,
		HasCheckOut: r.CheckOutTakenAt != nil,
		CheckInAt:   r.CheckInTakenAt,
		CheckOutAt:  r.CheckOutTakenAt,
		DayStatus:   "",
		Status:      "",
	}
	if r.DayStatus != nil {
		out.DayStatus = strings.ToUpper(strings.TrimSpace(*r.DayStatus))
	}
	if r.Status != nil {
		out.Status = strings.ToUpper(strings.TrimSpace(*r.Status))
	}
	return out, nil
}

// detectAbsentCorrectionMode ...
func (m AttendanceModel) detectAbsentCorrectionMode(ctx context.Context, userID uuid.UUID, d time.Time) (attendanceAbsentMode, *attendancePresence, error) {
	presence, err := m.getAttendancePresenceByUserDate(ctx, userID, d)
	if err != nil {
		return attendanceAbsentModeInvalid, nil, err
	}
	if presence == nil || presence.Attendance == nil {
		return attendanceAbsentModeFullAbsent, presence, nil
	}
	if presence.HasCheckIn && presence.HasCheckOut {
		return attendanceAbsentModeComplete, presence, nil
	}
	if presence.HasCheckIn && !presence.HasCheckOut {
		return attendanceAbsentModeCheckInOnly, presence, nil
	}
	if !presence.HasCheckIn && !presence.HasCheckOut {
		return attendanceAbsentModeFullAbsent, presence, nil
	}
	return attendanceAbsentModeInvalid, presence, nil
}

// GetOne ...
func (m AttendanceModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Attendance, error) {
	key := utils.DetailKey(AttendanceCachePrefixDetail, id)
	var one responses.Attendance
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
	SELECT
		a.id,
		a.date::text AS date,
		` + derivedAttendanceStatusExpr("a.date", "a.punch_status", "ci.taken_at", "co.taken_at") + ` AS status,
		a.day_status,
		a.note,
		a.work_minutes,
		a.is_corrected,
		a.correction_request_id,
		a.correction_approved_at,
		a.correction_approved_by,
		json_build_object(
			'id', u.id,
			'auth_id', u.auth_id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name', u.last_name,
			'position_id', ec_latest.position_id
		) AS "user",
		json_build_object(
			'id', a.schedule_day_id,
			'start', a.scheduled_start_time,
			'end', a.scheduled_end_time,
			'max', a.max_late_minutes,
			'extend', a.extend_minutes
		) AS schedule,
		(
			SELECT row_to_json(ci_sub.*) FROM (
				SELECT
					latitude_in  AS latitude,
					longitude_in AS longitude,
					photo_in     AS photo,
					taken_at     AS taken_at
				FROM sc_attendance.attendance_checkins
				WHERE attendance_id = a.id
				LIMIT 1
			) ci_sub
		) AS check_in,
		(
			SELECT row_to_json(co_sub.*) FROM (
				SELECT
					latitude_out  AS latitude,
					longitude_out AS longitude,
					photo_out     AS photo,
					taken_at      AS taken_at
				FROM sc_attendance.attendance_checkouts
				WHERE attendance_id = a.id
				LIMIT 1
			) co_sub
		) AS check_out,
		json_build_object(
			'category', a.penalty_category,
			'percent',  a.penalty_percent
		) AS penalty,
		a.updated_at,
		a.created_at
	FROM sc_attendance.attendances a
	JOIN sc_user.users u ON u.id = a.user_id
	LEFT JOIN sc_attendance.attendance_checkins ci ON ci.attendance_id = a.id
	LEFT JOIN sc_attendance.attendance_checkouts co ON co.attendance_id = a.id
	LEFT JOIN LATERAL (
		SELECT position_id
		FROM sc_contract.contracts c
		WHERE c.user_id = a.user_id
			AND c.status = 'ACTIVE'
			AND (c.start_date IS NOT NULL AND c.start_date <= CURRENT_DATE)
			AND (c.end_date   IS NULL OR c.end_date   >= CURRENT_DATE)
		ORDER BY c.start_date DESC NULLS LAST, c.created_at DESC
		LIMIT 1
	) ec_latest ON true
	WHERE a.id = $1
	LIMIT 1
	`
	var list []responses.Attendance
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.Attendance{}, err
	}
	if len(list) == 0 {
		return responses.Attendance{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m AttendanceModel) GetAll(ctx context.Context, qy responses.AttendanceQuery) (items []responses.Attendance, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(fmt.Sprintf("(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d)", len(args)+1, len(args)+2, len(args)+3),
			"%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if qy.UserID != nil {
		add(fmt.Sprintf("a.user_id = $%d", len(args)+1), *qy.UserID)
	}
	if s := strings.TrimSpace(qy.Status); s != "" {
		status := strings.ToLower(strings.TrimSpace(s))
		if status == "go_home_early" {
			add(`
EXISTS (
  SELECT 1
  FROM sc_attendance.attendance_checkins ci2
  WHERE ci2.attendance_id = a.id
)
AND NOT EXISTS (
  SELECT 1
  FROM sc_attendance.attendance_checkouts co2
  WHERE co2.attendance_id = a.id
)
AND a.date < CURRENT_DATE
`)
		} else {
			add(fmt.Sprintf("a.punch_status = $%d::sc_attendance.punch_status", len(args)+1), strings.ToUpper(s))
		}
	}
	if qy.FromDate != nil {
		add(fmt.Sprintf("a.date >= $%d", len(args)+1), toWIBDate(*qy.FromDate))
	}
	if qy.ToDate != nil {
		add(fmt.Sprintf("a.date <= $%d", len(args)+1), toWIBDate(*qy.ToDate))
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	listKeyParts := []string{
		strings.TrimSpace(qy.Search),
		uuidKey(qy.UserID),
		strings.ToUpper(strings.TrimSpace(qy.Status)),
		timeKey(qy.FromDate),
		timeKey(qy.ToDate),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		strconv.Itoa(qy.Page),
		strconv.Itoa(qy.PerPage),
	}
	kList := utils.ListKey(AttendanceCachePrefixList, listKeyParts...)
	kCount := utils.CountListKey(AttendanceCachePrefixList, listKeyParts...)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
SELECT COUNT(1)
FROM sc_attendance.attendances a
JOIN sc_user.users u ON u.id = a.user_id` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{Page: qy.Page, PerPage: qy.PerPage, Sort: qy.Sort, Order: qy.Order})
	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, sortAttendanceCols, "a.date")

	var cached struct {
		Items []responses.Attendance
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
	SELECT
		a.id,
		a.date::text AS date,
		` + derivedAttendanceStatusExpr("a.date", "a.punch_status", "ci.taken_at", "co.taken_at") + ` AS status,
		a.day_status,
		a.note,
		a.work_minutes,
		a.is_corrected,
		a.correction_request_id,
		a.correction_approved_at,
		a.correction_approved_by,
		json_build_object(
			'id', u.id,
			'auth_id', u.auth_id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name', u.last_name,
			'position_id', ec_latest.position_id
		) AS "user",
		json_build_object(
			'id', a.schedule_day_id,
			'start', a.scheduled_start_time,
			'end', a.scheduled_end_time,
			'max', a.max_late_minutes,
			'extend', a.extend_minutes
		) AS schedule,
		(
			SELECT row_to_json(ci_sub.*) FROM (
				SELECT
					latitude_in  AS latitude,
					longitude_in AS longitude,
					photo_in     AS photo,
					taken_at     AS taken_at
				FROM sc_attendance.attendance_checkins
				WHERE attendance_id = a.id
				LIMIT 1
			) ci_sub
		) AS check_in,
		(
			SELECT row_to_json(co_sub.*) FROM (
				SELECT
					latitude_out  AS latitude,
					longitude_out AS longitude,
					photo_out     AS photo,
					taken_at      AS taken_at
				FROM sc_attendance.attendance_checkouts
				WHERE attendance_id = a.id
				LIMIT 1
			) co_sub
		) AS check_out,
		json_build_object(
			'category', a.penalty_category,
			'percent',  a.penalty_percent
		) AS penalty,
		a.updated_at,
		a.created_at
	FROM sc_attendance.attendances a
	JOIN sc_user.users u ON u.id = a.user_id
	LEFT JOIN sc_attendance.attendance_checkins ci ON ci.attendance_id = a.id
	LEFT JOIN sc_attendance.attendance_checkouts co ON co.attendance_id = a.id
	LEFT JOIN LATERAL (
		SELECT position_id
		FROM sc_contract.contracts c
		WHERE c.user_id = a.user_id
			AND c.status = 'ACTIVE'
			AND (c.start_date IS NOT NULL AND c.start_date <= CURRENT_DATE)
			AND (c.end_date   IS NULL OR c.end_date   >= CURRENT_DATE)
		ORDER BY c.start_date DESC NULLS LAST, c.created_at DESC
		LIMIT 1
	) ec_latest ON true
	` + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Attendance
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))
	return items, meta, nil
}

// StartCheckIn ...
func (m AttendanceModel) StartCheckIn(ctx context.Context, userID uuid.UUID, now time.Time) (uuid.UUID, time.Time, error) {
	n := now.In(wibLoc)
	today := toWIBDate(n)
	wk := weekdayKey(n)
	sched, err := m.getTodaySchedule(ctx, userID, wk)
	if err != nil {
		return uuid.Nil, today, err
	}

	mode := strings.ToUpper(strings.TrimSpace(sched.Mode))
	if mode == "" {
		mode = "SCHEDULED"
	}

	if mode == "SCHEDULED" {
		var existingID uuid.UUID
		var existingDayStatus sql.NullString
		var existingPunchStatus sql.NullString

		errFind := db.GetDB().Db.QueryRowContext(ctx, `
SELECT id, COALESCE(day_status::text,''), COALESCE(punch_status::text,'')
FROM sc_attendance.attendances
WHERE user_id=$1 AND date=$2 AND session_no=1
LIMIT 1
`, userID, today).Scan(&existingID, &existingDayStatus, &existingPunchStatus)

		if errFind == nil && existingID != uuid.Nil {
			var hasCI int
			_ = db.GetDB().Db.QueryRowContext(ctx, `
SELECT 1 FROM sc_attendance.attendance_checkins WHERE attendance_id=$1 LIMIT 1
`, existingID).Scan(&hasCI)
			if hasCI == 1 {
				return uuid.Nil, today, errors.New("already_checked_in")
			}

			day := strings.ToUpper(strings.TrimSpace(existingDayStatus.String))
			isSpecial := day != "" && day != "PRESENT" && day != "ABSENT"

			if !isSpecial {
				if hasWorkSchedule(sched) {
					st := statusOnCheckIn(n, sched)
					_, err = db.GetDB().Db.ExecContext(ctx, `
UPDATE sc_attendance.attendances
SET schedule_day_id = $2,
    scheduled_start_time = $3,
    scheduled_end_time = $4,
    max_late_minutes = $5,
    extend_minutes = $6,
    punch_status = $7::sc_attendance.punch_status,
    day_status = CASE
      WHEN day_status IS NULL OR day_status = 'ABSENT'::sc_attendance.day_tag THEN 'PRESENT'::sc_attendance.day_tag
      ELSE day_status
    END,
    updated_at = NOW()
WHERE id = $1
`, existingID, sched.DayID, sched.Start, sched.End, sched.MaxLate, sched.Extend, st)
					if err != nil {
						return uuid.Nil, today, err
					}
				} else {
					_, err = db.GetDB().Db.ExecContext(ctx, `
UPDATE sc_attendance.attendances
SET schedule_day_id = NULL,
    scheduled_start_time = NULL,
    scheduled_end_time = NULL,
    max_late_minutes = NULL,
    extend_minutes = NULL,
    punch_status = 'OUT_OF_SCHEDULE'::sc_attendance.punch_status,
    day_status = CASE
      WHEN day_status IS NULL OR day_status = 'ABSENT'::sc_attendance.day_tag THEN 'PRESENT'::sc_attendance.day_tag
      ELSE day_status
    END,
    updated_at = NOW()
WHERE id = $1
`, existingID)
					if err != nil {
						return uuid.Nil, today, err
					}
				}
			}

			utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(AttendanceCachePrefixDetail, existingID))
			utils.InvalidateLists(m.Cache, ctx, AttendanceCachePrefixList)
			return existingID, today, nil
		}

		var attID uuid.UUID
		if hasWorkSchedule(sched) {
			st := statusOnCheckIn(n, sched)
			err = db.GetDB().Db.QueryRowContext(ctx, `
INSERT INTO sc_attendance.attendances (
  id, user_id, date, session_no,
  schedule_day_id, scheduled_start_time, scheduled_end_time, max_late_minutes, extend_minutes,
  punch_status, day_status, penalty_category, penalty_percent,
  created_at, updated_at
) VALUES (
  gen_random_uuid(), $1, $2, 1,
  $3, $4, $5, $6, $7,
  $8::sc_attendance.punch_status, 'PRESENT'::sc_attendance.day_tag, 'NONE'::sc_attendance.penalty_category, 0.00,
  NOW(), NOW()
)
RETURNING id
`, userID, today, sched.DayID, sched.Start, sched.End, sched.MaxLate, sched.Extend, st).Scan(&attID)
		} else {
			err = db.GetDB().Db.QueryRowContext(ctx, `
INSERT INTO sc_attendance.attendances (
  id, user_id, date, session_no,
  schedule_day_id, scheduled_start_time, scheduled_end_time, max_late_minutes, extend_minutes,
  punch_status, day_status, penalty_category, penalty_percent,
  created_at, updated_at
) VALUES (
  gen_random_uuid(), $1, $2, 1,
  NULL, NULL, NULL, NULL, NULL,
  'OUT_OF_SCHEDULE'::sc_attendance.punch_status, 'PRESENT'::sc_attendance.day_tag, 'NONE'::sc_attendance.penalty_category, 0.00,
  NOW(), NOW()
)
RETURNING id
`, userID, today).Scan(&attID)
		}
		if err != nil {
			if utils.IsPGUniqueErr(err) {
				return uuid.Nil, today, errors.New("attendance_exists")
			}
			return uuid.Nil, today, err
		}
		utils.InvalidateLists(m.Cache, ctx, AttendanceCachePrefixList)
		return attID, today, nil
	}

	var openID uuid.UUID
	errOpen := db.GetDB().Db.QueryRowContext(ctx, `
SELECT a.id
FROM sc_attendance.attendances a
LEFT JOIN sc_attendance.attendance_checkins ci ON ci.attendance_id = a.id
WHERE a.user_id=$1 AND a.date=$2 AND ci.id IS NULL
ORDER BY a.session_no DESC
LIMIT 1
`, userID, today).Scan(&openID)
	if errOpen == nil && openID != uuid.Nil {
		var hasCI int
		_ = db.GetDB().Db.QueryRowContext(ctx, `
SELECT 1 FROM sc_attendance.attendance_checkins WHERE attendance_id=$1 LIMIT 1
`, openID).Scan(&hasCI)
		if hasCI == 1 {
			return uuid.Nil, today, errors.New("already_checked_in")
		}
		return openID, today, nil
	}

	var nextSession int
	if err := db.GetDB().Db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(session_no),0)+1 FROM sc_attendance.attendances WHERE user_id=$1 AND date=$2`,
		userID, today).Scan(&nextSession); err != nil {
		return uuid.Nil, today, err
	}

	var attID uuid.UUID
	err = db.GetDB().Db.QueryRowContext(ctx, `
INSERT INTO sc_attendance.attendances (
  id, user_id, date, session_no,
  schedule_day_id, scheduled_start_time, scheduled_end_time, max_late_minutes, extend_minutes,
  punch_status, day_status, penalty_category, penalty_percent,
  created_at, updated_at
) VALUES (
  gen_random_uuid(), $1, $2, $3,
  NULL, NULL, NULL, NULL, NULL,
  'ON_TIME'::sc_attendance.punch_status, 'PRESENT'::sc_attendance.day_tag, 'NONE'::sc_attendance.penalty_category, 0.00,
  NOW(), NOW()
)
RETURNING id
`, userID, today, nextSession).Scan(&attID)
	if err != nil {
		return uuid.Nil, today, err
	}

	utils.InvalidateLists(m.Cache, ctx, AttendanceCachePrefixList)
	return attID, today, nil
}

// SaveCheckIn ...
func (m AttendanceModel) SaveCheckIn(ctx context.Context, attID uuid.UUID, takenAt time.Time, lat, lng, photoKey string) error {
	t := takenAt.In(wibLoc)

	_, err := db.GetDB().Db.ExecContext(ctx, `
INSERT INTO sc_attendance.attendance_checkins
(attendance_id, latitude_in, longitude_in, photo_in, taken_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
`, attID, strings.TrimSpace(lat), strings.TrimSpace(lng), strings.TrimSpace(photoKey), t)
	if err != nil {
		return err
	}

	_, _ = db.GetDB().Db.ExecContext(ctx, `
UPDATE sc_attendance.attendances
SET day_status = CASE
  WHEN day_status IS NULL OR day_status = 'ABSENT'::sc_attendance.day_tag THEN 'PRESENT'::sc_attendance.day_tag
  ELSE day_status
END,
updated_at = NOW()
WHERE id=$1
`, attID)

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(AttendanceCachePrefixDetail, attID))
	utils.InvalidateLists(m.Cache, ctx, AttendanceCachePrefixList)
	return nil
}

// SaveCheckOut ...
func (m AttendanceModel) SaveCheckOut(ctx context.Context, attID uuid.UUID, now time.Time, lat, lng, photoKey string) error {
	var dayStatus sql.NullString
	var schedStart, schedEnd *time.Time
	var maxLate, extend *int
	var punchStatus sql.NullString
	var latePct, earlyPct *float64

	q := `
SELECT
  a.day_status::text,
  a.scheduled_start_time,
  a.scheduled_end_time,
  a.max_late_minutes,
  a.extend_minutes,
  a.punch_status::text,
  (SELECT wsd.late_deduction_percent        FROM sc_company.work_schedules_days wsd WHERE wsd.id = a.schedule_day_id),
  (SELECT wsd.early_leave_deduction_percent FROM sc_company.work_schedules_days wsd WHERE wsd.id = a.schedule_day_id)
FROM sc_attendance.attendances a
WHERE a.id=$1
LIMIT 1`
	if err := db.GetDB().Db.QueryRowContext(ctx, q, attID).
		Scan(&dayStatus, &schedStart, &schedEnd, &maxLate, &extend, &punchStatus, &latePct, &earlyPct); err != nil {
		if err == sql.ErrNoRows {
			return errors.New("attendance_not_found")
		}
		return err
	}

	var exists uuid.UUID
	if err := db.GetDB().Db.QueryRowContext(ctx,
		`SELECT id FROM sc_attendance.attendance_checkouts WHERE attendance_id=$1 LIMIT 1`, attID).
		Scan(&exists); err == nil && exists != uuid.Nil {
		return errors.New("already_checked_out")
	}

	var cinAt time.Time
	if err := db.GetDB().Db.QueryRowContext(ctx,
		`SELECT taken_at FROM sc_attendance.attendance_checkins WHERE attendance_id=$1 LIMIT 1`, attID).
		Scan(&cinAt); err != nil {
		if err == sql.ErrNoRows {
			return errors.New("no_checkin_found")
		}
		return err
	}

	n := now.In(wibLoc)
	ci := assumeWIB(cinAt)

	_, err := db.GetDB().Db.ExecContext(ctx, `
INSERT INTO sc_attendance.attendance_checkouts
(attendance_id, latitude_out, longitude_out, photo_out, taken_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
`, attID, strings.TrimSpace(lat), strings.TrimSpace(lng), strings.TrimSpace(photoKey), n)
	if err != nil {
		return err
	}

	diff := n.Sub(ci)
	mins := int(diff.Minutes())
	if mins < 0 {
		mins = 0
	}
	if mins > 1440 {
		mins = 1440
	}

	ds := strings.ToUpper(strings.TrimSpace(dayStatus.String))
	isSpecial := ds != "" && ds != "PRESENT" && ds != "ABSENT"

	if isSpecial {
		_, err := db.GetDB().Db.ExecContext(ctx, `
UPDATE sc_attendance.attendances
SET work_minutes = $2,
    updated_at = NOW()
WHERE id = $1
`, attID, mins)
		if err != nil {
			return err
		}
		utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(AttendanceCachePrefixDetail, attID))
		utils.InvalidateLists(m.Cache, ctx, AttendanceCachePrefixList)
		return nil
	}

	if schedStart == nil || schedEnd == nil {
		_, err := db.GetDB().Db.ExecContext(ctx, `
UPDATE sc_attendance.attendances
SET punch_status = 'OUT_OF_SCHEDULE'::sc_attendance.punch_status,
    day_status = CASE
      WHEN day_status IS NULL OR day_status = 'ABSENT'::sc_attendance.day_tag THEN 'PRESENT'::sc_attendance.day_tag
      ELSE day_status
    END,
    penalty_category = 'NONE'::sc_attendance.penalty_category,
    penalty_percent = 0.00,
    work_minutes = $2,
    updated_at = NOW()
WHERE id = $1
`, attID, mins)
		if err != nil {
			return err
		}
		utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(AttendanceCachePrefixDetail, attID))
		utils.InvalidateLists(m.Cache, ctx, AttendanceCachePrefixList)
		return nil
	}

	toMin := func(t *time.Time) int { return t.Hour()*60 + t.Minute() }
	startMin := toMin(schedStart)
	endMin := toMin(schedEnd)
	ciMin := ci.Hour()*60 + ci.Minute()
	outMin := n.Hour()*60 + n.Minute()

	reqEnd := endMin
	late := ciMin - startMin
	if late > 0 && maxLate != nil && late <= *maxLate {
		if extend != nil {
			reqEnd = endMin + *extend
		}
	}

	prev := ""
	if punchStatus.Valid {
		prev = strings.ToUpper(strings.TrimSpace(punchStatus.String))
	}

	nextStatus := "ON_TIME"
	if outMin < reqEnd {
		if prev == "LATE" {
			nextStatus = "LATE"
		} else {
			nextStatus = "EARLY_LEAVE"
		}
	} else if prev == "LATE" {
		nextStatus = "LATE"
	}

	penCat := "NONE"
	penPct := 0.00
	if nextStatus == "EARLY_LEAVE" && earlyPct != nil {
		penCat = "EARLY_LEAVE"
		penPct = *earlyPct
	} else if nextStatus == "LATE" && latePct != nil {
		penCat = "LATE"
		penPct = *latePct
	}

	_, err = db.GetDB().Db.ExecContext(ctx, `
UPDATE sc_attendance.attendances
SET punch_status = $2::sc_attendance.punch_status,
    day_status = CASE
      WHEN day_status IS NULL OR day_status = 'ABSENT'::sc_attendance.day_tag THEN 'PRESENT'::sc_attendance.day_tag
      ELSE day_status
    END,
    penalty_category = $4::sc_attendance.penalty_category,
    penalty_percent = $5,
    work_minutes = $3,
    updated_at = NOW()
WHERE id = $1
`, attID, nextStatus, mins, penCat, penPct)
	if err != nil {
		return err
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(AttendanceCachePrefixDetail, attID))
	utils.InvalidateLists(m.Cache, ctx, AttendanceCachePrefixList)
	return nil
}

// UpdateNote ...
func (m AttendanceModel) UpdateNote(ctx context.Context, attID, userID uuid.UUID, note string) (responses.Attendance, error) {
	res, err := db.GetDB().Db.ExecContext(ctx, `
UPDATE sc_attendance.attendances
SET note = $2, updated_at = NOW()
WHERE id = $1 AND user_id = $3
`, attID, note, userID)
	if err != nil {
		return responses.Attendance{}, err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		var exists int
		if err := db.GetDB().Db.QueryRowContext(ctx, `SELECT 1 FROM sc_attendance.attendances WHERE id=$1`, attID).Scan(&exists); err != nil {
			if err == sql.ErrNoRows {
				return responses.Attendance{}, errors.New("attendance_not_found")
			}
			return responses.Attendance{}, err
		}
		return responses.Attendance{}, errors.New("forbidden")
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(AttendanceCachePrefixDetail, attID))
	utils.InvalidateLists(m.Cache, ctx, AttendanceCachePrefixList)
	return m.GetOne(ctx, attID)
}
