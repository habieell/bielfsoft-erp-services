package models

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/summary/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AttendanceMeSummaryModel ...
type AttendanceMeSummaryModel struct{ Cache utils.Cache }

// NewAttendanceMeSummaryModel ...
func NewAttendanceMeSummaryModel(cache utils.Cache) *AttendanceMeSummaryModel {
	return &AttendanceMeSummaryModel{Cache: cache}
}

const AttendanceMeSummaryPrefix = "summary_attendance_me"

const (
	reqApproved  = "APPROVED"
	reqRejected  = "REJECTED"
	reqCanceled  = "CANCELED"
	reqSubmitted = "SUBMITTED"
	reqInReview  = "IN_REVIEW"
)

// nowWIB ...
func nowWIB() time.Time { return time.Now().In(wibLoc) }

// dateRangeRequest ...
func dateRangeRequest(from, to time.Time) (time.Time, time.Time) {
	ff := dateOnlyWIB(from)
	tt := dateOnlyWIB(to)
	return ff, tt
}

// clampAttendanceRangeToToday ...
func clampAttendanceRangeToToday(from, to, today time.Time) (time.Time, time.Time) {
	ff := dateOnlyWIB(from)
	tt := dateOnlyWIB(to)
	td := dateOnlyWIB(today)

	if tt.After(td) {
		tt = td
	}
	return ff, tt
}

// GetSummary ...
func (m AttendanceMeSummaryModel) GetSummary(ctx context.Context, q responses.AttendanceSummaryQuery) (responses.AttendanceMeSummary, error) {
	cs := strings.TrimSpace(q.ContractStatus)
	if cs == "" {
		cs = "ACTIVE"
	}
	q.ContractStatus = strings.ToUpper(cs)

	now := nowWIB()
	today := dateOnlyWIB(now)

	reqFrom, reqTo := dateRangeRequest(q.FromDate, q.ToDate)
	attFrom, attTo := clampAttendanceRangeToToday(q.FromDate, q.ToDate, today)

	out := responses.AttendanceMeSummary{
		UserID:   q.UserID,
		FromDate: reqFrom.Format("2006-01-02"),
		ToDate:   reqTo.Format("2006-01-02"),
		Summary: responses.AttendanceTopSummary{
			Absence: responses.AbsenceMonthComparison{
				LastMonth:    responses.AbsenceMonthStat{MonthLabel: monthLabelID(monthStart(now.AddDate(0, -1, 0)))},
				CurrentMonth: responses.AbsenceMonthStat{MonthLabel: monthLabelID(monthStart(now))},
			},
			Leave: responses.LeaveBalanceSummary{Year: today.Year()},
		},
		Attendance:   responses.AttendanceBlock{Detail: responses.AttendanceDetail{}},
		Permit:       responses.PermitBlock{Detail: responses.PermitDetail{}},
		Leave:        responses.LeaveBlock{Detail: responses.LeaveDetail{}},
		BusinessTrip: responses.BusinessTripBlock{Detail: responses.BusinessTripDetail{}},
	}

	if q.UserID == nil {
		return out, nil
	}

	if reqFrom.After(reqTo) {
		return out, nil
	}

	summaryAbsence, summaryLeave, err := m.buildTopSummary(ctx, q, now, today)
	if err != nil {
		return responses.AttendanceMeSummary{}, err
	}
	out.Summary = responses.AttendanceTopSummary{
		Absence: summaryAbsence,
		Leave:   summaryLeave,
	}

	var totalDays, totalPresent, totalLate, totalAbsent int64
	if !attFrom.After(attTo) {
		err = db.GetDB().Db.QueryRowContext(ctx, `
WITH p AS (
  SELECT $1::date AS d_start, $2::date AS d_end
),
days AS (
  SELECT d.date, d.day_of_week
  FROM sc_calendar.days d
  JOIN p ON TRUE
  WHERE d.date BETWEEN p.d_start AND p.d_end
    AND d.is_working_day = true
),
contracts AS (
  SELECT
    ct.user_id,
    ct.attendance_mode,
    ct.work_schedules_id,
    ct.start_date,
    ct.end_date
  FROM sc_contract.contracts ct
  JOIN p ON TRUE
  WHERE ct.user_id = $3::uuid
    AND ct.start_date <= p.d_end
    AND (ct.end_date IS NULL OR ct.end_date >= p.d_start)
    AND LOWER(ct.status::text) = LOWER($4::text)
),
expected AS (
  SELECT DISTINCT
    c.user_id,
    d.date
  FROM contracts c
  JOIN days d
    ON d.date >= c.start_date
   AND d.date <= COALESCE(c.end_date, DATE '9999-12-31')
  WHERE
    c.attendance_mode = 'FLEXIBLE'
    OR (
      c.attendance_mode = 'SCHEDULED'
      AND c.work_schedules_id IS NOT NULL
      AND EXISTS (
        SELECT 1
        FROM sc_company.work_schedules_days wsd
        WHERE wsd.work_schedules_id = c.work_schedules_id
          AND wsd.weekday = (
            CASE d.day_of_week
              WHEN 0 THEN 'SUN'::sc_company.weekday
              WHEN 1 THEN 'MON'::sc_company.weekday
              WHEN 2 THEN 'TUE'::sc_company.weekday
              WHEN 3 THEN 'WED'::sc_company.weekday
              WHEN 4 THEN 'THU'::sc_company.weekday
              WHEN 5 THEN 'FRI'::sc_company.weekday
              WHEN 6 THEN 'SAT'::sc_company.weekday
            END
          )
          AND wsd.start_time IS NOT NULL
          AND wsd.end_time IS NOT NULL
      )
    )
),
covered AS (
  SELECT DISTINCT e.user_id, e.date
  FROM expected e
  LEFT JOIN sc_attendance.attendances a
    ON a.user_id = e.user_id
   AND a.date = e.date
  LEFT JOIN LATERAL (
    SELECT 1 AS ok
    FROM sc_attendance.requests r
    WHERE r.requester_id = e.user_id
      AND COALESCE(r.is_canceled,false) = false
      AND r.status = 'APPROVED'
      AND (
        (r.kind = 'PERMIT' AND r.start_date IS NOT NULL AND r.start_date::date = e.date)
        OR
        (r.kind IN ('LEAVE','BUSINESS_TRIP')
          AND r.start_date IS NOT NULL AND r.end_date IS NOT NULL
          AND e.date BETWEEN r.start_date::date AND r.end_date::date
        )
      )
    LIMIT 1
  ) req ON TRUE
  WHERE
    (
      a.id IS NOT NULL
      AND a.day_status IS DISTINCT FROM 'ABSENT'
      AND a.penalty_category <> 'ABSENT'
      AND (a.punch_status IS NULL OR a.punch_status <> 'ABSENT')
    )
    OR req.ok IS NOT NULL
),
present_nonlate AS (
  SELECT COUNT(1) AS cnt
  FROM expected e
  JOIN sc_attendance.attendances a
    ON a.user_id = e.user_id
   AND a.date = e.date
  WHERE a.day_status = 'PRESENT'
    AND (a.punch_status IS NULL OR a.punch_status <> 'LATE')
    AND a.penalty_category <> 'LATE'
),
late AS (
  SELECT COUNT(1) AS cnt
  FROM expected e
  JOIN sc_attendance.attendances a
    ON a.user_id = e.user_id
   AND a.date = e.date
  WHERE a.day_status = 'PRESENT'
    AND (a.punch_status = 'LATE' OR a.penalty_category = 'LATE')
),
absent AS (
  SELECT COUNT(1) AS cnt
  FROM expected e
  LEFT JOIN covered c
    ON c.user_id = e.user_id
   AND c.date = e.date
  WHERE c.user_id IS NULL
)
SELECT
  (SELECT COUNT(1) FROM expected) AS total_days,
  (SELECT cnt FROM present_nonlate) AS total_present,
  (SELECT cnt FROM late) AS total_late,
  (SELECT cnt FROM absent) AS total_absent
`, attFrom, attTo, q.UserID, q.ContractStatus).Scan(&totalDays, &totalPresent, &totalLate, &totalAbsent)
		if err != nil {
			return responses.AttendanceMeSummary{}, err
		}
	}

	var permitApproved, permitRejected, permitPending int64
	err = db.GetDB().Db.QueryRowContext(ctx, `
SELECT
  COUNT(1) FILTER (WHERE r.status = $4::sc_attendance.request_status) AS approved,
  COUNT(1) FILTER (WHERE r.status = $5::sc_attendance.request_status) AS rejected,
  COUNT(1) FILTER (WHERE r.status IN ($6::sc_attendance.request_status, $7::sc_attendance.request_status)) AS pending
FROM sc_attendance.requests r
WHERE r.kind = 'PERMIT'
  AND COALESCE(r.is_canceled,false) = false
  AND r.status <> $8::sc_attendance.request_status
  AND r.start_date IS NOT NULL
  AND r.start_date::date BETWEEN $1::date AND $2::date
  AND r.requester_id = $3::uuid
`, reqFrom, reqTo, q.UserID, reqApproved, reqRejected, reqSubmitted, reqInReview, reqCanceled).
		Scan(&permitApproved, &permitRejected, &permitPending)
	if err != nil {
		return responses.AttendanceMeSummary{}, err
	}
	permitTotal := permitApproved + permitRejected + permitPending

	var leaveApprovedDays, leaveApproved, leaveRejected, leavePending int64
	err = db.GetDB().Db.QueryRowContext(ctx, `
WITH p AS (
  SELECT $1::date AS d_start, $2::date AS d_end
),
base AS (
  SELECT
    r.status,
    GREATEST(r.start_date::date, p.d_start) AS o_start,
    LEAST(r.end_date::date, p.d_end) AS o_end
  FROM sc_attendance.requests r
  JOIN p ON TRUE
  WHERE r.kind = 'LEAVE'
    AND COALESCE(r.is_canceled,false) = false
    AND r.status <> $6::sc_attendance.request_status
    AND r.start_date IS NOT NULL
    AND r.end_date IS NOT NULL
    AND r.start_date::date <= p.d_end
    AND r.end_date::date >= p.d_start
    AND r.requester_id = $3::uuid
),
calc AS (
  SELECT
    status,
    CASE WHEN o_end >= o_start THEN (o_end - o_start + 1) ELSE 0 END AS overlap_days
  FROM base
)
SELECT
  COALESCE(SUM(overlap_days) FILTER (WHERE status = $4::sc_attendance.request_status), 0) AS approved_days,
  COUNT(1) FILTER (WHERE status = $4::sc_attendance.request_status) AS approved,
  COUNT(1) FILTER (WHERE status = $5::sc_attendance.request_status) AS rejected,
  COUNT(1) FILTER (WHERE status IN ($7::sc_attendance.request_status, $8::sc_attendance.request_status)) AS pending
FROM calc
`, reqFrom, reqTo, q.UserID, reqApproved, reqRejected, reqCanceled, reqSubmitted, reqInReview).
		Scan(&leaveApprovedDays, &leaveApproved, &leaveRejected, &leavePending)
	if err != nil {
		return responses.AttendanceMeSummary{}, err
	}
	leaveTotal := leaveApproved + leaveRejected + leavePending

	var btApprovedDays, btApproved, btRejected, btPending int64
	err = db.GetDB().Db.QueryRowContext(ctx, `
WITH p AS (
  SELECT $1::date AS d_start, $2::date AS d_end
),
base AS (
  SELECT
    r.status,
    GREATEST(r.start_date::date, p.d_start) AS o_start,
    LEAST(r.end_date::date, p.d_end) AS o_end
  FROM sc_attendance.requests r
  JOIN p ON TRUE
  WHERE r.kind = 'BUSINESS_TRIP'
    AND COALESCE(r.is_canceled,false) = false
    AND r.status <> $6::sc_attendance.request_status
    AND r.start_date IS NOT NULL
    AND r.end_date IS NOT NULL
    AND r.start_date::date <= p.d_end
    AND r.end_date::date >= p.d_start
    AND r.requester_id = $3::uuid
),
calc AS (
  SELECT
    status,
    CASE WHEN o_end >= o_start THEN (o_end - o_start + 1) ELSE 0 END AS overlap_days
  FROM base
)
SELECT
  COALESCE(SUM(overlap_days) FILTER (WHERE status = $4::sc_attendance.request_status), 0) AS approved_days,
  COUNT(1) FILTER (WHERE status = $4::sc_attendance.request_status) AS approved,
  COUNT(1) FILTER (WHERE status = $5::sc_attendance.request_status) AS rejected,
  COUNT(1) FILTER (WHERE status IN ($7::sc_attendance.request_status, $8::sc_attendance.request_status)) AS pending
FROM calc
`, reqFrom, reqTo, q.UserID, reqApproved, reqRejected, reqCanceled, reqSubmitted, reqInReview).
		Scan(&btApprovedDays, &btApproved, &btRejected, &btPending)
	if err != nil {
		return responses.AttendanceMeSummary{}, err
	}
	btTotal := btApproved + btRejected + btPending

	out.Attendance = responses.AttendanceBlock{
		Total: totalDays,
		Detail: responses.AttendanceDetail{
			TotalDays:    totalDays,
			TotalPresent: totalPresent,
			TotalLate:    totalLate,
			TotalAbsent:  totalAbsent,
		},
	}

	out.Permit = responses.PermitBlock{
		Total: permitTotal,
		Detail: responses.PermitDetail{
			Approved: permitApproved,
			Rejected: permitRejected,
			Pending:  permitPending,
		},
	}

	out.Leave = responses.LeaveBlock{
		Total: leaveTotal,
		Detail: responses.LeaveDetail{
			ApprovedDays: leaveApprovedDays,
			Approved:     leaveApproved,
			Rejected:     leaveRejected,
			Pending:      leavePending,
		},
	}

	out.BusinessTrip = responses.BusinessTripBlock{
		Total: btTotal,
		Detail: responses.BusinessTripDetail{
			ApprovedDays: btApprovedDays,
			Approved:     btApproved,
			Rejected:     btRejected,
			Pending:      btPending,
		},
	}

	return out, nil
}

// buildTopSummary ...
func (m AttendanceMeSummaryModel) buildTopSummary(ctx context.Context, q responses.AttendanceSummaryQuery, now time.Time, today time.Time) (responses.AbsenceMonthComparison, responses.LeaveBalanceSummary, error) {
	curStart := monthStart(now)
	nextStart := monthStart(now.AddDate(0, 1, 0))
	lastStart := monthStart(now.AddDate(0, -1, 0))

	lastAttEnd := curStart
	curAttEnd := clampEndExclusiveToToday(nextStart, today)

	lastStat, err := m.getAbsenceMonthStat(ctx, q, lastStart, curStart, lastStart, lastAttEnd)
	if err != nil {
		return responses.AbsenceMonthComparison{}, responses.LeaveBalanceSummary{}, err
	}

	curStat, err := m.getAbsenceMonthStat(ctx, q, curStart, nextStart, curStart, curAttEnd)
	if err != nil {
		return responses.AbsenceMonthComparison{}, responses.LeaveBalanceSummary{}, err
	}

	abs := responses.AbsenceMonthComparison{
		LastMonth:       lastStat,
		CurrentMonth:    curStat,
		IncreasePercent: calcIncreasePercent(lastStat.TotalDays, curStat.TotalDays),
	}

	leave, err := m.getLeaveBalanceSummary(ctx, q, now)
	if err != nil {
		return responses.AbsenceMonthComparison{}, responses.LeaveBalanceSummary{}, err
	}

	return abs, leave, nil
}

// getAbsenceMonthStat ...
func (m AttendanceMeSummaryModel) getAbsenceMonthStat(
	ctx context.Context,
	q responses.AttendanceSummaryQuery,
	reqStart time.Time,
	reqEndExclusive time.Time,
	attStart time.Time,
	attEndExclusive time.Time,
) (responses.AbsenceMonthStat, error) {
	var workTotalDays, workPresent, workLate, workAbsent int64
	var permitReq, permitMinutes, btReq, btDays, leaveReq, leaveDays int64

	err := db.GetDB().Db.QueryRowContext(ctx, `
WITH p_req AS (
  SELECT $1::date AS req_start, $2::date AS req_end, ($2::date - 1) AS req_end_incl
),
p_att AS (
  SELECT $3::date AS att_start, $4::date AS att_end, ($4::date - 1) AS att_end_incl
),
days AS (
  SELECT d.date, d.day_of_week
  FROM sc_calendar.days d
  JOIN p_att ON TRUE
  WHERE d.date >= p_att.att_start
    AND d.date <  p_att.att_end
    AND d.is_working_day = true
),
contracts AS (
  SELECT
    ct.user_id,
    ct.attendance_mode,
    ct.work_schedules_id,
    ct.start_date,
    ct.end_date
  FROM sc_contract.contracts ct
  JOIN p_att ON TRUE
  WHERE ct.user_id = $5::uuid
    AND ct.start_date <= p_att.att_end_incl
    AND (ct.end_date IS NULL OR ct.end_date >= p_att.att_start)
    AND LOWER(ct.status::text) = LOWER($6::text)
),
expected AS (
  SELECT DISTINCT
    c.user_id,
    d.date
  FROM contracts c
  JOIN days d
    ON d.date >= c.start_date
   AND d.date <= COALESCE(c.end_date, DATE '9999-12-31')
  WHERE
    c.attendance_mode = 'FLEXIBLE'
    OR (
      c.attendance_mode = 'SCHEDULED'
      AND c.work_schedules_id IS NOT NULL
      AND EXISTS (
        SELECT 1
        FROM sc_company.work_schedules_days wsd
        WHERE wsd.work_schedules_id = c.work_schedules_id
          AND wsd.weekday = (
            CASE d.day_of_week
              WHEN 0 THEN 'SUN'::sc_company.weekday
              WHEN 1 THEN 'MON'::sc_company.weekday
              WHEN 2 THEN 'TUE'::sc_company.weekday
              WHEN 3 THEN 'WED'::sc_company.weekday
              WHEN 4 THEN 'THU'::sc_company.weekday
              WHEN 5 THEN 'FRI'::sc_company.weekday
              WHEN 6 THEN 'SAT'::sc_company.weekday
            END
          )
          AND wsd.start_time IS NOT NULL
          AND wsd.end_time IS NOT NULL
      )
    )
),
covered AS (
  SELECT DISTINCT e.user_id, e.date
  FROM expected e
  LEFT JOIN sc_attendance.attendances a
    ON a.user_id = e.user_id
   AND a.date = e.date
  LEFT JOIN LATERAL (
    SELECT 1 AS ok
    FROM sc_attendance.requests r
    WHERE r.requester_id = e.user_id
      AND COALESCE(r.is_canceled,false) = false
      AND r.status = 'APPROVED'
      AND (
        (r.kind = 'PERMIT' AND r.start_date IS NOT NULL AND r.start_date::date = e.date)
        OR
        (r.kind IN ('LEAVE','BUSINESS_TRIP')
          AND r.start_date IS NOT NULL AND r.end_date IS NOT NULL
          AND e.date BETWEEN r.start_date::date AND r.end_date::date
        )
      )
    LIMIT 1
  ) req ON TRUE
  WHERE
    (
      a.id IS NOT NULL
      AND a.day_status IS DISTINCT FROM 'ABSENT'
      AND a.penalty_category <> 'ABSENT'
      AND (a.punch_status IS NULL OR a.punch_status <> 'ABSENT')
    )
    OR req.ok IS NOT NULL
),
present_nonlate AS (
  SELECT COUNT(1) AS cnt
  FROM expected e
  JOIN sc_attendance.attendances a
    ON a.user_id = e.user_id
   AND a.date = e.date
  WHERE a.day_status = 'PRESENT'
    AND (a.punch_status IS NULL OR a.punch_status <> 'LATE')
    AND a.penalty_category <> 'LATE'
),
late AS (
  SELECT COUNT(1) AS cnt
  FROM expected e
  JOIN sc_attendance.attendances a
    ON a.user_id = e.user_id
   AND a.date = e.date
  WHERE a.day_status = 'PRESENT'
    AND (a.punch_status = 'LATE' OR a.penalty_category = 'LATE')
),
absent AS (
  SELECT COUNT(1) AS days
  FROM expected e
  LEFT JOIN covered c
    ON c.user_id = e.user_id
   AND c.date = e.date
  WHERE c.user_id IS NULL
),
permit AS (
  SELECT
    COUNT(1) AS req,
    COALESCE(SUM(COALESCE(r.minutes, 0)), 0) AS minutes
  FROM sc_attendance.requests r
  JOIN p_req ON TRUE
  WHERE r.kind = 'PERMIT'
    AND COALESCE(r.is_canceled,false) = false
    AND r.status NOT IN ($7::sc_attendance.request_status, $8::sc_attendance.request_status)
    AND r.start_date IS NOT NULL
    AND r.start_date::date >= p_req.req_start
    AND r.start_date::date <= p_req.req_end_incl
    AND r.requester_id = $5::uuid
),
bt AS (
  SELECT
    COUNT(1) AS req,
    COALESCE(SUM(
      CASE
        WHEN LEAST(r.end_date::date, p_req.req_end_incl) >= GREATEST(r.start_date::date, p_req.req_start)
        THEN (LEAST(r.end_date::date, p_req.req_end_incl) - GREATEST(r.start_date::date, p_req.req_start) + 1)
        ELSE 0
      END
    ), 0) AS days
  FROM sc_attendance.requests r
  JOIN p_req ON TRUE
  WHERE r.kind = 'BUSINESS_TRIP'
    AND COALESCE(r.is_canceled,false) = false
    AND r.status NOT IN ($7::sc_attendance.request_status, $8::sc_attendance.request_status)
    AND r.start_date IS NOT NULL
    AND r.end_date IS NOT NULL
    AND r.start_date::date <= p_req.req_end_incl
    AND r.end_date::date >= p_req.req_start
    AND r.requester_id = $5::uuid
),
lv AS (
  SELECT
    COUNT(1) AS req,
    COALESCE(SUM(
      CASE
        WHEN LEAST(r.end_date::date, p_req.req_end_incl) >= GREATEST(r.start_date::date, p_req.req_start)
        THEN (LEAST(r.end_date::date, p_req.req_end_incl) - GREATEST(r.start_date::date, p_req.req_start) + 1)
        ELSE 0
      END
    ), 0) AS days
  FROM sc_attendance.requests r
  JOIN p_req ON TRUE
  WHERE r.kind = 'LEAVE'
    AND COALESCE(r.is_canceled,false) = false
    AND r.status NOT IN ($7::sc_attendance.request_status, $8::sc_attendance.request_status)
    AND r.start_date IS NOT NULL
    AND r.end_date IS NOT NULL
    AND r.start_date::date <= p_req.req_end_incl
    AND r.end_date::date >= p_req.req_start
    AND r.requester_id = $5::uuid
)
SELECT
  (SELECT COUNT(1) FROM expected) AS work_total_days,
  (SELECT cnt FROM present_nonlate) AS work_present,
  (SELECT cnt FROM late) AS work_late,
  (SELECT days FROM absent) AS work_absent,

  (SELECT req FROM permit) AS permit_req,
  (SELECT minutes FROM permit) AS permit_minutes,
  (SELECT req FROM bt) AS bt_req,
  (SELECT days FROM bt) AS bt_days,
  (SELECT req FROM lv) AS leave_req,
  (SELECT days FROM lv) AS leave_days
`, reqStart, reqEndExclusive, attStart, attEndExclusive, q.UserID, q.ContractStatus, reqCanceled, reqRejected).
		Scan(
			&workTotalDays, &workPresent, &workLate, &workAbsent,
			&permitReq, &permitMinutes, &btReq, &btDays,
			&leaveReq, &leaveDays,
		)
	if err != nil {
		return responses.AbsenceMonthStat{}, err
	}

	totalAbsenceDays := workAbsent + btDays + leaveDays
	totalReq := permitReq + btReq + leaveReq

	return responses.AbsenceMonthStat{
		MonthLabel:         monthLabelID(reqStart),
		TotalDays:          totalAbsenceDays,
		TotalRequests:      totalReq,
		TotalPermitMinutes: permitMinutes,
		Detail: responses.AbsenceDetailByType{
			Attendance: responses.AttendanceDetail{
				TotalDays:    workTotalDays,
				TotalPresent: workPresent,
				TotalLate:    workLate,
				TotalAbsent:  workAbsent,
			},
			BusinessTrip: responses.AbsenceMetric{Requests: btReq, Days: btDays},
			Leave:        responses.AbsenceMetric{Requests: leaveReq, Days: leaveDays},
			Permit:       responses.PermitMetric{Requests: permitReq, Minutes: permitMinutes},
		},
	}, nil
}

// getLeaveBalanceSummary ...
func (m AttendanceMeSummaryModel) getLeaveBalanceSummary(ctx context.Context, q responses.AttendanceSummaryQuery, now time.Time) (responses.LeaveBalanceSummary, error) {
	today := utils.DateOnly(now.In(wibLoc))

	if q.UserID == nil {
		yy := today.Year()
		return responses.LeaveBalanceSummary{
			Year:          yy,
			ValidFrom:     "",
			ValidUntil:    "",
			QuotaDays:     0,
			UsedDays:      0,
			RemainingDays: 0,
			UsagePercent:  0,
		}, nil
	}

	var year int
	var validFrom time.Time
	var validUntil time.Time
	var quota int64
	var remaining int64

	err := db.GetDB().Db.QueryRowContext(ctx, `
SELECT
  alb.year,
  alb.valid_from,
  alb.valid_until,
  alb.quota_days,
  alb.remaining_days
FROM sc_attendance.annual_leave_balances alb
WHERE alb.user_id = $1::uuid
  AND $2::date BETWEEN alb.valid_from AND alb.valid_until
ORDER BY alb.valid_from DESC, alb.created_at DESC
LIMIT 1
`, *q.UserID, today).Scan(&year, &validFrom, &validUntil, &quota, &remaining)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			yy := today.Year()
			return responses.LeaveBalanceSummary{
				Year:          yy,
				ValidFrom:     "",
				ValidUntil:    "",
				QuotaDays:     0,
				UsedDays:      0,
				RemainingDays: 0,
				UsagePercent:  0,
			}, nil
		}
		return responses.LeaveBalanceSummary{}, err
	}

	used := quota - remaining
	if used < 0 {
		used = 0
	}
	if remaining < 0 {
		remaining = 0
	}
	if remaining > quota {
		remaining = quota
		used = 0
	}

	usage := 0.0
	if quota > 0 {
		usage = (float64(used) / float64(quota)) * 100
	}

	return responses.LeaveBalanceSummary{
		Year:          year,
		ValidFrom:     validFrom.Format("2006-01-02"),
		ValidUntil:    validUntil.Format("2006-01-02"),
		QuotaDays:     quota,
		UsedDays:      used,
		RemainingDays: remaining,
		UsagePercent:  usage,
	}, nil
}

// calcIncreasePercent ...
func calcIncreasePercent(last, current int64) float64 {
	return calcChangePercent(last, current)
}
