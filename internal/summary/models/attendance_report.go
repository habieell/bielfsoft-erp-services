package models

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/summary/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AttendanceReportModel ...
type AttendanceReportModel struct{ Cache utils.Cache }

// NewAttendanceReportModel ...
func NewAttendanceReportModel(cache utils.Cache) *AttendanceReportModel {
	return &AttendanceReportModel{Cache: cache}
}

// employeeRow ...
type employeeRow struct {
	UserID         uuid.UUID
	Name           string
	NIP            string
	CompanyID      uuid.UUID
	CompanyName    string
	OfficeID       uuid.UUID
	OfficeName     string
	DepartmentID   uuid.UUID
	DepartmentName string
	PositionID     uuid.UUID
	PositionName   string
}

// attendanceRow ...
type attendanceRow struct {
	UserID          uuid.UUID
	Date            time.Time
	CheckInAt       *time.Time
	CheckOutAt      *time.Time
	CheckInLat      *string
	CheckInLong     *string
	CheckOutLat     *string
	CheckOutLong    *string
	Note            *string
	DayStatus       string
	PunchStatus     string
	PenaltyCategory string
	WorkMinutes     int64
}

// GetReport ...
func (m AttendanceReportModel) GetReport(ctx context.Context, q responses.AttendanceReportQuery) (responses.AttendanceReport, error) {
	if q.Month < 1 || q.Month > 12 || q.Year < 1900 || q.Year > 3000 {
		return responses.AttendanceReport{}, nil
	}

	periodStart := time.Date(q.Year, time.Month(q.Month), 1, 0, 0, 0, 0, wibLoc)
	periodStart = utils.DateOnly(periodStart)
	periodEndExclusive := periodStart.AddDate(0, 1, 0)
	periodEndInclusive := periodEndExclusive.AddDate(0, 0, -1)

	out := responses.AttendanceReport{
		Period: responses.AttendanceReportPeriod{
			Month:     q.Month,
			Year:      q.Year,
			StartDate: periodStart.Format("2006-01-02"),
			EndDate:   periodEndInclusive.Format("2006-01-02"),
		},
		Filters: responses.AttendanceReportFilters{
			CompanyID:    q.CompanyID,
			OfficeID:     q.OfficeID,
			DepartmentID: q.DepartmentID,
			PositionID:   q.PositionID,
			UserID:       q.UserID,
		},
		Data: []responses.AttendanceEmployeeReport{},
	}

	employees, err := m.loadEmployees(ctx, q, periodStart, periodEndExclusive)
	if err != nil {
		return responses.AttendanceReport{}, err
	}
	if len(employees) == 0 {
		return out, nil
	}

	reports := make([]responses.AttendanceEmployeeReport, len(employees))
	indexByUser := make(map[uuid.UUID]int, len(employees))

	for i, row := range employees {
		idx := i
		indexByUser[row.UserID] = idx

		var nipPtr *string
		if strings.TrimSpace(row.NIP) != "" {
			n := strings.TrimSpace(row.NIP)
			nipPtr = &n
		}

		var officeIDPtr *uuid.UUID
		var officeNamePtr *string
		if row.OfficeID != uuid.Nil {
			id := row.OfficeID
			name := row.OfficeName
			officeIDPtr = &id
			officeNamePtr = &name
		}

		var deptIDPtr *uuid.UUID
		var deptNamePtr *string
		if row.DepartmentID != uuid.Nil {
			id := row.DepartmentID
			name := row.DepartmentName
			deptIDPtr = &id
			deptNamePtr = &name
		}

		var posIDPtr *uuid.UUID
		var posNamePtr *string
		if row.PositionID != uuid.Nil {
			id := row.PositionID
			name := row.PositionName
			posIDPtr = &id
			posNamePtr = &name
		}

		reports[idx] = responses.AttendanceEmployeeReport{
			Identity: responses.AttendanceEmployeeIdentity{
				UserID: row.UserID,
				Name:   row.Name,
				NIP:    nipPtr,
				Company: responses.CompanyRef{
					ID:   row.CompanyID,
					Name: row.CompanyName,
				},
				Office: responses.SimpleRef{
					ID:   officeIDPtr,
					Name: officeNamePtr,
				},
				Department: responses.SimpleRef{
					ID:   deptIDPtr,
					Name: deptNamePtr,
				},
				Position: responses.SimpleRef{
					ID:   posIDPtr,
					Name: posNamePtr,
				},
			},
			Summary:     responses.AttendanceEmployeeSummary{},
			Attendances: []responses.AttendanceReportRecord{},
		}
	}

	err = m.fillAttendanceDetails(ctx, q, periodStart, periodEndExclusive, indexByUser, reports)
	if err != nil {
		return responses.AttendanceReport{}, err
	}

	err = m.fillPermitSummary(ctx, q, periodStart, periodEndExclusive, indexByUser, reports)
	if err != nil {
		return responses.AttendanceReport{}, err
	}

	err = m.fillLeaveSummary(ctx, q, periodStart, periodEndExclusive, indexByUser, reports)
	if err != nil {
		return responses.AttendanceReport{}, err
	}

	err = m.fillBusinessTripSummary(ctx, q, periodStart, periodEndExclusive, indexByUser, reports)
	if err != nil {
		return responses.AttendanceReport{}, err
	}

	out.Data = reports

	return out, nil
}

// loadEmployees ...
func (m AttendanceReportModel) loadEmployees(ctx context.Context, q responses.AttendanceReportQuery, start, endExclusive time.Time) ([]employeeRow, error) {
	rows, err := db.GetDB().Db.QueryContext(ctx, `
WITH tm AS (
  SELECT $1::date AS start_date, $2::date AS end_exclusive, ($2::date - 1) AS end_inclusive
),
contracts AS (
  SELECT
    ct.user_id,
    ct.company_id,
    ct.office_id,
    ct.department_id,
    ct.position_id,
    ct.start_date,
    ct.end_date,
    ct.status,
    ROW_NUMBER() OVER (PARTITION BY ct.user_id ORDER BY ct.start_date DESC, ct.id DESC) AS rn
  FROM sc_contract.contracts ct
  JOIN tm ON TRUE
  JOIN sc_user.users u ON u.id = ct.user_id
  JOIN sc_auth.auth a ON a.id = u.auth_id
  WHERE a.role = 'EMPLOYEE'
    AND ct.start_date <= tm.end_inclusive
    AND (ct.end_date IS NULL OR ct.end_date >= tm.start_date)
    AND LOWER(ct.status::text) = 'active'
    AND ($3::uuid IS NULL OR ct.company_id = $3::uuid)
    AND ($4::uuid IS NULL OR ct.office_id = $4::uuid)
    AND ($5::uuid IS NULL OR ct.department_id = $5::uuid)
    AND ($6::uuid IS NULL OR ct.position_id = $6::uuid)
    AND ($7::uuid IS NULL OR ct.user_id = $7::uuid)
)
SELECT
  c.user_id,
  (u.first_name || ' ' || COALESCE(u.last_name, '')) AS name,
  COALESCE(u.nip, '') AS nip,
  c.company_id,
  comp.name AS company_name,
  c.office_id,
  offc.name AS office_name,
  COALESCE(c.department_id, '00000000-0000-0000-0000-000000000000'::uuid) AS department_id,
  COALESCE(dept.name, '') AS department_name,
  COALESCE(c.position_id, '00000000-0000-0000-0000-000000000000'::uuid) AS position_id,
  COALESCE(pos.name, '') AS position_name
FROM contracts c
JOIN sc_user.users u ON u.id = c.user_id
JOIN sc_company.companies comp ON comp.id = c.company_id
LEFT JOIN sc_company.offices offc ON offc.id = c.office_id
LEFT JOIN sc_company.departments dept ON dept.id = c.department_id
LEFT JOIN sc_company.positions pos ON pos.id = c.position_id
WHERE c.rn = 1
ORDER BY comp.name ASC, offc.name ASC, name ASC
`, start, endExclusive, q.CompanyID, q.OfficeID, q.DepartmentID, q.PositionID, q.UserID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := []employeeRow{}

	for rows.Next() {
		var r employeeRow
		if err := rows.Scan(
			&r.UserID,
			&r.Name,
			&r.NIP,
			&r.CompanyID,
			&r.CompanyName,
			&r.OfficeID,
			&r.OfficeName,
			&r.DepartmentID,
			&r.DepartmentName,
			&r.PositionID,
			&r.PositionName,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

// fillAttendanceDetails ...
func (m AttendanceReportModel) fillAttendanceDetails(ctx context.Context, q responses.AttendanceReportQuery, start, endExclusive time.Time, indexByUser map[uuid.UUID]int, reports []responses.AttendanceEmployeeReport) error {
	rows, err := db.GetDB().Db.QueryContext(ctx, `
WITH tm AS (
  SELECT $1::date AS start_date, $2::date AS end_exclusive, ($2::date - 1) AS end_inclusive
),
contracts AS (
  SELECT
    ct.user_id,
    ct.company_id,
    ct.office_id,
    ct.department_id,
    ct.position_id,
    ct.start_date,
    ct.end_date,
    ct.status,
    ROW_NUMBER() OVER (PARTITION BY ct.user_id ORDER BY ct.start_date DESC, ct.id DESC) AS rn
  FROM sc_contract.contracts ct
  JOIN tm ON TRUE
  JOIN sc_user.users u ON u.id = ct.user_id
  JOIN sc_auth.auth a ON a.id = u.auth_id
  WHERE a.role = 'EMPLOYEE'
    AND ct.start_date <= tm.end_inclusive
    AND (ct.end_date IS NULL OR ct.end_date >= tm.start_date)
    AND LOWER(ct.status::text) = 'active'
    AND ($3::uuid IS NULL OR ct.company_id = $3::uuid)
    AND ($4::uuid IS NULL OR ct.office_id = $4::uuid)
    AND ($5::uuid IS NULL OR ct.department_id = $5::uuid)
    AND ($6::uuid IS NULL OR ct.position_id = $6::uuid)
    AND ($7::uuid IS NULL OR ct.user_id = $7::uuid)
),
employees AS (
  SELECT DISTINCT user_id
  FROM contracts
)
SELECT
  a.user_id,
  a.date,
  cin.taken_at AS check_in_at,
  cout.taken_at AS check_out_at,
  cin.latitude_in,
  cin.longitude_in,
  cout.latitude_out,
  cout.longitude_out,
  a.note,
  a.day_status::text,
  COALESCE(a.punch_status::text, '') AS punch_status,
  a.penalty_category::text,
  COALESCE(a.work_minutes, 0) AS work_minutes
FROM sc_attendance.attendances a
JOIN tm ON TRUE
JOIN employees e ON e.user_id = a.user_id
LEFT JOIN sc_attendance.attendance_checkins cin ON cin.attendance_id = a.id
LEFT JOIN sc_attendance.attendance_checkouts cout ON cout.attendance_id = a.id
WHERE a.date >= tm.start_date
  AND a.date <= tm.end_inclusive
ORDER BY a.user_id ASC, a.date ASC
`, start, endExclusive, q.CompanyID, q.OfficeID, q.DepartmentID, q.PositionID, q.UserID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var r attendanceRow
		if err := rows.Scan(
			&r.UserID,
			&r.Date,
			&r.CheckInAt,
			&r.CheckOutAt,
			&r.CheckInLat,
			&r.CheckInLong,
			&r.CheckOutLat,
			&r.CheckOutLong,
			&r.Note,
			&r.DayStatus,
			&r.PunchStatus,
			&r.PenaltyCategory,
			&r.WorkMinutes,
		); err != nil {
			return err
		}

		idx, ok := indexByUser[r.UserID]
		if !ok {
			continue
		}

		rec := &reports[idx]

		dateStr := r.Date.In(wibLoc).Format("2006-01-02")

		var checkInStr *string
		if r.CheckInAt != nil {
			s := r.CheckInAt.In(wibLoc).Format("15:04:05")
			checkInStr = &s
		}
		var checkOutStr *string
		if r.CheckOutAt != nil {
			s := r.CheckOutAt.In(wibLoc).Format("15:04:05")
			checkOutStr = &s
		}

		upperDay := strings.ToUpper(r.DayStatus)
		upperPunch := strings.ToUpper(r.PunchStatus)
		upperPenalty := strings.ToUpper(r.PenaltyCategory)

		absStatus := ""
		if upperDay == "ABSENT" || upperPunch == "ABSENT" || upperPenalty == "ABSENT" {
			absStatus = "ABSENT"
		} else if upperPunch == "LATE" || upperPenalty == "LATE" {
			absStatus = "LATE"
		}

		record := responses.AttendanceReportRecord{
			Date:              dateStr,
			CheckInTime:       checkInStr,
			CheckInLatitude:   r.CheckInLat,
			CheckInLongitude:  r.CheckInLong,
			CheckOutTime:      checkOutStr,
			CheckOutLatitude:  r.CheckOutLat,
			CheckOutLongitude: r.CheckOutLong,
			Note:              r.Note,
			AttendanceStatus:  r.DayStatus,
			AbsenceStatus:     absStatus,
		}

		rec.Attendances = append(rec.Attendances, record)

		if upperDay == "PRESENT" {
			rec.Summary.TotalPresentDays++
		}
		if absStatus == "LATE" {
			rec.Summary.TotalLateDays++
		}
		if absStatus == "ABSENT" {
			rec.Summary.TotalAbsentDays++
		}
		if upperDay == "COMPENSATION" {
			rec.Summary.TotalCompensationDays++
		}

		if r.WorkMinutes > 0 {
			rec.Summary.TotalWorkMinutes += r.WorkMinutes
		}

		reports[idx] = *rec
	}
	if err := rows.Err(); err != nil {
		return err
	}

	return nil
}

// fillPermitSummary ...
func (m AttendanceReportModel) fillPermitSummary(ctx context.Context, q responses.AttendanceReportQuery, start, endExclusive time.Time, indexByUser map[uuid.UUID]int, reports []responses.AttendanceEmployeeReport) error {
	rows, err := db.GetDB().Db.QueryContext(ctx, `
WITH tm AS (
  SELECT $1::date AS start_date, $2::date AS end_exclusive, ($2::date - 1) AS end_inclusive
),
base AS (
  SELECT
    r.requester_id,
    r.id,
    COALESCE(r.minutes, 0) AS minutes,
    r.start_date::date AS req_start,
    COALESCE(r.end_date::date, r.start_date::date) AS req_end
  FROM sc_attendance.requests r
  JOIN tm ON TRUE
  WHERE r.kind = 'PERMIT'::sc_attendance.request_type
    AND COALESCE(r.is_canceled,false) = false
    AND r.status NOT IN ($3::sc_attendance.request_status, $4::sc_attendance.request_status)
    AND r.start_date IS NOT NULL
    AND r.start_date::date <= tm.end_inclusive
    AND COALESCE(r.end_date::date, r.start_date::date) >= tm.start_date
    AND ($5::uuid IS NULL OR r.requester_id = $5::uuid)
),
calc AS (
  SELECT
    requester_id,
    id,
    minutes,
    CASE
      WHEN LEAST(req_end, tm.end_inclusive) >= GREATEST(req_start, tm.start_date)
      THEN (LEAST(req_end, tm.end_inclusive) - GREATEST(req_start, tm.start_date) + 1)
      ELSE 0
    END AS days
  FROM base
  JOIN tm ON TRUE
)
SELECT
  requester_id,
  COUNT(1) AS req,
  COALESCE(SUM(minutes), 0) AS total_minutes,
  COALESCE(SUM(days), 0) AS total_days
FROM calc
GROUP BY requester_id
`, start, endExclusive, reqCanceled, reqRejected, q.UserID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var uid uuid.UUID
		var reqCount, totalMinutes, totalDays int64
		if err := rows.Scan(&uid, &reqCount, &totalMinutes, &totalDays); err != nil {
			return err
		}

		idx, ok := indexByUser[uid]
		if !ok {
			continue
		}

		reports[idx].Summary.TotalPermitDays = totalDays
	}
	if err := rows.Err(); err != nil {
		return err
	}

	return nil
}

// fillLeaveSummary ...
func (m AttendanceReportModel) fillLeaveSummary(ctx context.Context, q responses.AttendanceReportQuery, start, endExclusive time.Time, indexByUser map[uuid.UUID]int, reports []responses.AttendanceEmployeeReport) error {
	rows, err := db.GetDB().Db.QueryContext(ctx, `
WITH tm AS (
  SELECT $1::date AS start_date, $2::date AS end_exclusive, ($2::date - 1) AS end_inclusive
),
base AS (
  SELECT
    r.requester_id,
    r.id,
    r.start_date::date AS req_start,
    r.end_date::date AS req_end
  FROM sc_attendance.requests r
  JOIN tm ON TRUE
  WHERE r.kind = 'LEAVE'::sc_attendance.request_type
    AND COALESCE(r.is_canceled,false) = false
    AND r.status NOT IN ($3::sc_attendance.request_status, $4::sc_attendance.request_status)
    AND r.start_date IS NOT NULL
    AND r.end_date IS NOT NULL
    AND r.start_date::date <= tm.end_inclusive
    AND r.end_date::date >= tm.start_date
    AND ($5::uuid IS NULL OR r.requester_id = $5::uuid)
),
calc AS (
  SELECT
    requester_id,
    id,
    CASE
      WHEN LEAST(req_end, tm.end_inclusive) >= GREATEST(req_start, tm.start_date)
      THEN (LEAST(req_end, tm.end_inclusive) - GREATEST(req_start, tm.start_date) + 1)
      ELSE 0
    END AS days
  FROM base
  JOIN tm ON TRUE
)
SELECT
  requester_id,
  COUNT(1) FILTER (WHERE days > 0) AS req,
  COALESCE(SUM(days), 0) AS total_days
FROM calc
GROUP BY requester_id
`, start, endExclusive, reqCanceled, reqRejected, q.UserID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var uid uuid.UUID
		var reqCount, totalDays int64
		if err := rows.Scan(&uid, &reqCount, &totalDays); err != nil {
			return err
		}

		idx, ok := indexByUser[uid]
		if !ok {
			continue
		}

		reports[idx].Summary.TotalLeaveDays = totalDays
	}
	if err := rows.Err(); err != nil {
		return err
	}

	return nil
}

// fillBusinessTripSummary ...
func (m AttendanceReportModel) fillBusinessTripSummary(ctx context.Context, q responses.AttendanceReportQuery, start, endExclusive time.Time, indexByUser map[uuid.UUID]int, reports []responses.AttendanceEmployeeReport) error {
	rows, err := db.GetDB().Db.QueryContext(ctx, `
WITH tm AS (
  SELECT $1::date AS start_date, $2::date AS end_exclusive, ($2::date - 1) AS end_inclusive
),
base AS (
  SELECT
    r.requester_id,
    r.id,
    r.start_date::date AS req_start,
    r.end_date::date AS req_end
  FROM sc_attendance.requests r
  JOIN tm ON TRUE
  WHERE r.kind = 'BUSINESS_TRIP'::sc_attendance.request_type
    AND COALESCE(r.is_canceled,false) = false
    AND r.status NOT IN ($3::sc_attendance.request_status, $4::sc_attendance.request_status)
    AND r.start_date IS NOT NULL
    AND r.end_date IS NOT NULL
    AND r.start_date::date <= tm.end_inclusive
    AND r.end_date::date >= tm.start_date
    AND ($5::uuid IS NULL OR r.requester_id = $5::uuid)
),
calc AS (
  SELECT
    requester_id,
    id,
    CASE
      WHEN LEAST(req_end, tm.end_inclusive) >= GREATEST(req_start, tm.start_date)
      THEN (LEAST(req_end, tm.end_inclusive) - GREATEST(req_start, tm.start_date) + 1)
      ELSE 0
    END AS days
  FROM base
  JOIN tm ON TRUE
)
SELECT
  requester_id,
  COUNT(1) FILTER (WHERE days > 0) AS req,
  COALESCE(SUM(days), 0) AS total_days
FROM calc
GROUP BY requester_id
`, start, endExclusive, reqCanceled, reqRejected, q.UserID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var uid uuid.UUID
		var reqCount, totalDays int64
		if err := rows.Scan(&uid, &reqCount, &totalDays); err != nil {
			return err
		}

		idx, ok := indexByUser[uid]
		if !ok {
			continue
		}

		reports[idx].Summary.TotalBusinessTripDays = totalDays
	}
	if err := rows.Err(); err != nil {
		return err
	}

	return nil
}
