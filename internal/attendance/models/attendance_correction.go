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

// AttendanceCorrectionModel ...
type AttendanceCorrectionModel struct{ Cache utils.Cache }

// NewAttendanceCorrectionModel ...
func NewAttendanceCorrectionModel(cache utils.Cache) *AttendanceCorrectionModel {
	return &AttendanceCorrectionModel{Cache: cache}
}

const (
	AttendanceCorrectionCachePrefixDetail = "attendance_correction"
	AttendanceCorrectionCachePrefixList   = "attendance_corrections"
)

var sortAttendanceCorrectionCols = map[string]string{
	"correction_date": "ac.correction_date",
	"status":          "ac.status",
	"created_at":      "ac.created_at",
	"updated_at":      "ac.updated_at",
}

// GetCorrectionOne ...
func (m AttendanceCorrectionModel) GetCorrectionOne(ctx context.Context, id uuid.UUID) (responses.AttendanceCorrection, error) {
	key := utils.DetailKey(AttendanceCorrectionCachePrefixDetail, id)
	var one responses.AttendanceCorrection
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
SELECT
  ac.id,
  ac.user_id,
  ac.attendance_id,
  ac.correction_type::text AS correction_type,
  ac.correction_date::text AS correction_date,
  ac.note,
  ac.status::text AS status,
  ac.approved_by,
  ac.approved_at,
  ac.rejected_by,
  ac.rejected_at,
  ac.reject_reason,
  (` + attendanceUserJSON("ac.user_id") + `) AS user,
  (
    SELECT row_to_json(atx.*)
    FROM (
      SELECT
        a.id,
        a.date::text AS date,
        a.punch_status,
        a.day_status,
        a.is_corrected
      FROM sc_attendance.attendances a
      WHERE a.id = ac.attendance_id
      LIMIT 1
    ) atx
  ) AS attendance,
  (
    SELECT row_to_json(att.*)
    FROM (
      SELECT id, url, filename, created_at
      FROM sc_attendance.attendance_correction_attachments
      WHERE correction_id = ac.id
      ORDER BY created_at ASC
      LIMIT 1
    ) att
  ) AS attachment,
  ac.updated_at,
  ac.created_at
FROM sc_attendance.attendance_corrections ac
WHERE ac.id = $1
LIMIT 1
`
	var list []responses.AttendanceCorrection
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.AttendanceCorrection{}, err
	}
	if len(list) == 0 {
		return responses.AttendanceCorrection{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetCorrectionAll ...
func (m AttendanceCorrectionModel) GetCorrectionAll(ctx context.Context, qy responses.AttendanceCorrectionQuery) (items []responses.AttendanceCorrection, meta utils.PageMeta, err error) {
	wheres := []string{"1=1"}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(fmt.Sprintf("(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d)", len(args)+1, len(args)+2, len(args)+3),
			"%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if qy.UserID != nil {
		add(fmt.Sprintf("ac.user_id = $%d", len(args)+1), *qy.UserID)
	}
	if s := strings.TrimSpace(qy.Status); s != "" {
		add(fmt.Sprintf("ac.status = $%d::sc_attendance.attendance_correction_status", len(args)+1), strings.ToUpper(s))
	}
	if qy.FromDate != nil {
		add(fmt.Sprintf("ac.correction_date >= $%d", len(args)+1), qy.FromDate.Format("2006-01-02"))
	}
	if qy.ToDate != nil {
		add(fmt.Sprintf("ac.correction_date <= $%d", len(args)+1), qy.ToDate.Format("2006-01-02"))
	}
	if qy.OnlyPending {
		add("ac.status = 'SUBMITTED'")
	}

	ws := " WHERE " + strings.Join(wheres, " AND ")

	listKeyParts := []string{
		strings.TrimSpace(qy.Search),
		uuidKey(qy.UserID),
		strings.ToUpper(strings.TrimSpace(qy.Status)),
		timeKey(qy.FromDate),
		timeKey(qy.ToDate),
		fmt.Sprint(qy.OnlyPending),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		strconv.Itoa(qy.Page),
		strconv.Itoa(qy.PerPage),
	}
	kList := utils.ListKey(AttendanceCorrectionCachePrefixList, listKeyParts...)
	kCount := utils.CountListKey(AttendanceCorrectionCachePrefixList, listKeyParts...)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
SELECT COUNT(1)
FROM sc_attendance.attendance_corrections ac
JOIN sc_user.users u ON u.id = ac.user_id
` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page:    qy.Page,
		PerPage: qy.PerPage,
		Sort:    qy.Sort,
		Order:   qy.Order,
	})
	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, sortAttendanceCorrectionCols, "ac.correction_date")

	var cached struct {
		Items []responses.AttendanceCorrection
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
  ac.id,
  ac.user_id,
  ac.attendance_id,
  ac.correction_type::text AS correction_type,
  ac.correction_date::text AS correction_date,
  ac.note,
  ac.status::text AS status,
  ac.approved_by,
  ac.approved_at,
  ac.rejected_by,
  ac.rejected_at,
  ac.reject_reason,
  (` + attendanceUserJSON("ac.user_id") + `) AS user,
  (
    SELECT row_to_json(atx.*)
    FROM (
      SELECT
        a.id,
        a.date::text AS date,
        a.punch_status,
        a.day_status,
        a.is_corrected
      FROM sc_attendance.attendances a
      WHERE a.id = ac.attendance_id
      LIMIT 1
    ) atx
  ) AS attendance,
  (
    SELECT row_to_json(att.*)
    FROM (
      SELECT id, url, filename, created_at
      FROM sc_attendance.attendance_correction_attachments
      WHERE correction_id = ac.id
      ORDER BY created_at ASC
      LIMIT 1
    ) att
  ) AS attachment,
  ac.updated_at,
  ac.created_at
FROM sc_attendance.attendance_corrections ac
JOIN sc_user.users u ON u.id = ac.user_id
` + ws + `
ORDER BY ` + col + ` ` + dir + `
LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.AttendanceCorrection
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}

// hasCorrectionRequestConflict ...
func (m AttendanceCorrectionModel) hasCorrectionRequestConflict(ctx context.Context, userID uuid.UUID, correctionDate time.Time) (bool, error) {
	var x int
	err := db.GetDB().Db.QueryRowContext(ctx, `
SELECT 1
FROM sc_attendance.attendance_corrections
WHERE user_id = $1
  AND correction_date = $2::date
  AND status = 'SUBMITTED'
LIMIT 1
`, userID, correctionDate.Format("2006-01-02")).Scan(&x)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// validateCorrectionDate ...
func (m AttendanceCorrectionModel) validateCorrectionDate(ctx context.Context, userID uuid.UUID, correctionType string, correctionDate time.Time) (*uuid.UUID, error) {
	correctionType = strings.ToUpper(strings.TrimSpace(correctionType))
	correctionDate = toWIBDate(correctionDate)

	if correctionDate.After(toWIBDate(time.Now())) {
		return nil, errors.New("future_date")
	}

	conflict, err := m.hasCorrectionRequestConflict(ctx, userID, correctionDate)
	if err != nil {
		return nil, err
	}
	if conflict {
		return nil, errors.New("correction_request_exists")
	}

	attModel := NewAttendanceModel(m.Cache)
	presence, err := attModel.getAttendancePresenceByUserDate(ctx, userID, correctionDate)
	if err != nil {
		return nil, err
	}

	if correctionType == "LATE" {
		if presence == nil || presence.Attendance == nil {
			return nil, errors.New("late_requires_attendance")
		}
		if !presence.HasCheckIn {
			return nil, errors.New("late_requires_attendance")
		}
		if presence.Attendance.Status == nil {
			return nil, errors.New("invalid_attendance_status")
		}

		status := strings.ToUpper(strings.TrimSpace(*presence.Attendance.Status))
		dayStatus := ""
		if presence.Attendance.DayStatus != nil {
			dayStatus = strings.ToUpper(strings.TrimSpace(*presence.Attendance.DayStatus))
		}

		if status == "ON_TIME" {
			return nil, errors.New("already_on_time")
		}
		if dayStatus == "ON_LEAVE" || dayStatus == "ON_PERMIT" || dayStatus == "ON_TRIP" {
			return nil, errors.New("special_day_status")
		}
		if status != "LATE" {
			return nil, errors.New("invalid_late_correction_target")
		}

		return &presence.Attendance.ID, nil
	}

	if correctionType == "ABSENT" {
		mode, detected, err := attModel.detectAbsentCorrectionMode(ctx, userID, correctionDate)
		if err != nil {
			return nil, err
		}

		switch mode {
		case attendanceAbsentModeComplete:
			return nil, errors.New("attendance_already_complete")
		case attendanceAbsentModeCheckInOnly:
			if detected != nil && detected.Attendance != nil {
				return &detected.Attendance.ID, nil
			}
			return nil, errors.New("attendance_not_found")
		case attendanceAbsentModeFullAbsent:
			if detected != nil && detected.Attendance != nil {
				return &detected.Attendance.ID, nil
			}
			return nil, nil
		default:
			return nil, errors.New("invalid_absent_correction_target")
		}
	}

	return nil, errors.New("invalid_correction_type")
}

// CreateCorrection ...
func (m AttendanceCorrectionModel) CreateCorrection(ctx context.Context, userID uuid.UUID, correctionType string, correctionDate time.Time, note string, attachments []responses.AttendanceCorrectionAttachment) (responses.AttendanceCorrection, error) {
	correctionType = strings.ToUpper(strings.TrimSpace(correctionType))
	attID, err := m.validateCorrectionDate(ctx, userID, correctionType, correctionDate)
	if err != nil {
		return responses.AttendanceCorrection{}, err
	}

	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return responses.AttendanceCorrection{}, err
	}
	defer func() { _ = tx.Rollback() }()

	reqID := uuid.New()

	_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.attendance_corrections
(id, user_id, attendance_id, correction_type, correction_date, note, status, created_at, updated_at)
VALUES ($1, $2, $3, $4::sc_attendance.attendance_correction_type, $5::date, $6, 'SUBMITTED', NOW(), NOW())
`, reqID, userID, attID, correctionType, correctionDate.Format("2006-01-02"), strings.TrimSpace(note))
	if err != nil {
		return responses.AttendanceCorrection{}, err
	}

	if len(attachments) > 0 {
		a := attachments[0]
		if strings.TrimSpace(a.URL) != "" {
			_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.attendance_correction_attachments
(id, correction_id, url, filename, created_at)
VALUES (gen_random_uuid(), $1, $2, $3, NOW())
`, reqID, strings.TrimSpace(a.URL), strings.TrimSpace(a.Filename))
			if err != nil {
				return responses.AttendanceCorrection{}, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return responses.AttendanceCorrection{}, err
	}

	utils.InvalidateLists(m.Cache, ctx, AttendanceCorrectionCachePrefixList)
	return m.GetCorrectionOne(ctx, reqID)
}

// applyApprovedLateCorrection ...
func (m AttendanceCorrectionModel) applyApprovedLateCorrection(ctx context.Context, tx *sql.Tx, correctionID, attendanceID, approverID uuid.UUID) error {
	_, err := tx.ExecContext(ctx, `
UPDATE sc_attendance.attendances
SET punch_status = 'ON_TIME'::sc_attendance.punch_status,
    penalty_category = 'NONE'::sc_attendance.penalty_category,
    penalty_percent = 0.00,
    late_minutes = 0,
    early_leave_minutes = 0,
    is_corrected = TRUE,
    correction_request_id = $2,
    correction_approved_at = NOW(),
    correction_approved_by = $3,
    updated_at = NOW()
WHERE id = $1
`, attendanceID, correctionID, approverID)
	return err
}

// getScheduleByDateTx ...
func (m AttendanceCorrectionModel) getScheduleByDateTx(ctx context.Context, tx *sql.Tx, userID uuid.UUID, d time.Time) (scheduleSnapshot, error) {
	var s scheduleSnapshot
	wkd := weekdayKey(d)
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
  AND (c.start_date IS NULL OR c.start_date <= $3::date)
  AND (c.end_date   IS NULL OR c.end_date   >= $3::date)
ORDER BY c.start_date DESC NULLS LAST, c.created_at DESC
LIMIT 1`
	err := tx.QueryRowContext(ctx, q, userID, wkd, toWIBDate(d)).
		Scan(&s.Mode, &s.DayID, &s.Start, &s.End, &s.MaxLate, &s.Extend, &s.LateDeduction, &s.AbsenceDeduction, &s.EarlyLeaveDeduction)
	if err != nil {
		if err == sql.ErrNoRows {
			return s, errors.New("no_active_contract")
		}
		return s, err
	}
	return s, nil
}

// getAttendancePresenceByUserDateTx ...
func (m AttendanceCorrectionModel) getAttendancePresenceByUserDateTx(ctx context.Context, tx *sql.Tx, userID uuid.UUID, d time.Time) (*attendancePresence, error) {
	d = toWIBDate(d)

	var (
		attendanceID    sql.NullString
		status          sql.NullString
		dayStatus       sql.NullString
		checkInTakenAt  sql.NullTime
		checkOutTakenAt sql.NullTime
	)

	q := `
SELECT
  a.id,
  a.punch_status::text,
  a.day_status::text,
  ci.taken_at AS checkin_taken_at,
  co.taken_at AS checkout_taken_at
FROM sc_attendance.attendances a
LEFT JOIN sc_attendance.attendance_checkins ci ON ci.attendance_id = a.id
LEFT JOIN sc_attendance.attendance_checkouts co ON co.attendance_id = a.id
WHERE a.user_id = $1
  AND a.date = $2::date
  AND a.session_no = 1
LIMIT 1
`
	err := tx.QueryRowContext(ctx, q, userID, d.Format("2006-01-02")).Scan(
		&attendanceID,
		&status,
		&dayStatus,
		&checkInTakenAt,
		&checkOutTakenAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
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
		return nil, err
	}

	out := &attendancePresence{
		Attendance:  nil,
		HasCheckIn:  checkInTakenAt.Valid,
		HasCheckOut: checkOutTakenAt.Valid,
		CheckInAt:   nil,
		CheckOutAt:  nil,
		DayStatus:   "",
		Status:      "",
	}

	if attendanceID.Valid {
		id, err := uuid.Parse(attendanceID.String)
		if err != nil {
			return nil, err
		}
		att := responses.Attendance{
			ID: id,
		}
		if status.Valid {
			s := status.String
			att.Status = &s
			out.Status = strings.ToUpper(strings.TrimSpace(s))
		}
		if dayStatus.Valid {
			s := dayStatus.String
			att.DayStatus = &s
			out.DayStatus = strings.ToUpper(strings.TrimSpace(s))
		}
		out.Attendance = &att
	}

	if checkInTakenAt.Valid {
		t := checkInTakenAt.Time
		out.CheckInAt = &t
	}
	if checkOutTakenAt.Valid {
		t := checkOutTakenAt.Time
		out.CheckOutAt = &t
	}

	return out, nil
}

// buildAutoCheckoutAt ...
func (m AttendanceCorrectionModel) buildAutoCheckoutAt(checkInAt time.Time, correctionDate time.Time, sched scheduleSnapshot) time.Time {
	ci := assumeWIB(checkInAt)
	startAt := time.Date(
		correctionDate.Year(),
		correctionDate.Month(),
		correctionDate.Day(),
		sched.Start.Hour(),
		sched.Start.Minute(),
		0,
		0,
		wibLoc,
	)
	endAt := time.Date(
		correctionDate.Year(),
		correctionDate.Month(),
		correctionDate.Day(),
		sched.End.Hour(),
		sched.End.Minute(),
		0,
		0,
		wibLoc,
	)

	if ci.Before(startAt) {
		return endAt
	}

	extend := 0
	if sched.Extend != nil {
		extend = *sched.Extend
	}
	return endAt.Add(time.Duration(extend) * time.Minute)
}

// applyApprovedAbsentCorrectionForCheckInOnly ...
func (m AttendanceCorrectionModel) applyApprovedAbsentCorrectionForCheckInOnly(ctx context.Context, tx *sql.Tx, correctionID, attendanceID, userID, approverID uuid.UUID, correctionDate time.Time, presence *attendancePresence) error {
	if presence == nil || presence.Attendance == nil || presence.CheckInAt == nil {
		return errors.New("attendance_not_found")
	}

	sched, err := m.getScheduleByDateTx(ctx, tx, userID, correctionDate)
	if err != nil {
		return err
	}
	if !hasWorkSchedule(sched) {
		return errors.New("no_schedule_for_date")
	}

	autoCheckoutAt := m.buildAutoCheckoutAt(*presence.CheckInAt, correctionDate, sched)
	ci := assumeWIB(*presence.CheckInAt)

	workMinutes := int(autoCheckoutAt.Sub(ci).Minutes())
	if workMinutes < 0 {
		workMinutes = 0
	}
	if workMinutes > 1440 {
		workMinutes = 1440
	}

	nextPunchStatus := statusOnCheckIn(ci, sched)
	penaltyCategory := "NONE"
	penaltyPercent := 0.00
	lateMinutes := 0

	startAt := time.Date(
		correctionDate.Year(),
		correctionDate.Month(),
		correctionDate.Day(),
		sched.Start.Hour(),
		sched.Start.Minute(),
		0,
		0,
		wibLoc,
	)
	ciMin := ci.Hour()*60 + ci.Minute()
	startMin := startAt.Hour()*60 + startAt.Minute()
	if ciMin > startMin {
		lateMinutes = ciMin - startMin
	}

	if nextPunchStatus == "LATE" && sched.LateDeduction != nil {
		penaltyCategory = "LATE"
		penaltyPercent = *sched.LateDeduction
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.attendance_checkouts
(id, attendance_id, latitude_out, longitude_out, photo_out, taken_at, created_at, updated_at)
VALUES (gen_random_uuid(), $1, NULL, NULL, NULL, $2, NOW(), NOW())
`, attendanceID, autoCheckoutAt)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
UPDATE sc_attendance.attendances a
SET schedule_day_id = COALESCE(a.schedule_day_id, $2),
    scheduled_start_time = COALESCE(a.scheduled_start_time, $3),
    scheduled_end_time = COALESCE(a.scheduled_end_time, $4),
    max_late_minutes = COALESCE(a.max_late_minutes, $5),
    extend_minutes = COALESCE(a.extend_minutes, $6),
    punch_status = $7::sc_attendance.punch_status,
    day_status = `+preserveSpecialDayStatusExpr("a")+`,
    penalty_category = $8::sc_attendance.penalty_category,
    penalty_percent = $9,
    late_minutes = $10,
    work_minutes = $11,
    is_corrected = TRUE,
    correction_request_id = $12,
    correction_approved_at = NOW(),
    correction_approved_by = $13,
    updated_at = NOW()
WHERE a.id = $1
`, attendanceID, sched.DayID, sched.Start, sched.End, sched.MaxLate, sched.Extend, nextPunchStatus, penaltyCategory, penaltyPercent, lateMinutes, workMinutes, correctionID, approverID)
	return err
}

// applyApprovedAbsentCorrectionForFullAbsent ...
func (m AttendanceCorrectionModel) applyApprovedAbsentCorrectionForFullAbsent(ctx context.Context, tx *sql.Tx, correctionID, userID, approverID uuid.UUID, correctionDate time.Time, presence *attendancePresence) error {
	sched, err := m.getScheduleByDateTx(ctx, tx, userID, correctionDate)
	if err != nil {
		return err
	}
	if !hasWorkSchedule(sched) {
		return errors.New("no_schedule_for_date")
	}

	checkInAt := time.Date(
		correctionDate.Year(),
		correctionDate.Month(),
		correctionDate.Day(),
		sched.Start.Hour(),
		sched.Start.Minute(),
		0,
		0,
		wibLoc,
	)
	checkOutAt := time.Date(
		correctionDate.Year(),
		correctionDate.Month(),
		correctionDate.Day(),
		sched.End.Hour(),
		sched.End.Minute(),
		0,
		0,
		wibLoc,
	)

	workMinutes := int(checkOutAt.Sub(checkInAt).Minutes())
	if workMinutes < 0 {
		workMinutes = 0
	}

	if presence == nil || presence.Attendance == nil {
		var attendanceID uuid.UUID
		err = tx.QueryRowContext(ctx, `
INSERT INTO sc_attendance.attendances (
  id,
  user_id,
  date,
  session_no,
  schedule_day_id,
  scheduled_start_time,
  scheduled_end_time,
  max_late_minutes,
  extend_minutes,
  punch_status,
  day_status,
  penalty_category,
  penalty_percent,
  late_minutes,
  work_minutes,
  is_corrected,
  correction_request_id,
  correction_approved_at,
  correction_approved_by,
  created_at,
  updated_at
) VALUES (
  gen_random_uuid(),
  $1,
  $2::date,
  1,
  $3,
  $4,
  $5,
  $6,
  $7,
  'ON_TIME'::sc_attendance.punch_status,
  'PRESENT'::sc_attendance.day_tag,
  'NONE'::sc_attendance.penalty_category,
  0.00,
  0,
  $8,
  TRUE,
  $9,
  NOW(),
  $10,
  NOW(),
  NOW()
)
RETURNING id
`, userID, correctionDate.Format("2006-01-02"), sched.DayID, sched.Start, sched.End, sched.MaxLate, sched.Extend, workMinutes, correctionID, approverID).Scan(&attendanceID)
		if err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.attendance_checkins
(id, attendance_id, latitude_in, longitude_in, photo_in, taken_at, created_at, updated_at)
VALUES (gen_random_uuid(), $1, NULL, NULL, NULL, $2, NOW(), NOW())
`, attendanceID, checkInAt)
		if err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.attendance_checkouts
(id, attendance_id, latitude_out, longitude_out, photo_out, taken_at, created_at, updated_at)
VALUES (gen_random_uuid(), $1, NULL, NULL, NULL, $2, NOW(), NOW())
`, attendanceID, checkOutAt)
		if err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx, `
UPDATE sc_attendance.attendance_corrections
SET attendance_id = $2,
    updated_at = NOW()
WHERE id = $1
`, correctionID, attendanceID)
		return err
	}

	attendanceID := presence.Attendance.ID

	_, err = tx.ExecContext(ctx, `
UPDATE sc_attendance.attendances a
SET schedule_day_id = COALESCE(a.schedule_day_id, $2),
    scheduled_start_time = COALESCE(a.scheduled_start_time, $3),
    scheduled_end_time = COALESCE(a.scheduled_end_time, $4),
    max_late_minutes = COALESCE(a.max_late_minutes, $5),
    extend_minutes = COALESCE(a.extend_minutes, $6),
    punch_status = 'ON_TIME'::sc_attendance.punch_status,
    day_status = `+preserveSpecialDayStatusExpr("a")+`,
    penalty_category = 'NONE'::sc_attendance.penalty_category,
    penalty_percent = 0.00,
    late_minutes = 0,
    work_minutes = $7,
    is_corrected = TRUE,
    correction_request_id = $8,
    correction_approved_at = NOW(),
    correction_approved_by = $9,
    updated_at = NOW()
WHERE a.id = $1
`, attendanceID, sched.DayID, sched.Start, sched.End, sched.MaxLate, sched.Extend, workMinutes, correctionID, approverID)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.attendance_checkins
(id, attendance_id, latitude_in, longitude_in, photo_in, taken_at, created_at, updated_at)
VALUES (gen_random_uuid(), $1, NULL, NULL, NULL, $2, NOW(), NOW())
ON CONFLICT (attendance_id) DO NOTHING
`, attendanceID, checkInAt)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.attendance_checkouts
(id, attendance_id, latitude_out, longitude_out, photo_out, taken_at, created_at, updated_at)
VALUES (gen_random_uuid(), $1, NULL, NULL, NULL, $2, NOW(), NOW())
ON CONFLICT (attendance_id) DO NOTHING
`, attendanceID, checkOutAt)
	return err
}

// applyApprovedAbsentCorrection ...
func (m AttendanceCorrectionModel) applyApprovedAbsentCorrection(ctx context.Context, tx *sql.Tx, correctionID, userID, approverID uuid.UUID, correctionDate time.Time) error {
	presence, err := m.getAttendancePresenceByUserDateTx(ctx, tx, userID, correctionDate)
	if err != nil {
		return err
	}

	if presence == nil || presence.Attendance == nil {
		return m.applyApprovedAbsentCorrectionForFullAbsent(ctx, tx, correctionID, userID, approverID, correctionDate, presence)
	}
	if presence.HasCheckIn && presence.HasCheckOut {
		return errors.New("attendance_already_complete")
	}
	if presence.HasCheckIn && !presence.HasCheckOut {
		return m.applyApprovedAbsentCorrectionForCheckInOnly(ctx, tx, correctionID, presence.Attendance.ID, userID, approverID, correctionDate, presence)
	}
	if !presence.HasCheckIn && !presence.HasCheckOut {
		return m.applyApprovedAbsentCorrectionForFullAbsent(ctx, tx, correctionID, userID, approverID, correctionDate, presence)
	}
	return errors.New("invalid_absent_correction_target")
}

// ApproveCorrection ...
func (m AttendanceCorrectionModel) ApproveCorrection(ctx context.Context, id, approverID uuid.UUID, note string) (responses.AttendanceCorrection, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return responses.AttendanceCorrection{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var corrID uuid.UUID
	var userID uuid.UUID
	var attendanceID sql.NullString
	var correctionType string
	var correctionDate time.Time
	var status string

	err = tx.QueryRowContext(ctx, `
SELECT id, user_id, attendance_id, correction_type::text, correction_date, status::text
FROM sc_attendance.attendance_corrections
WHERE id = $1
LIMIT 1
`, id).Scan(&corrID, &userID, &attendanceID, &correctionType, &correctionDate, &status)
	if err != nil {
		if err == sql.ErrNoRows {
			return responses.AttendanceCorrection{}, errors.New("not_found")
		}
		return responses.AttendanceCorrection{}, err
	}

	if strings.ToUpper(status) != "SUBMITTED" {
		return responses.AttendanceCorrection{}, errors.New("already_decided")
	}

	switch strings.ToUpper(correctionType) {
	case "LATE":
		if !attendanceID.Valid {
			return responses.AttendanceCorrection{}, errors.New("attendance_not_found")
		}
		aid, err := uuid.Parse(attendanceID.String)
		if err != nil {
			return responses.AttendanceCorrection{}, err
		}
		if err := m.applyApprovedLateCorrection(ctx, tx, corrID, aid, approverID); err != nil {
			return responses.AttendanceCorrection{}, err
		}
	case "ABSENT":
		if err := m.applyApprovedAbsentCorrection(ctx, tx, corrID, userID, approverID, correctionDate); err != nil {
			return responses.AttendanceCorrection{}, err
		}
	default:
		return responses.AttendanceCorrection{}, errors.New("invalid_correction_type")
	}

	_, err = tx.ExecContext(ctx, `
UPDATE sc_attendance.attendance_corrections
SET status = 'APPROVED',
    approved_by = $2,
    approved_at = NOW(),
    reject_reason = NULL,
    updated_at = NOW()
WHERE id = $1
`, corrID, approverID)
	if err != nil {
		return responses.AttendanceCorrection{}, err
	}

	if strings.TrimSpace(note) != "" {
		_, _ = tx.ExecContext(ctx, `
UPDATE sc_attendance.attendance_corrections
SET note = COALESCE(NULLIF(TRIM(note), ''), $2),
    updated_at = NOW()
WHERE id = $1
`, corrID, strings.TrimSpace(note))
	}

	if err := tx.Commit(); err != nil {
		return responses.AttendanceCorrection{}, err
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(AttendanceCorrectionCachePrefixDetail, corrID))
	utils.InvalidateLists(m.Cache, ctx, AttendanceCorrectionCachePrefixList)
	utils.InvalidateLists(m.Cache, ctx, AttendanceCachePrefixList)
	return m.GetCorrectionOne(ctx, corrID)
}

// RejectCorrection ...
func (m AttendanceCorrectionModel) RejectCorrection(ctx context.Context, id, approverID uuid.UUID, reason string) (responses.AttendanceCorrection, error) {
	res, err := db.GetDB().Db.ExecContext(ctx, `
UPDATE sc_attendance.attendance_corrections
SET status = 'REJECTED',
    rejected_by = $2,
    rejected_at = NOW(),
    reject_reason = $3,
    updated_at = NOW()
WHERE id = $1
  AND status = 'SUBMITTED'
`, id, approverID, strings.TrimSpace(reason))
	if err != nil {
		return responses.AttendanceCorrection{}, err
	}

	aff, _ := res.RowsAffected()
	if aff == 0 {
		var exists int
		if err := db.GetDB().Db.QueryRowContext(ctx, `SELECT 1 FROM sc_attendance.attendance_corrections WHERE id = $1`, id).Scan(&exists); err != nil {
			if err == sql.ErrNoRows {
				return responses.AttendanceCorrection{}, errors.New("not_found")
			}
			return responses.AttendanceCorrection{}, err
		}
		return responses.AttendanceCorrection{}, errors.New("already_decided")
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(AttendanceCorrectionCachePrefixDetail, id))
	utils.InvalidateLists(m.Cache, ctx, AttendanceCorrectionCachePrefixList)
	return m.GetCorrectionOne(ctx, id)
}
