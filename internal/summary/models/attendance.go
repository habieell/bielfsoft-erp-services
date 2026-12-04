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

// AttendanceSummaryModel ...
type AttendanceSummaryModel struct{ Cache utils.Cache }

// NewAttendanceSummaryModel ...
func NewAttendanceSummaryModel(cache utils.Cache) *AttendanceSummaryModel {
	return &AttendanceSummaryModel{Cache: cache}
}

const AttendanceSummaryPrefix = "summary_attendance_slim"

// officeNode
type officeNode struct {
	Office responses.OfficeRef
}

// permitAgg
type permitAgg struct {
	Requests     int64
	TotalMinutes int64
	TotalDays    int64
}

// dayAgg
type dayAgg struct {
	Requests  int64
	TotalDays int64
}

var wibLoc = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return loc
}()

// dateOnlyWIB
func dateOnlyWIB(t time.Time) time.Time { return utils.DateOnly(t.In(wibLoc)) }

// startOfNextDayWIB
func startOfNextDayWIB(d time.Time) time.Time {
	dd := dateOnlyWIB(d)
	y, m, day := dd.Date()
	return time.Date(y, m, day+1, 0, 0, 0, 0, wibLoc)
}

// clampEndExclusiveToToday
func clampEndExclusiveToToday(nextStart time.Time, now time.Time) time.Time {
	tomorrow := startOfNextDayWIB(now)
	if tomorrow.Before(nextStart) {
		return tomorrow
	}
	return nextStart
}

// GetSummary ...
func (m AttendanceSummaryModel) GetSummary(ctx context.Context, q responses.AttendanceSummaryQuery) (responses.AttendanceSummary, error) {
	contractStatus := strings.TrimSpace(q.ContractStatus)
	if contractStatus == "" {
		contractStatus = "ACTIVE"
	}
	q.ContractStatus = strings.ToUpper(contractStatus)

	now := time.Now().In(wibLoc)
	lastStart, curStart, nextStart := monthBounds(now)

	curEndAttendance := clampEndExclusiveToToday(nextStart, now)
	curEndRequests := nextStart

	out := responses.AttendanceSummary{
		Date: responses.AttendanceDate{
			From: q.FromDate.Format("2006-01-02"),
			To:   q.ToDate.Format("2006-01-02"),
		},
		Companies: []responses.AttendanceCompanySummary{},
	}

	companies, officesByCompany, officeMap, err := m.loadCompanyOfficeTree(ctx, q)
	if err != nil {
		return responses.AttendanceSummary{}, err
	}
	out.Companies = companies

	if len(out.Companies) == 0 {
		return out, nil
	}

	empCompany, empOffice, err := m.getEmployeeAgg(ctx, q)
	if err != nil {
		return responses.AttendanceSummary{}, err
	}

	lastPresentCompany, lastPresentOffice, err := m.getPresentAgg(ctx, q, lastStart, curStart)
	if err != nil {
		return responses.AttendanceSummary{}, err
	}
	lastAbsentCompany, lastAbsentOffice, err := m.getAbsentAgg(ctx, q, lastStart, curStart)
	if err != nil {
		return responses.AttendanceSummary{}, err
	}
	lastPermitCompany, lastPermitOffice, err := m.getPermitAgg(ctx, q, lastStart, curStart)
	if err != nil {
		return responses.AttendanceSummary{}, err
	}
	lastLeaveCompany, lastLeaveOffice, err := m.getLeaveAgg(ctx, q, lastStart, curStart)
	if err != nil {
		return responses.AttendanceSummary{}, err
	}
	lastBTCompany, lastBTOffice, err := m.getBusinessTripAgg(ctx, q, lastStart, curStart)
	if err != nil {
		return responses.AttendanceSummary{}, err
	}

	curPresentCompany, curPresentOffice, err := m.getPresentAgg(ctx, q, curStart, curEndAttendance)
	if err != nil {
		return responses.AttendanceSummary{}, err
	}
	curAbsentCompany, curAbsentOffice, err := m.getAbsentAgg(ctx, q, curStart, curEndAttendance)
	if err != nil {
		return responses.AttendanceSummary{}, err
	}
	curPermitCompany, curPermitOffice, err := m.getPermitAgg(ctx, q, curStart, curEndRequests)
	if err != nil {
		return responses.AttendanceSummary{}, err
	}
	curLeaveCompany, curLeaveOffice, err := m.getLeaveAgg(ctx, q, curStart, curEndRequests)
	if err != nil {
		return responses.AttendanceSummary{}, err
	}
	curBTCompany, curBTOffice, err := m.getBusinessTripAgg(ctx, q, curStart, curEndRequests)
	if err != nil {
		return responses.AttendanceSummary{}, err
	}

	lastLabel := monthLabelID(lastStart)
	curLabel := monthLabelID(curStart)

	for i := range out.Companies {
		cn := &out.Companies[i]
		cid := cn.Company.ID

		cn.TotalEmployees = empCompany[cid]

		lastPresent := lastPresentCompany[cid]
		curPresent := curPresentCompany[cid]

		cn.Attendance = responses.AttendanceCompare{
			LastMonth: responses.MonthAttendance{
				MonthLabel:  lastLabel,
				PresentDays: lastPresent,
			},
			CurrentMonth: responses.MonthAttendance{
				MonthLabel:  curLabel,
				PresentDays: curPresent,
			},
			ChangePercent: calcChangePercent(lastPresent, curPresent),
		}

		cn.Absence = responses.AbsenceCompare{
			LastMonth: responses.AbsenceDetail{
				Absent: responses.AbsentAbsence{
					TotalDays: lastAbsentCompany[cid],
				},
				Permit: responses.PermitAbsence{
					Requests:     lastPermitCompany[cid].Requests,
					TotalMinutes: lastPermitCompany[cid].TotalMinutes,
					TotalDays:    lastPermitCompany[cid].TotalDays,
				},
				Leave: responses.DayAbsence{
					Requests:  lastLeaveCompany[cid].Requests,
					TotalDays: lastLeaveCompany[cid].TotalDays,
				},
				BusinessTrip: responses.DayAbsence{
					Requests:  lastBTCompany[cid].Requests,
					TotalDays: lastBTCompany[cid].TotalDays,
				},
			},
			CurrentMonth: responses.AbsenceDetail{
				Absent: responses.AbsentAbsence{
					TotalDays: curAbsentCompany[cid],
				},
				Permit: responses.PermitAbsence{
					Requests:     curPermitCompany[cid].Requests,
					TotalMinutes: curPermitCompany[cid].TotalMinutes,
					TotalDays:    curPermitCompany[cid].TotalDays,
				},
				Leave: responses.DayAbsence{
					Requests:  curLeaveCompany[cid].Requests,
					TotalDays: curLeaveCompany[cid].TotalDays,
				},
				BusinessTrip: responses.DayAbsence{
					Requests:  curBTCompany[cid].Requests,
					TotalDays: curBTCompany[cid].TotalDays,
				},
			},
		}

		offs := officesByCompany[cid]
		cn.Offices = make([]responses.AttendanceOfficeSummary, 0, len(offs))

		for _, oid := range offs {
			on := officeMap[oid]
			if on == nil {
				continue
			}

			officeID := on.Office.ID
			off := responses.AttendanceOfficeSummary{
				Office:         on.Office,
				TotalEmployees: empOffice[officeID],
			}

			lastOPresent := lastPresentOffice[officeID]
			curOPresent := curPresentOffice[officeID]

			off.Attendance = responses.AttendanceCompare{
				LastMonth: responses.MonthAttendance{
					MonthLabel:  lastLabel,
					PresentDays: lastOPresent,
				},
				CurrentMonth: responses.MonthAttendance{
					MonthLabel:  curLabel,
					PresentDays: curOPresent,
				},
				ChangePercent: calcChangePercent(lastOPresent, curOPresent),
			}

			off.Absence = responses.AbsenceCompare{
				LastMonth: responses.AbsenceDetail{
					Absent: responses.AbsentAbsence{
						TotalDays: lastAbsentOffice[officeID],
					},
					Permit: responses.PermitAbsence{
						Requests:     lastPermitOffice[officeID].Requests,
						TotalMinutes: lastPermitOffice[officeID].TotalMinutes,
						TotalDays:    lastPermitOffice[officeID].TotalDays,
					},
					Leave: responses.DayAbsence{
						Requests:  lastLeaveOffice[officeID].Requests,
						TotalDays: lastLeaveOffice[officeID].TotalDays,
					},
					BusinessTrip: responses.DayAbsence{
						Requests:  lastBTOffice[officeID].Requests,
						TotalDays: lastBTOffice[officeID].TotalDays,
					},
				},
				CurrentMonth: responses.AbsenceDetail{
					Absent: responses.AbsentAbsence{
						TotalDays: curAbsentOffice[officeID],
					},
					Permit: responses.PermitAbsence{
						Requests:     curPermitOffice[officeID].Requests,
						TotalMinutes: curPermitOffice[officeID].TotalMinutes,
						TotalDays:    curPermitOffice[officeID].TotalDays,
					},
					Leave: responses.DayAbsence{
						Requests:  curLeaveOffice[officeID].Requests,
						TotalDays: curLeaveOffice[officeID].TotalDays,
					},
					BusinessTrip: responses.DayAbsence{
						Requests:  curBTOffice[officeID].Requests,
						TotalDays: curBTOffice[officeID].TotalDays,
					},
				},
			}

			cn.Offices = append(cn.Offices, off)
		}
	}

	return out, nil
}

// loadCompanyOfficeTree
func (m AttendanceSummaryModel) loadCompanyOfficeTree(ctx context.Context, q responses.AttendanceSummaryQuery) ([]responses.AttendanceCompanySummary, map[uuid.UUID][]uuid.UUID, map[uuid.UUID]*officeNode, error) {
	companyRows, err := db.GetDB().Db.QueryContext(ctx, `
SELECT DISTINCT c.id, c.name
FROM sc_company.companies c
LEFT JOIN sc_company.offices o ON o.company_id = c.id
WHERE ($1::uuid IS NULL OR c.id = $1::uuid)
  AND ($2::uuid IS NULL OR o.id = $2::uuid)
ORDER BY c.name ASC
`, q.CompanyID, q.OfficeID)
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() { _ = companyRows.Close() }()

	companies := []responses.AttendanceCompanySummary{}
	companySet := map[uuid.UUID]struct{}{}

	for companyRows.Next() {
		var cid uuid.UUID
		var name string
		if err := companyRows.Scan(&cid, &name); err != nil {
			return nil, nil, nil, err
		}
		companies = append(companies, responses.AttendanceCompanySummary{
			Company:    responses.CompanyRef{ID: cid, Name: name},
			Offices:    []responses.AttendanceOfficeSummary{},
			Absence:    responses.AbsenceCompare{},
			Attendance: responses.AttendanceCompare{},
		})
		companySet[cid] = struct{}{}
	}
	if err := companyRows.Err(); err != nil {
		return nil, nil, nil, err
	}

	if len(companies) == 0 {
		return companies, map[uuid.UUID][]uuid.UUID{}, map[uuid.UUID]*officeNode{}, nil
	}

	officeRows, err := db.GetDB().Db.QueryContext(ctx, `
SELECT DISTINCT o.id, o.company_id, o.name
FROM sc_company.offices o
JOIN sc_company.companies c ON c.id = o.company_id
WHERE ($1::uuid IS NULL OR c.id = $1::uuid)
  AND ($2::uuid IS NULL OR o.id = $2::uuid)
ORDER BY o.name ASC
`, q.CompanyID, q.OfficeID)
	if err != nil {
		return nil, nil, nil, err
	}
	defer func() { _ = officeRows.Close() }()

	officesByCompany := map[uuid.UUID][]uuid.UUID{}
	officeMap := map[uuid.UUID]*officeNode{}

	for officeRows.Next() {
		var oid, cid uuid.UUID
		var name string
		if err := officeRows.Scan(&oid, &cid, &name); err != nil {
			return nil, nil, nil, err
		}

		if _, ok := companySet[cid]; !ok {
			continue
		}
		if _, exists := officeMap[oid]; exists {
			continue
		}

		officeMap[oid] = &officeNode{
			Office: responses.OfficeRef{ID: oid, CompanyID: cid, Name: name},
		}
		officesByCompany[cid] = append(officesByCompany[cid], oid)
	}
	if err := officeRows.Err(); err != nil {
		return nil, nil, nil, err
	}

	return companies, officesByCompany, officeMap, nil
}

// getEmployeeAgg
func (m AttendanceSummaryModel) getEmployeeAgg(ctx context.Context, q responses.AttendanceSummaryQuery) (map[uuid.UUID]int64, map[uuid.UUID]int64, error) {
	byCompany := map[uuid.UUID]int64{}
	byOffice := map[uuid.UUID]int64{}

	rows, err := db.GetDB().Db.QueryContext(ctx, `
SELECT
  ct.company_id,
  ct.office_id,
  COUNT(DISTINCT ct.user_id) AS total_employees
FROM sc_contract.contracts ct
WHERE ct.start_date <= $2::date
  AND (ct.end_date IS NULL OR ct.end_date >= $1::date)
  AND ($3::uuid IS NULL OR ct.user_id = $3::uuid)
  AND ($4::uuid IS NULL OR ct.company_id = $4::uuid)
  AND ($5::uuid IS NULL OR ct.office_id = $5::uuid)
  AND ($6::uuid IS NULL OR ct.department_id = $6::uuid)
  AND ($7::uuid IS NULL OR ct.position_id = $7::uuid)
  AND LOWER(ct.status::text) = LOWER($8::text)
GROUP BY ct.company_id, ct.office_id
`, q.FromDate, q.ToDate, q.UserID, q.CompanyID, q.OfficeID, q.DepartmentID, q.PositionID, q.ContractStatus)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var cid, oid uuid.UUID
		var cnt int64
		if err := rows.Scan(&cid, &oid, &cnt); err != nil {
			return nil, nil, err
		}
		byCompany[cid] += cnt
		byOffice[oid] += cnt
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return byCompany, byOffice, nil
}

// getPresentAgg
func (m AttendanceSummaryModel) getPresentAgg(ctx context.Context, q responses.AttendanceSummaryQuery, start time.Time, endExclusive time.Time) (map[uuid.UUID]int64, map[uuid.UUID]int64, error) {
	byCompany := map[uuid.UUID]int64{}
	byOffice := map[uuid.UUID]int64{}

	rows, err := db.GetDB().Db.QueryContext(ctx, `
WITH base AS (
  SELECT DISTINCT
    ct.company_id,
    ct.office_id,
    a.user_id,
    a.date
  FROM sc_attendance.attendances a
  JOIN sc_contract.contracts ct
    ON ct.user_id = a.user_id
   AND ct.start_date <= a.date
   AND (ct.end_date IS NULL OR ct.end_date >= a.date)
  WHERE a.date >= $1::date
    AND a.date <  $2::date
    AND a.day_status = 'PRESENT'::sc_attendance.day_tag
    AND ($3::uuid IS NULL OR a.user_id = $3::uuid)
    AND ($4::uuid IS NULL OR ct.company_id = $4::uuid)
    AND ($5::uuid IS NULL OR ct.office_id = $5::uuid)
    AND ($6::uuid IS NULL OR ct.department_id = $6::uuid)
    AND ($7::uuid IS NULL OR ct.position_id = $7::uuid)
    AND LOWER(ct.status::text) = LOWER($8::text)
)
SELECT
  company_id,
  office_id,
  COUNT(1) AS present_days
FROM base
GROUP BY company_id, office_id
`, start, endExclusive, q.UserID, q.CompanyID, q.OfficeID, q.DepartmentID, q.PositionID, q.ContractStatus)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var cid, oid uuid.UUID
		var present int64
		if err := rows.Scan(&cid, &oid, &present); err != nil {
			return nil, nil, err
		}
		byCompany[cid] += present
		byOffice[oid] += present
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return byCompany, byOffice, nil
}

// getAbsentAgg
func (m AttendanceSummaryModel) getAbsentAgg(ctx context.Context, q responses.AttendanceSummaryQuery, start time.Time, endExclusive time.Time) (map[uuid.UUID]int64, map[uuid.UUID]int64, error) {
	byCompany := map[uuid.UUID]int64{}
	byOffice := map[uuid.UUID]int64{}

	rows, err := db.GetDB().Db.QueryContext(ctx, `
WITH days AS (
  SELECT d.date, d.day_of_week
  FROM sc_calendar.days d
  WHERE d.date >= $1::date
    AND d.date <  $2::date
    AND d.is_working_day = true
),
contracts AS (
  SELECT
    ct.user_id,
    ct.company_id,
    ct.office_id,
    ct.department_id,
    ct.position_id,
    ct.attendance_mode,
    ct.work_schedules_id,
    ct.start_date,
    ct.end_date,
    ct.status
  FROM sc_contract.contracts ct
  WHERE ct.start_date <= ($2::date - 1)
    AND (ct.end_date IS NULL OR ct.end_date >= $1::date)
    AND ($3::uuid IS NULL OR ct.user_id = $3::uuid)
    AND ($4::uuid IS NULL OR ct.company_id = $4::uuid)
    AND ($5::uuid IS NULL OR ct.office_id = $5::uuid)
    AND ($6::uuid IS NULL OR ct.department_id = $6::uuid)
    AND ($7::uuid IS NULL OR ct.position_id = $7::uuid)
    AND LOWER(ct.status::text) = LOWER($8::text)
),
expected AS (
  SELECT DISTINCT
    c.company_id,
    c.office_id,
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
      AND r.status = 'APPROVED'::sc_attendance.request_status
      AND (
        (r.kind = 'PERMIT'::sc_attendance.request_type AND r.start_date IS NOT NULL AND r.start_date::date = e.date)
        OR
        (r.kind IN ('LEAVE'::sc_attendance.request_type,'BUSINESS_TRIP'::sc_attendance.request_type)
          AND r.start_date IS NOT NULL AND r.end_date IS NOT NULL
          AND e.date BETWEEN r.start_date::date AND r.end_date::date
        )
      )
    LIMIT 1
  ) req ON TRUE
  WHERE
    (
      a.id IS NOT NULL
      AND a.day_status IS DISTINCT FROM 'ABSENT'::sc_attendance.day_tag
      AND a.penalty_category <> 'ABSENT'::sc_attendance.penalty_category
      AND (a.punch_status IS NULL OR a.punch_status <> 'ABSENT'::sc_attendance.punch_status)
    )
    OR req.ok IS NOT NULL
),
absent AS (
  SELECT
    e.company_id,
    e.office_id,
    COUNT(1) AS absent_days
  FROM expected e
  LEFT JOIN covered c
    ON c.user_id = e.user_id
   AND c.date = e.date
  WHERE c.user_id IS NULL
  GROUP BY e.company_id, e.office_id
)
SELECT company_id, office_id, absent_days
FROM absent
`, start, endExclusive, q.UserID, q.CompanyID, q.OfficeID, q.DepartmentID, q.PositionID, q.ContractStatus)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var cid, oid uuid.UUID
		var days int64
		if err := rows.Scan(&cid, &oid, &days); err != nil {
			return nil, nil, err
		}
		byCompany[cid] += days
		byOffice[oid] += days
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return byCompany, byOffice, nil
}

// getPermitAgg
func (m AttendanceSummaryModel) getPermitAgg(ctx context.Context, q responses.AttendanceSummaryQuery, start time.Time, endExclusive time.Time) (map[uuid.UUID]permitAgg, map[uuid.UUID]permitAgg, error) {
	byCompany := map[uuid.UUID]permitAgg{}
	byOffice := map[uuid.UUID]permitAgg{}

	rows, err := db.GetDB().Db.QueryContext(ctx, `
WITH p AS (
  SELECT $1::date AS d_start, $2::date AS d_end, ($2::date - 1) AS d_end_incl
),
base AS (
  SELECT
    ct.company_id,
    ct.office_id,
    r.id,
    COALESCE(r.minutes, 0) AS minutes,
    r.start_date::date AS req_start,
    COALESCE(r.end_date::date, r.start_date::date) AS req_end
  FROM sc_attendance.requests r
  JOIN p ON TRUE
  JOIN sc_contract.contracts ct
    ON ct.user_id = r.requester_id
   AND ct.start_date <= r.start_date::date
   AND (ct.end_date IS NULL OR ct.end_date >= r.start_date::date)
  WHERE r.kind = 'PERMIT'::sc_attendance.request_type
    AND COALESCE(r.is_canceled,false) = false
    AND r.status NOT IN ('CANCELED'::sc_attendance.request_status, 'REJECTED'::sc_attendance.request_status)
    AND r.start_date IS NOT NULL
    AND r.start_date::date <= p.d_end_incl
    AND COALESCE(r.end_date::date, r.start_date::date) >= p.d_start
    AND ($3::uuid IS NULL OR r.requester_id = $3::uuid)
    AND ($4::uuid IS NULL OR ct.company_id = $4::uuid)
    AND ($5::uuid IS NULL OR ct.office_id = $5::uuid)
    AND ($6::uuid IS NULL OR ct.department_id = $6::uuid)
    AND ($7::uuid IS NULL OR ct.position_id = $7::uuid)
    AND LOWER(ct.status::text) = LOWER($8::text)
),
calc AS (
  SELECT
    company_id,
    office_id,
    id,
    minutes,
    CASE
      WHEN LEAST(req_end, (SELECT d_end_incl FROM p)) >= GREATEST(req_start, (SELECT d_start FROM p))
      THEN (LEAST(req_end, (SELECT d_end_incl FROM p)) - GREATEST(req_start, (SELECT d_start FROM p)) + 1)
      ELSE 0
    END AS days
  FROM base
)
SELECT
  company_id,
  office_id,
  COUNT(1) AS req,
  COALESCE(SUM(minutes), 0) AS total_minutes,
  COALESCE(SUM(days), 0) AS total_days
FROM calc
GROUP BY company_id, office_id
`, start, endExclusive, q.UserID, q.CompanyID, q.OfficeID, q.DepartmentID, q.PositionID, q.ContractStatus)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var cid, oid uuid.UUID
		var req, minutes, days int64
		if err := rows.Scan(&cid, &oid, &req, &minutes, &days); err != nil {
			return nil, nil, err
		}

		c := byCompany[cid]
		c.Requests += req
		c.TotalMinutes += minutes
		c.TotalDays += days
		byCompany[cid] = c

		o := byOffice[oid]
		o.Requests += req
		o.TotalMinutes += minutes
		o.TotalDays += days
		byOffice[oid] = o
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return byCompany, byOffice, nil
}

// getLeaveAgg
func (m AttendanceSummaryModel) getLeaveAgg(ctx context.Context, q responses.AttendanceSummaryQuery, start time.Time, endExclusive time.Time) (map[uuid.UUID]dayAgg, map[uuid.UUID]dayAgg, error) {
	byCompany := map[uuid.UUID]dayAgg{}
	byOffice := map[uuid.UUID]dayAgg{}

	rows, err := db.GetDB().Db.QueryContext(ctx, `
WITH p AS (
  SELECT $1::date AS d_start, $2::date AS d_end, ($2::date - 1) AS d_end_incl
),
base AS (
  SELECT
    ct.company_id,
    ct.office_id,
    r.id,
    r.start_date::date AS req_start,
    r.end_date::date AS req_end
  FROM sc_attendance.requests r
  JOIN p ON TRUE
  JOIN sc_contract.contracts ct
    ON ct.user_id = r.requester_id
   AND ct.start_date <= r.start_date::date
   AND (ct.end_date IS NULL OR ct.end_date >= r.start_date::date)
  WHERE r.kind = 'LEAVE'::sc_attendance.request_type
    AND COALESCE(r.is_canceled,false) = false
    AND r.status NOT IN ('CANCELED'::sc_attendance.request_status, 'REJECTED'::sc_attendance.request_status)
    AND r.start_date IS NOT NULL
    AND r.end_date IS NOT NULL
    AND r.start_date::date <= p.d_end_incl
    AND r.end_date::date >= p.d_start
    AND ($3::uuid IS NULL OR r.requester_id = $3::uuid)
    AND ($4::uuid IS NULL OR ct.company_id = $4::uuid)
    AND ($5::uuid IS NULL OR ct.office_id = $5::uuid)
    AND ($6::uuid IS NULL OR ct.department_id = $6::uuid)
    AND ($7::uuid IS NULL OR ct.position_id = $7::uuid)
    AND LOWER(ct.status::text) = LOWER($8::text)
),
calc AS (
  SELECT
    company_id,
    office_id,
    id,
    CASE
      WHEN LEAST(req_end, (SELECT d_end_incl FROM p)) >= GREATEST(req_start, (SELECT d_start FROM p))
      THEN (LEAST(req_end, (SELECT d_end_incl FROM p)) - GREATEST(req_start, (SELECT d_start FROM p)) + 1)
      ELSE 0
    END AS days
  FROM base
)
SELECT
  company_id,
  office_id,
  COUNT(1) FILTER (WHERE days > 0) AS req,
  COALESCE(SUM(days), 0) AS total_days
FROM calc
GROUP BY company_id, office_id
`, start, endExclusive, q.UserID, q.CompanyID, q.OfficeID, q.DepartmentID, q.PositionID, q.ContractStatus)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var cid, oid uuid.UUID
		var req, days int64
		if err := rows.Scan(&cid, &oid, &req, &days); err != nil {
			return nil, nil, err
		}

		c := byCompany[cid]
		c.Requests += req
		c.TotalDays += days
		byCompany[cid] = c

		o := byOffice[oid]
		o.Requests += req
		o.TotalDays += days
		byOffice[oid] = o
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return byCompany, byOffice, nil
}

// getBusinessTripAgg
func (m AttendanceSummaryModel) getBusinessTripAgg(ctx context.Context, q responses.AttendanceSummaryQuery, start time.Time, endExclusive time.Time) (map[uuid.UUID]dayAgg, map[uuid.UUID]dayAgg, error) {
	byCompany := map[uuid.UUID]dayAgg{}
	byOffice := map[uuid.UUID]dayAgg{}

	rows, err := db.GetDB().Db.QueryContext(ctx, `
WITH p AS (
  SELECT $1::date AS d_start, $2::date AS d_end, ($2::date - 1) AS d_end_incl
),
base AS (
  SELECT
    ct.company_id,
    ct.office_id,
    r.id,
    r.start_date::date AS req_start,
    r.end_date::date AS req_end
  FROM sc_attendance.requests r
  JOIN p ON TRUE
  JOIN sc_contract.contracts ct
    ON ct.user_id = r.requester_id
   AND ct.start_date <= r.start_date::date
   AND (ct.end_date IS NULL OR ct.end_date >= r.start_date::date)
  WHERE r.kind = 'BUSINESS_TRIP'::sc_attendance.request_type
    AND COALESCE(r.is_canceled,false) = false
    AND r.status NOT IN ('CANCELED'::sc_attendance.request_status, 'REJECTED'::sc_attendance.request_status)
    AND r.start_date IS NOT NULL
    AND r.end_date IS NOT NULL
    AND r.start_date::date <= p.d_end_incl
    AND r.end_date::date >= p.d_start
    AND ($3::uuid IS NULL OR r.requester_id = $3::uuid)
    AND ($4::uuid IS NULL OR ct.company_id = $4::uuid)
    AND ($5::uuid IS NULL OR ct.office_id = $5::uuid)
    AND ($6::uuid IS NULL OR ct.department_id = $6::uuid)
    AND ($7::uuid IS NULL OR ct.position_id = $7::uuid)
    AND LOWER(ct.status::text) = LOWER($8::text)
),
calc AS (
  SELECT
    company_id,
    office_id,
    id,
    CASE
      WHEN LEAST(req_end, (SELECT d_end_incl FROM p)) >= GREATEST(req_start, (SELECT d_start FROM p))
      THEN (LEAST(req_end, (SELECT d_end_incl FROM p)) - GREATEST(req_start, (SELECT d_start FROM p)) + 1)
      ELSE 0
    END AS days
  FROM base
)
SELECT
  company_id,
  office_id,
  COUNT(1) FILTER (WHERE days > 0) AS req,
  COALESCE(SUM(days), 0) AS total_days
FROM calc
GROUP BY company_id, office_id
`, start, endExclusive, q.UserID, q.CompanyID, q.OfficeID, q.DepartmentID, q.PositionID, q.ContractStatus)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var cid, oid uuid.UUID
		var req, days int64
		if err := rows.Scan(&cid, &oid, &req, &days); err != nil {
			return nil, nil, err
		}

		c := byCompany[cid]
		c.Requests += req
		c.TotalDays += days
		byCompany[cid] = c

		o := byOffice[oid]
		o.Requests += req
		o.TotalDays += days
		byOffice[oid] = o
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return byCompany, byOffice, nil
}

// monthBounds
func monthBounds(ref time.Time) (time.Time, time.Time, time.Time) {
	curStart := monthStart(ref)
	nextStart := monthStart(ref.AddDate(0, 1, 0))
	lastStart := monthStart(ref.AddDate(0, -1, 0))
	return lastStart, curStart, nextStart
}

// monthStart
func monthStart(t time.Time) time.Time {
	tt := t.In(wibLoc)
	y, m, _ := tt.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, wibLoc)
}

// calcChangePercent
func calcChangePercent(last, current int64) float64 {
	if last == 0 {
		if current == 0 {
			return 0
		}
		return 100
	}
	return (float64(current-last) / float64(last)) * 100
}

// monthLabelID
func monthLabelID(t time.Time) string {
	months := map[time.Month]string{
		time.January:   "Januari",
		time.February:  "Februari",
		time.March:     "Maret",
		time.April:     "April",
		time.May:       "Mei",
		time.June:      "Juni",
		time.July:      "Juli",
		time.August:    "Agustus",
		time.September: "September",
		time.October:   "Oktober",
		time.November:  "November",
		time.December:  "Desember",
	}
	tt := t.In(wibLoc)
	return months[tt.Month()] + " " + tt.Format("2006")
}
