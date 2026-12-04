package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-gorp/gorp"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

// LeaveModel ...
type LeaveModel struct {
	Cache    utils.Cache
	detailDB *gorp.DbMap
}

// NewLeaveModel ...
func NewLeaveModel(cache utils.Cache) *LeaveModel { return &LeaveModel{Cache: cache} }

const (
	LeaveCachePrefixDetail = "leave"
	LeaveCachePrefixList   = "leaves"
)

const consumeQuotaOnJointLeave = true

// contractSnapshot ...
type contractSnapshot struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	CompanyID      uuid.UUID
	OfficeID       uuid.UUID
	DepartmentID   uuid.UUID
	HasAnnualLeave bool
}

// leaveEntitlement ...
type leaveEntitlement struct {
	ID         uuid.UUID
	Year       int
	QuotaDays  int
	Remaining  int
	ValidFrom  *time.Time
	ValidUntil *time.Time
}

// jakartaLoc ...
func jakartaLoc() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

// dateOnlyJakarta ...
func dateOnlyJakarta(t time.Time) time.Time {
	loc := jakartaLoc()
	tt := t.In(loc)
	y, m, d := tt.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// dateStrJakarta ...
func dateStrJakarta(t time.Time) string {
	return dateOnlyJakarta(t).Format("2006-01-02")
}

// todayJakarta ...
func todayJakarta() time.Time {
	return dateOnlyJakarta(time.Now())
}

// isDateWithinJakarta ...
func isDateWithinJakarta(d time.Time, from, until *time.Time) bool {
	if from == nil || until == nil {
		return false
	}
	dd := dateOnlyJakarta(d)
	ff := dateOnlyJakarta(*from)
	uu := dateOnlyJakarta(*until)
	return (dd.Equal(ff) || dd.After(ff)) && (dd.Equal(uu) || dd.Before(uu))
}

// minMaxDates ...
func minMaxDates(dates []time.Time) (time.Time, time.Time) {
	if len(dates) == 0 {
		return time.Time{}, time.Time{}
	}
	min := dates[0]
	max := dates[0]
	for i := 1; i < len(dates); i++ {
		if dates[i].Before(min) {
			min = dates[i]
		}
		if dates[i].After(max) {
			max = dates[i]
		}
	}
	return min, max
}

// buildDateInClause ...
func buildDateInClause(startIdx int, dates []time.Time) (string, []interface{}) {
	vals := make([]string, 0, len(dates))
	args := make([]interface{}, 0, len(dates))
	for i, d := range dates {
		vals = append(vals, fmt.Sprintf("$%d::date", startIdx+i))
		args = append(args, dateStrJakarta(d))
	}
	return strings.Join(vals, ","), args
}

// getActiveContractForUser ...
func (m LeaveModel) getActiveContractForUser(ctx context.Context, tx *sql.Tx, userID uuid.UUID, start, end time.Time) (contractSnapshot, error) {
	var cs contractSnapshot
	s := dateStrJakarta(start)
	e := dateStrJakarta(end)

	q := `
SELECT
  c.id,
  c.user_id,
  c.company_id,
  c.office_id,
  c.department_id,
  COALESCE(c.has_annual_leave, FALSE) AS has_annual_leave
FROM sc_contract.contracts c
WHERE c.user_id = $1
  AND c.status = 'ACTIVE'
  AND (c.start_date IS NULL OR c.start_date <= $2::date)
  AND (c.end_date   IS NULL OR c.end_date   >= $3::date)
ORDER BY c.start_date DESC NULLS LAST, c.created_at DESC
LIMIT 1`

	var row *sql.Row
	if tx != nil {
		row = tx.QueryRowContext(ctx, q, userID, s, e)
	} else {
		row = db.GetDB().Db.QueryRowContext(ctx, q, userID, s, e)
	}

	if err := row.Scan(&cs.ID, &cs.UserID, &cs.CompanyID, &cs.OfficeID, &cs.DepartmentID, &cs.HasAnnualLeave); err != nil {
		return cs, err
	}
	return cs, nil
}

// getLeaveEntitlementsInRange ...
func (m LeaveModel) getLeaveEntitlementsInRange(ctx context.Context, tx *sql.Tx, userID uuid.UUID, start, end time.Time) ([]leaveEntitlement, error) {
	s := dateStrJakarta(start)
	e := dateStrJakarta(end)

	q := `
SELECT
  id,
  year,
  quota_days,
  remaining_days,
  valid_from,
  valid_until
FROM sc_attendance.annual_leave_balances
WHERE user_id = $1
  AND valid_from <= $2::date
  AND valid_until >= $3::date
ORDER BY valid_from ASC, year ASC, created_at ASC
`
	var rows *sql.Rows
	var err error
	if tx != nil {
		rows, err = tx.QueryContext(ctx, q, userID, e, s)
	} else {
		rows, err = db.GetDB().Db.QueryContext(ctx, q, userID, e, s)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var list []leaveEntitlement
	for rows.Next() {
		var e2 leaveEntitlement
		var vf, vu sql.NullTime
		if err := rows.Scan(&e2.ID, &e2.Year, &e2.QuotaDays, &e2.Remaining, &vf, &vu); err != nil {
			return nil, err
		}
		if vf.Valid {
			t := vf.Time
			e2.ValidFrom = &t
		}
		if vu.Valid {
			t := vu.Time
			e2.ValidUntil = &t
		}
		list = append(list, e2)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

// collectLeaveDatesBySelected ...
func (m LeaveModel) collectLeaveDatesBySelected(ctx context.Context, tx *sql.Tx, selected []time.Time) ([]time.Time, error) {
	selected = normalizeDates(selected)
	if len(selected) == 0 {
		return []time.Time{}, nil
	}

	in, args := buildDateInClause(1, selected)

	q := `
SELECT date
FROM sc_calendar.days
WHERE date IN (` + in + `)
  AND (is_working_day = TRUE OR (is_joint_leave = TRUE AND $` + fmt.Sprint(len(args)+1) + ` = TRUE))
ORDER BY date
`
	args = append(args, consumeQuotaOnJointLeave)

	var rows *sql.Rows
	var err error
	if tx != nil {
		rows, err = tx.QueryContext(ctx, q, args...)
	} else {
		rows, err = db.GetDB().Db.QueryContext(ctx, q, args...)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var dates []time.Time
	for rows.Next() {
		var d time.Time
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		dates = append(dates, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return dates, nil
}

// applyLeaveQuotaSelected ...
func (m LeaveModel) applyLeaveQuotaSelected(ctx context.Context, tx *sql.Tx, userID uuid.UUID, selected []time.Time, commit bool) error {
	selected = normalizeDates(selected)
	if len(selected) == 0 {
		return errors.New("invalid_date")
	}

	minD, maxD := minMaxDates(selected)

	dates, err := m.collectLeaveDatesBySelected(ctx, tx, selected)
	if err != nil {
		return err
	}
	if len(dates) == 0 {
		return errors.New("invalid_date")
	}

	ents, err := m.getLeaveEntitlementsInRange(ctx, tx, userID, minD, maxD)
	if err != nil {
		return err
	}
	if len(ents) == 0 {
		return errors.New("no_quota")
	}

	consumeByID := map[uuid.UUID]int{}

	for _, d := range dates {
		allocated := false
		for i := range ents {
			if ents[i].Remaining <= 0 {
				continue
			}
			if !isDateWithinJakarta(d, ents[i].ValidFrom, ents[i].ValidUntil) {
				continue
			}
			ents[i].Remaining--
			consumeByID[ents[i].ID]++
			allocated = true
			break
		}
		if !allocated {
			return errors.New("no_quota")
		}
	}

	if !commit {
		return nil
	}

	for id, use := range consumeByID {
		if use <= 0 {
			continue
		}
		res, err := tx.ExecContext(ctx, `
UPDATE sc_attendance.annual_leave_balances
SET remaining_days = remaining_days - $2,
    updated_at = NOW()
WHERE id = $1
  AND remaining_days >= $2
`, id, use)
		if err != nil {
			return err
		}
		aff, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if aff == 0 {
			return errors.New("no_quota")
		}
	}

	return nil
}

// validateLeaveType ...
func (m LeaveModel) validateLeaveType(ctx context.Context, tx *sql.Tx, typeID uuid.UUID) error {
	if typeID == uuid.Nil {
		return errors.New("invalid_leave_type")
	}

	q := `
SELECT kind
FROM sc_attendance.request_types
WHERE id = $1
LIMIT 1
`
	var row *sql.Row
	if tx != nil {
		row = tx.QueryRowContext(ctx, q, typeID)
	} else {
		row = db.GetDB().Db.QueryRowContext(ctx, q, typeID)
	}

	var kind string
	if err := row.Scan(&kind); err != nil {
		if err == sql.ErrNoRows {
			return errors.New("invalid_leave_type")
		}
		return err
	}
	if kind != "LEAVE" {
		return errors.New("invalid_leave_type")
	}
	return nil
}

// hasRequestOverlapSelected ...
func (m LeaveModel) hasRequestOverlapSelected(ctx context.Context, tx *sql.Tx, userID uuid.UUID, selected []time.Time, excludeID uuid.UUID) (bool, error) {
	selected = normalizeDates(selected)
	if len(selected) == 0 {
		return false, nil
	}

	in, dateArgs := buildDateInClause(2, selected)
	args := []interface{}{userID}
	args = append(args, dateArgs...)

	q := `
WITH d AS (
  SELECT dd::date AS date
  FROM (VALUES (` + in + `)) x(dd)
),
r AS (
  SELECT id, requester_id
  FROM sc_attendance.requests
  WHERE requester_id = $1
    AND status NOT IN ('REJECTED','CANCELED')
    AND kind IN ('LEAVE','PERMIT','BUSINESS_TRIP')
)
SELECT 1
FROM r
WHERE EXISTS (
  SELECT 1
  FROM d
  WHERE (
    EXISTS (
      SELECT 1
      FROM sc_attendance.request_dates rd
      WHERE rd.request_id = r.id
        AND rd.date = d.date
    )
    OR (
      NOT EXISTS (SELECT 1 FROM sc_attendance.request_dates rd2 WHERE rd2.request_id = r.id)
      AND d.date BETWEEN
        COALESCE((SELECT start_date FROM sc_attendance.requests rr WHERE rr.id = r.id), (SELECT created_at::date FROM sc_attendance.requests rr WHERE rr.id = r.id))
        AND COALESCE((SELECT end_date FROM sc_attendance.requests rr WHERE rr.id = r.id), (SELECT start_date FROM sc_attendance.requests rr WHERE rr.id = r.id), (SELECT created_at::date FROM sc_attendance.requests rr WHERE rr.id = r.id))
    )
  )
)
`
	if excludeID != uuid.Nil {
		q += fmt.Sprintf(" AND r.id <> $%d", len(args)+1)
		args = append(args, excludeID)
	}
	q += " LIMIT 1"

	var v int
	var err error
	if tx != nil {
		err = tx.QueryRowContext(ctx, q, args...).Scan(&v)
	} else {
		err = db.GetDB().Db.QueryRowContext(ctx, q, args...).Scan(&v)
	}
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// hasAttendanceActivityOnDates ...
func (m LeaveModel) hasAttendanceActivityOnDates(ctx context.Context, tx *sql.Tx, userID uuid.UUID, dates []time.Time) (bool, error) {
	dates = normalizeDates(dates)
	if len(dates) == 0 {
		return false, nil
	}

	in, dateArgs := buildDateInClause(2, dates)
	args := []interface{}{userID}
	args = append(args, dateArgs...)

	q := `
SELECT 1
FROM sc_attendance.attendances a
LEFT JOIN sc_attendance.attendance_checkins  ci ON ci.attendance_id = a.id
LEFT JOIN sc_attendance.attendance_checkouts co ON co.attendance_id = a.id
WHERE a.user_id = $1
  AND a.date IN (` + in + `)
  AND (ci.id IS NOT NULL OR co.id IS NOT NULL)
LIMIT 1
`
	var v int
	var err error
	if tx != nil {
		err = tx.QueryRowContext(ctx, q, args...).Scan(&v)
	} else {
		err = db.GetDB().Db.QueryRowContext(ctx, q, args...).Scan(&v)
	}
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// findApproverChain ...
func (m LeaveModel) findApproverChain(ctx context.Context, tx *sql.Tx, deptID, officeID, requester uuid.UUID) ([]attpayload.LeaveApproverInfo, error) {
	var supID, mgrID, dirID, hrID, ownerID sql.NullString

	if deptID != uuid.Nil {
		if err := tx.QueryRowContext(ctx, `
			SELECT supervisor_id, manager_id, director_id
			FROM sc_company.departments
			WHERE id = $1
			LIMIT 1
		`, deptID).Scan(&supID, &mgrID, &dirID); err != nil && err != sql.ErrNoRows {
			return nil, err
		}
	}

	if officeID != uuid.Nil && !supID.Valid && !mgrID.Valid && !dirID.Valid {
		if err := tx.QueryRowContext(ctx, `
			SELECT supervisor_id, manager_id, director_id
			FROM sc_company.departments
			WHERE office_id = $1
			  AND (supervisor_id = $2 OR manager_id = $2 OR director_id = $2)
			ORDER BY created_at ASC
			LIMIT 1
		`, officeID, requester).Scan(&supID, &mgrID, &dirID); err != nil && err != sql.ErrNoRows {
			return nil, err
		}
	}

	if officeID != uuid.Nil {
		if err := tx.QueryRowContext(ctx, `
			SELECT o.hr_id, c.owner_id
			FROM sc_company.offices o
			LEFT JOIN sc_company.companies c ON c.id = o.company_id
			WHERE o.id = $1
			LIMIT 1
		`, officeID).Scan(&hrID, &ownerID); err != nil && err != sql.ErrNoRows {
			return nil, err
		}
	}

	var sup, mgr, dir, hr, owner *uuid.UUID

	if supID.Valid {
		if v, e := uuid.Parse(supID.String); e == nil {
			sup = &v
		}
	}
	if mgrID.Valid {
		if v, e := uuid.Parse(mgrID.String); e == nil {
			mgr = &v
		}
	}
	if dirID.Valid {
		if v, e := uuid.Parse(dirID.String); e == nil {
			dir = &v
		}
	}
	if hrID.Valid {
		if v, e := uuid.Parse(hrID.String); e == nil {
			hr = &v
		}
	}
	if ownerID.Valid {
		if v, e := uuid.Parse(ownerID.String); e == nil {
			owner = &v
		}
	}

	hasSup := sup != nil && *sup != uuid.Nil
	hasMgr := mgr != nil && *mgr != uuid.Nil
	hasDir := dir != nil && *dir != uuid.Nil

	isSupervisor := hasSup && *sup == requester
	isManager := hasMgr && *mgr == requester
	isDirector := hasDir && *dir == requester

	var chain []attpayload.LeaveApproverInfo
	add := func(id *uuid.UUID, level string) {
		if id == nil || *id == uuid.Nil || *id == requester {
			return
		}
		if len(chain) > 0 && chain[len(chain)-1].ApproverID == *id {
			return
		}
		chain = append(chain, attpayload.LeaveApproverInfo{ApproverID: *id, Level: level})
	}

	switch {
	case isDirector:
		add(owner, "OWNER")
		add(hr, "HR")
	case isManager:
		if hasDir && !isDirector {
			add(dir, "DIRECTOR")
		}
		add(hr, "HR")
	default:
		if hasMgr && !isManager {
			add(mgr, "MANAGER")
			add(hr, "HR")
		} else if hasDir && !isDirector {
			add(dir, "DIRECTOR")
			add(hr, "HR")
		} else if hasSup && !isSupervisor {
			add(sup, "SUPERVISOR")
			add(hr, "HR")
		} else {
			add(hr, "HR")
		}
	}

	return chain, nil
}

// addStatusHistory ...
func (m LeaveModel) addStatusHistory(ctx context.Context, tx *sql.Tx, reqID uuid.UUID, actorID *uuid.UUID, oldStatus, newStatus, note string) error {
	var actorStr string
	if actorID != nil && *actorID != uuid.Nil {
		actorStr = actorID.String()
	}

	_, err := tx.ExecContext(ctx, `
INSERT INTO sc_attendance.request_status_history
  (id, request_id, old_status, new_status, actor_id, note, created_at)
VALUES (
  gen_random_uuid(),
  $1,
  NULLIF($2,'')::sc_attendance.request_status,
  $3::sc_attendance.request_status,
  NULLIF($4,'')::uuid,
  NULLIF($5,''),
  NOW()
)
`,
		reqID,
		strings.TrimSpace(oldStatus),
		strings.TrimSpace(newStatus),
		actorStr,
		strings.TrimSpace(note),
	)
	return err
}

// leaveUserProfileSelect ...
func leaveUserProfileSelect(userExpr string) string {
	return fmt.Sprintf(`
SELECT row_to_json(x.*)
FROM (
	SELECT
		u.id,
		u.auth_id,
		u.nip,
		u.first_name,
		u.last_name,
		CASE
			WHEN p.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', p.id,
				'name', p.name
			)
		END AS position,
		CASE
			WHEN d.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', d.id,
				'name', d.name
			)
		END AS department,
		CASE
			WHEN c.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', c.id,
				'name', c.name
			)
		END AS company
	FROM sc_user.users u
	LEFT JOIN LATERAL (
		SELECT
			ct.company_id,
			ct.department_id,
			ct.position_id
		FROM sc_contract.contracts ct
		WHERE ct.user_id = u.id
		  AND ct.status = 'ACTIVE'
		  AND ct.start_date <= CURRENT_DATE
		  AND (ct.end_date IS NULL OR ct.end_date >= CURRENT_DATE)
		ORDER BY ct.start_date DESC NULLS LAST, ct.created_at DESC
		LIMIT 1
	) act ON TRUE
	LEFT JOIN sc_company.companies c ON c.id = act.company_id
	LEFT JOIN sc_company.departments d ON d.id = act.department_id
	LEFT JOIN sc_company.positions p ON p.id = act.position_id
	WHERE u.id = %s
	LIMIT 1
) x
`, userExpr)
}

// GetOne ...
func (m LeaveModel) GetOne(ctx context.Context, id uuid.UUID) (attresp.Leave, error) {
	key := utils.DetailKey(LeaveCachePrefixDetail, id)
	var one attresp.Leave
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
SELECT
  r.id,
  r.kind,
  r.type_id,
  r.requester_id,
  r.minutes,
  r.note,
  r.status,
  r.created_at,
  r.updated_at,
  (
    SELECT COALESCE(json_agg(rd.date ORDER BY rd.date), '[]'::json)
    FROM sc_attendance.request_dates rd
    WHERE rd.request_id = r.id
  ) AS dates,
  (` + leaveUserProfileSelect("r.requester_id") + `) AS requester,
  (
    SELECT row_to_json(rt.*) FROM (
      SELECT
        id,
        kind,
        code,
        name,
        max_days,
        max_minutes,
        default_day_tag,
        default_penalty_category,
        default_penalty_percent,
        affects_payroll
      FROM sc_attendance.request_types
      WHERE id = r.type_id
      LIMIT 1
    ) rt
  ) AS type,
  (
    SELECT COALESCE(json_agg(ra.* ORDER BY ra.step_order), '[]'::json) FROM (
      SELECT
        ra.id,
        ra.approver_id,
        ra.approver_level,
        ra.status,
        ra.note,
        ra.step_order,
        ra.decided_at,
        (` + leaveUserProfileSelect("ra.approver_id") + `) AS approver
      FROM sc_attendance.request_approvals ra
      WHERE ra.request_id = r.id
      ORDER BY ra.step_order
    ) ra
  ) AS approvals,
  (
    SELECT COALESCE(json_agg(att.*), '[]'::json) FROM (
      SELECT id, url, filename, created_at
      FROM sc_attendance.request_attachments
      WHERE request_id = r.id
    ) att
  ) AS attachments
FROM sc_attendance.requests r
WHERE r.id = $1 AND r.kind = 'LEAVE'
LIMIT 1
`
	var list []attresp.Leave
	if _, err := requestDetailDB(m.detailDB).Select(&list, q, id); err != nil {
		return attresp.Leave{}, err
	}
	if len(list) == 0 {
		return attresp.Leave{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m LeaveModel) GetAll(ctx context.Context, qy attresp.LeaveQuery) (items []attresp.Leave, meta utils.PageMeta, err error) {
	wheres := []string{"r.kind='LEAVE'"}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(fmt.Sprintf("(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d)", len(args)+1, len(args)+2, len(args)+3),
			"%"+s+"%", "%"+s+"%", "%"+s+"%")
	}
	if qy.UserID != nil {
		add(fmt.Sprintf("r.requester_id = $%d", len(args)+1), *qy.UserID)
	}
	if qy.TypeID != nil {
		add(fmt.Sprintf("r.type_id = $%d", len(args)+1), *qy.TypeID)
	}
	if s := strings.TrimSpace(qy.Status); s != "" {
		add(fmt.Sprintf("r.status = $%d", len(args)+1), strings.ToUpper(s))
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	listKeyParts := []string{
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.UserID),
		utils.UUIDOrNil(qy.TypeID),
		strings.ToUpper(strings.TrimSpace(qy.Status)),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		fmt.Sprint(qy.Page),
		fmt.Sprint(qy.PerPage),
	}
	kList := utils.ListKey(LeaveCachePrefixList, listKeyParts...)
	kCount := utils.CountListKey(LeaveCachePrefixList, listKeyParts...)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
SELECT COUNT(1)
FROM sc_attendance.requests r
JOIN sc_user.users u ON u.id = r.requester_id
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

	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, map[string]string{
		"status":     "r.status",
		"created_at": "r.created_at",
		"updated_at": "r.updated_at",
	}, "r.created_at")

	var cached struct {
		Items []attresp.Leave
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
  r.id,
  r.kind,
  r.type_id,
  r.requester_id,
  r.minutes,
  r.note,
  r.status,
  r.created_at,
  r.updated_at,
  (
    SELECT COALESCE(json_agg(rd.date ORDER BY rd.date), '[]'::json)
    FROM sc_attendance.request_dates rd
    WHERE rd.request_id = r.id
  ) AS dates,
  (` + leaveUserProfileSelect("r.requester_id") + `) AS requester,
  (
    SELECT row_to_json(rt.*) FROM (
      SELECT
        id,
        kind,
        code,
        name,
        max_days,
        max_minutes,
        default_day_tag,
        default_penalty_category,
        default_penalty_percent,
        affects_payroll
      FROM sc_attendance.request_types
      WHERE id = r.type_id
      LIMIT 1
    ) rt
  ) AS type,
  (
    SELECT COALESCE(json_agg(ra.* ORDER BY ra.step_order), '[]'::json) FROM (
      SELECT
        ra.id,
        ra.approver_id,
        ra.approver_level,
        ra.status,
        ra.note,
        ra.step_order,
        ra.decided_at,
        (` + leaveUserProfileSelect("ra.approver_id") + `) AS approver
      FROM sc_attendance.request_approvals ra
      WHERE ra.request_id = r.id
      ORDER BY ra.step_order
    ) ra
  ) AS approvals,
  (
    SELECT COALESCE(json_agg(att.*), '[]'::json) FROM (
      SELECT id, url, filename, created_at
      FROM sc_attendance.request_attachments
      WHERE request_id = r.id
    ) att
  ) AS attachments
FROM sc_attendance.requests r
JOIN sc_user.users u ON u.id = r.requester_id
` + ws + `
ORDER BY ` + col + ` ` + dir + `
LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []attresp.Leave
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}

// GetAllAdmin ...
func (m LeaveModel) GetAllAdmin(ctx context.Context, qy attresp.LeaveQuery) (items []attresp.Leave, meta utils.PageMeta, err error) {
	wheres := []string{"r.kind='LEAVE'"}
	args := []interface{}{}

	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(fmt.Sprintf("(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR r.note ILIKE $%d)",
			len(args)+1, len(args)+2, len(args)+3, len(args)+4),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if qy.UserID != nil {
		add(fmt.Sprintf("r.requester_id = $%d", len(args)+1), *qy.UserID)
	}
	if qy.TypeID != nil {
		add(fmt.Sprintf("r.type_id = $%d", len(args)+1), *qy.TypeID)
	}
	if s := strings.TrimSpace(qy.Status); s != "" {
		add(fmt.Sprintf("r.status = $%d", len(args)+1), strings.ToUpper(s))
	}
	if qy.ApproverID != nil {
		if qy.OnlyPending {
			add(fmt.Sprintf(`
EXISTS (
  SELECT 1
  FROM sc_attendance.request_approvals ra
  WHERE ra.request_id = r.id
    AND ra.approver_id = $%d
    AND ra.status = 'PENDING'
    AND NOT EXISTS (
      SELECT 1
      FROM sc_attendance.request_approvals ra_prev
      WHERE ra_prev.request_id = ra.request_id
        AND ra_prev.step_order < ra.step_order
        AND ra_prev.status = 'PENDING'
    )
)
`, len(args)+1), *qy.ApproverID)
		} else {
			add(fmt.Sprintf(`
EXISTS (
  SELECT 1
  FROM sc_attendance.request_approvals ra
  WHERE ra.request_id = r.id
    AND ra.approver_id = $%d
)
`, len(args)+1), *qy.ApproverID)
		}
	} else if qy.OnlyPending {
		add("r.status = 'SUBMITTED'")
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	var total int64
	sqlCount := `
SELECT COUNT(1)
FROM sc_attendance.requests r
JOIN sc_user.users u ON u.id = r.requester_id
` + ws

	if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
		return nil, meta, err
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page:    qy.Page,
		PerPage: qy.PerPage,
		Sort:    qy.Sort,
		Order:   qy.Order,
	})

	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, map[string]string{
		"status":     "r.status",
		"created_at": "r.created_at",
		"updated_at": "r.updated_at",
		"start_date": "(SELECT MIN(rd.date) FROM sc_attendance.request_dates rd WHERE rd.request_id = r.id)",
		"end_date":   "(SELECT MAX(rd.date) FROM sc_attendance.request_dates rd WHERE rd.request_id = r.id)",
	}, "r.created_at")

	sqlList := `
SELECT
  r.id,
  r.kind,
  r.type_id,
  r.requester_id,
  r.minutes,
  r.note,
  r.status,
  r.created_at,
  r.updated_at,
  (
    SELECT COALESCE(json_agg(rd.date ORDER BY rd.date), '[]'::json)
    FROM sc_attendance.request_dates rd
    WHERE rd.request_id = r.id
  ) AS dates,
  (` + leaveUserProfileSelect("r.requester_id") + `) AS requester,
  (
    SELECT row_to_json(rt.*) FROM (
      SELECT
        id,
        kind,
        code,
        name,
        max_days,
        max_minutes,
        default_day_tag,
        default_penalty_category,
        default_penalty_percent,
        affects_payroll
      FROM sc_attendance.request_types
      WHERE id = r.type_id
      LIMIT 1
    ) rt
  ) AS type,
  (
    SELECT COALESCE(json_agg(ra.* ORDER BY ra.step_order), '[]'::json) FROM (
      SELECT
        ra.id,
        ra.approver_id,
        ra.approver_level,
        ra.status,
        ra.note,
        ra.step_order,
        ra.decided_at,
        (` + leaveUserProfileSelect("ra.approver_id") + `) AS approver
      FROM sc_attendance.request_approvals ra
      WHERE ra.request_id = r.id
      ORDER BY ra.step_order
    ) ra
  ) AS approvals,
  (
    SELECT COALESCE(json_agg(att.*), '[]'::json) FROM (
      SELECT id, url, filename, created_at
      FROM sc_attendance.request_attachments
      WHERE request_id = r.id
    ) att
  ) AS attachments
FROM sc_attendance.requests r
JOIN sc_user.users u ON u.id = r.requester_id
` + ws + `
ORDER BY ` + col + ` ` + dir + `
LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	return items, meta, nil
}

// Create ...
func (m LeaveModel) Create(ctx context.Context, p attpayload.LeaveCreateParams) (attresp.Leave, error) {
	dates := normalizeDates(p.Dates)
	if len(dates) == 0 {
		return attresp.Leave{}, errors.New("invalid_date")
	}

	start, end := minMaxDates(dates)

	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.Leave{}, err
	}
	defer func() { _ = tx.Rollback() }()

	today := todayJakarta()
	if start.Equal(today) {
		hasAttToday, err := m.hasAttendanceActivityOnDates(ctx, tx, p.RequesterID, []time.Time{today})
		if err != nil {
			return attresp.Leave{}, err
		}
		if hasAttToday {
			return attresp.Leave{}, errors.New("today_has_attendance")
		}

		ov, err := m.hasRequestOverlapSelected(ctx, tx, p.RequesterID, []time.Time{today}, uuid.Nil)
		if err != nil {
			return attresp.Leave{}, err
		}
		if ov {
			return attresp.Leave{}, errors.New("today_has_request")
		}
	}

	ov, err := m.hasRequestOverlapSelected(ctx, tx, p.RequesterID, dates, uuid.Nil)
	if err != nil {
		return attresp.Leave{}, err
	}
	if ov {
		return attresp.Leave{}, errors.New("conflict_request")
	}

	hasAtt, err := m.hasAttendanceActivityOnDates(ctx, tx, p.RequesterID, dates)
	if err != nil {
		return attresp.Leave{}, err
	}
	if hasAtt {
		return attresp.Leave{}, errors.New("conflict_attendance")
	}

	if err := m.validateLeaveType(ctx, tx, p.TypeID); err != nil {
		return attresp.Leave{}, err
	}

	ctr, err := m.getActiveContractForUser(ctx, tx, p.RequesterID, start, end)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.Leave{}, errors.New("no_active_contract")
		}
		return attresp.Leave{}, err
	}
	if ctr.ID == uuid.Nil {
		return attresp.Leave{}, errors.New("no_active_contract")
	}
	if !ctr.HasAnnualLeave {
		return attresp.Leave{}, errors.New("no_annual_leave")
	}

	validDates, err := m.collectLeaveDatesBySelected(ctx, tx, dates)
	if err != nil {
		return attresp.Leave{}, err
	}
	if len(validDates) == 0 {
		return attresp.Leave{}, errors.New("no_working_day")
	}

	if err := m.applyLeaveQuotaSelected(ctx, tx, p.RequesterID, validDates, false); err != nil {
		return attresp.Leave{}, err
	}

	chain, err := m.findApproverChain(ctx, tx, ctr.DepartmentID, ctr.OfficeID, p.RequesterID)
	if err != nil {
		return attresp.Leave{}, err
	}

	reqID := uuid.New()

	_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.requests
(id, kind, type_id, requester_id, minutes, note, status, created_at, updated_at)
VALUES ($1,'LEAVE',$2,$3,$4,$5,'SUBMITTED',NOW(),NOW())
`, reqID, p.TypeID, p.RequesterID, p.Minutes, strings.TrimSpace(p.Note))
	if err != nil {
		return attresp.Leave{}, err
	}

	for _, d := range dates {
		_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.request_dates (id, request_id, date, created_at)
VALUES (gen_random_uuid(), $1, $2::date, NOW())
ON CONFLICT (request_id, date) DO NOTHING
`, reqID, dateStrJakarta(d))
		if err != nil {
			return attresp.Leave{}, err
		}
	}

	if err := m.addStatusHistory(ctx, tx, reqID, &p.RequesterID, "", "SUBMITTED", p.Note); err != nil {
		return attresp.Leave{}, err
	}

	if len(p.Attachments) > 0 {
		for _, a := range p.Attachments {
			if strings.TrimSpace(a.URL) == "" {
				continue
			}
			_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.request_attachments (id, request_id, url, filename)
VALUES (gen_random_uuid(), $1, $2, $3)
`, reqID, strings.TrimSpace(a.URL), strings.TrimSpace(a.Filename))
			if err != nil {
				return attresp.Leave{}, err
			}
		}
	}

	for i, ap := range chain {
		_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.request_approvals
(id, request_id, approver_id, approver_level, status, note, step_order, created_at, updated_at)
VALUES (gen_random_uuid(), $1, $2, $3, 'PENDING', NULL, $4, NOW(), NOW())
`, reqID, ap.ApproverID, ap.Level, i+1)
		if err != nil {
			return attresp.Leave{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return attresp.Leave{}, err
	}

	utils.InvalidateLists(m.Cache, ctx, LeaveCachePrefixList)
	return m.GetOne(ctx, reqID)
}

// Approve ...
func (m LeaveModel) Approve(ctx context.Context, reqID, actorID uuid.UUID, note string) (attresp.Leave, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.Leave{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	var requesterID uuid.UUID
	err = tx.QueryRowContext(ctx, `
SELECT requester_id, status
FROM sc_attendance.requests
WHERE id=$1 AND kind='LEAVE'
FOR UPDATE
`, reqID).Scan(&requesterID, &status)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.Leave{}, errors.New("not_found")
		}
		return attresp.Leave{}, err
	}
	if status == "REJECTED" || status == "APPROVED" {
		return attresp.Leave{}, errors.New("not_your_turn")
	}

	rows, err := tx.QueryContext(ctx, `
SELECT id, approver_id, status, step_order, approver_level
FROM sc_attendance.request_approvals
WHERE request_id=$1
ORDER BY step_order
FOR UPDATE
`, reqID)
	if err != nil {
		return attresp.Leave{}, err
	}
	defer func() { _ = rows.Close() }()

	type ap struct {
		ID        uuid.UUID
		Approver  uuid.UUID
		Status    string
		StepOrder int
		Level     string
	}
	var aps []ap
	var current *ap
	for rows.Next() {
		var it ap
		if err := rows.Scan(&it.ID, &it.Approver, &it.Status, &it.StepOrder, &it.Level); err != nil {
			return attresp.Leave{}, err
		}
		aps = append(aps, it)
	}
	if len(aps) == 0 {
		return attresp.Leave{}, errors.New("not_approver")
	}
	for i := range aps {
		if aps[i].Status == "PENDING" {
			current = &aps[i]
			break
		}
	}
	if current == nil {
		return attresp.Leave{}, errors.New("not_your_turn")
	}

	var actorAp *ap
	for i := range aps {
		if aps[i].Approver == actorID {
			actorAp = &aps[i]
			break
		}
	}
	if actorAp == nil {
		return attresp.Leave{}, errors.New("not_approver")
	}
	if actorAp.StepOrder != current.StepOrder {
		return attresp.Leave{}, errors.New("not_your_turn")
	}

	apRes, err := tx.ExecContext(ctx, `
UPDATE sc_attendance.request_approvals
SET status='APPROVE', note=$3, decided_at=NOW(), updated_at=NOW()
WHERE id=$1 AND approver_id=$2 AND status='PENDING'
`, actorAp.ID, actorID, strings.TrimSpace(note))
	if err != nil {
		return attresp.Leave{}, err
	}
	if n, _ := apRes.RowsAffected(); n != 1 {
		return attresp.Leave{}, errors.New("not_your_turn")
	}

	var leftPending int
	err = tx.QueryRowContext(ctx, `
SELECT COUNT(1)
FROM sc_attendance.request_approvals
WHERE request_id=$1 AND status='PENDING'
`, reqID).Scan(&leftPending)
	if err != nil {
		return attresp.Leave{}, err
	}

	if leftPending == 0 {
		var selected []time.Time
		dr, err := tx.QueryContext(ctx, `
SELECT date
FROM sc_attendance.request_dates
WHERE request_id = $1
ORDER BY date
`, reqID)
		if err != nil {
			return attresp.Leave{}, err
		}
		for dr.Next() {
			var d time.Time
			if err := dr.Scan(&d); err != nil {
				_ = dr.Close()
				return attresp.Leave{}, err
			}
			selected = append(selected, d)
		}
		_ = dr.Close()

		selected = normalizeDates(selected)
		if len(selected) == 0 {
			return attresp.Leave{}, errors.New("invalid_date")
		}

		if err := m.applyLeaveQuotaSelected(ctx, tx, requesterID, selected, true); err != nil {
			return attresp.Leave{}, err
		}

		_, err = tx.ExecContext(ctx, `
UPDATE sc_attendance.requests
SET status='APPROVED', updated_at=NOW()
WHERE id=$1
`, reqID)
		if err != nil {
			return attresp.Leave{}, err
		}

		if err := m.addStatusHistory(ctx, tx, reqID, &actorID, status, "APPROVED", note); err != nil {
			return attresp.Leave{}, err
		}

		validDates, err := m.collectLeaveDatesBySelected(ctx, tx, selected)
		if err != nil {
			return attresp.Leave{}, err
		}
		if len(validDates) == 0 {
			return attresp.Leave{}, errors.New("invalid_date")
		}

		for _, d := range validDates {
			_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.attendances
(id, user_id, date, session_no, punch_status, day_status, request_id, created_at, updated_at)
VALUES (gen_random_uuid(), $1, $2::date, 1, NULL, 'ON_LEAVE', $3, NOW(), NOW())
ON CONFLICT (user_id, date, session_no) DO NOTHING
`, requesterID, dateStrJakarta(d), reqID)
			if err != nil {
				return attresp.Leave{}, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return attresp.Leave{}, err
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(LeaveCachePrefixDetail, reqID))
	utils.InvalidateLists(m.Cache, ctx, LeaveCachePrefixList)
	return m.GetOne(ctx, reqID)
}

// Reject ...
func (m LeaveModel) Reject(ctx context.Context, reqID, actorID uuid.UUID, note string) (attresp.Leave, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.Leave{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	err = tx.QueryRowContext(ctx, `
SELECT status
FROM sc_attendance.requests
WHERE id=$1 AND kind='LEAVE'
FOR UPDATE
`, reqID).Scan(&status)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.Leave{}, errors.New("not_found")
		}
		return attresp.Leave{}, err
	}
	if status == "REJECTED" || status == "APPROVED" {
		return attresp.Leave{}, errors.New("not_your_turn")
	}

	rows, err := tx.QueryContext(ctx, `
SELECT id, approver_id, status, step_order
FROM sc_attendance.request_approvals
WHERE request_id=$1
ORDER BY step_order
FOR UPDATE
`, reqID)
	if err != nil {
		return attresp.Leave{}, err
	}
	defer func() { _ = rows.Close() }()

	type ap struct {
		ID        uuid.UUID
		Approver  uuid.UUID
		Status    string
		StepOrder int
	}
	var aps []ap
	var current *ap
	for rows.Next() {
		var it ap
		if err := rows.Scan(&it.ID, &it.Approver, &it.Status, &it.StepOrder); err != nil {
			return attresp.Leave{}, err
		}
		aps = append(aps, it)
	}
	if len(aps) == 0 {
		return attresp.Leave{}, errors.New("not_approver")
	}
	for i := range aps {
		if aps[i].Status == "PENDING" {
			current = &aps[i]
			break
		}
	}
	if current == nil {
		return attresp.Leave{}, errors.New("not_your_turn")
	}

	var actorAp *ap
	for i := range aps {
		if aps[i].Approver == actorID {
			actorAp = &aps[i]
			break
		}
	}
	if actorAp == nil {
		return attresp.Leave{}, errors.New("not_approver")
	}
	if actorAp.StepOrder != current.StepOrder {
		return attresp.Leave{}, errors.New("not_your_turn")
	}

	apRes, err := tx.ExecContext(ctx, `
UPDATE sc_attendance.request_approvals
SET status='REJECT', note=$3, decided_at=NOW(), updated_at=NOW()
WHERE id=$1 AND approver_id=$2 AND status='PENDING'
`, actorAp.ID, actorID, strings.TrimSpace(note))
	if err != nil {
		return attresp.Leave{}, err
	}
	if n, _ := apRes.RowsAffected(); n != 1 {
		return attresp.Leave{}, errors.New("not_your_turn")
	}

	_, err = tx.ExecContext(ctx, `
UPDATE sc_attendance.requests
SET status='REJECTED', updated_at=NOW()
WHERE id=$1
`, reqID)
	if err != nil {
		return attresp.Leave{}, err
	}

	if err := m.addStatusHistory(ctx, tx, reqID, &actorID, status, "REJECTED", note); err != nil {
		return attresp.Leave{}, err
	}

	if err := tx.Commit(); err != nil {
		return attresp.Leave{}, err
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(LeaveCachePrefixDetail, reqID))
	utils.InvalidateLists(m.Cache, ctx, LeaveCachePrefixList)
	return m.GetOne(ctx, reqID)
}

// GetForApprover ...
func (m LeaveModel) GetForApprover(ctx context.Context, q attpayload.LeaveApproverQuery) ([]attresp.Leave, utils.PageMeta, error) {
	wheres := []string{"r.kind='LEAVE'"}
	args := []interface{}{q.ApproverID}

	if q.OnlyPending {
		wheres = append(wheres, `
EXISTS (
  SELECT 1
  FROM sc_attendance.request_approvals ra
  WHERE ra.request_id = r.id
    AND ra.approver_id = $1
    AND ra.status = 'PENDING'
    AND ra.step_order = (
      SELECT MIN(step_order)
      FROM sc_attendance.request_approvals
      WHERE request_id = r.id
        AND status = 'PENDING'
    )
)
`)
	} else {
		wheres = append(wheres, `
EXISTS (
  SELECT 1
  FROM sc_attendance.request_approvals ra
  WHERE ra.request_id = r.id
    AND ra.approver_id = $1
)
`)
	}

	ws := " WHERE " + strings.Join(wheres, " AND ")

	var total int64
	err := db.GetDB().Db.QueryRowContext(ctx, `
SELECT COUNT(1)
FROM sc_attendance.requests r
`+ws, args...).Scan(&total)
	if err != nil {
		return nil, utils.PageMeta{}, err
	}

	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page:    q.Page,
		PerPage: q.PerPage,
		Sort:    "created_at",
		Order:   "desc",
	})

	sqlList := `
SELECT
  r.id,
  r.kind,
  r.type_id,
  r.requester_id,
  r.minutes,
  r.note,
  r.status,
  r.created_at,
  r.updated_at,
  (
    SELECT COALESCE(json_agg(rd.date ORDER BY rd.date), '[]'::json)
    FROM sc_attendance.request_dates rd
    WHERE rd.request_id = r.id
  ) AS dates,
  (` + leaveUserProfileSelect("r.requester_id") + `) AS requester,
  (
    SELECT row_to_json(rt.*) FROM (
      SELECT
        id,
        kind,
        code,
        name,
        max_days,
        max_minutes,
        default_day_tag,
        default_penalty_category,
        default_penalty_percent,
        affects_payroll
      FROM sc_attendance.request_types
      WHERE id = r.type_id
      LIMIT 1
    ) rt
  ) AS type,
  (
    SELECT COALESCE(json_agg(ra.* ORDER BY ra.step_order), '[]'::json) FROM (
      SELECT
        ra.id,
        ra.approver_id,
        ra.approver_level,
        ra.status,
        ra.note,
        ra.step_order,
        ra.decided_at,
        (` + leaveUserProfileSelect("ra.approver_id") + `) AS approver
      FROM sc_attendance.request_approvals ra
      WHERE ra.request_id = r.id
      ORDER BY ra.step_order
    ) ra
  ) AS approvals,
  (
    SELECT COALESCE(json_agg(att.*), '[]'::json) FROM (
      SELECT id, url, filename, created_at
      FROM sc_attendance.request_attachments
      WHERE request_id = r.id
    ) att
  ) AS attachments
FROM sc_attendance.requests r
` + ws + `
ORDER BY r.created_at DESC
LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	var items []attresp.Leave
	if _, err := db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, utils.PageMeta{}, err
	}
	return items, meta, nil
}

// GetHistory ...
func (m LeaveModel) GetHistory(ctx context.Context, userID uuid.UUID, page, perPage int) ([]attresp.Leave, utils.PageMeta, error) {
	wheres := []string{
		"r.kind='LEAVE'",
		"(r.requester_id=$1 OR EXISTS (SELECT 1 FROM sc_attendance.request_approvals ra WHERE ra.request_id=r.id AND ra.approver_id=$1))",
	}
	args := []interface{}{userID}
	ws := " WHERE " + strings.Join(wheres, " AND ")

	var total int64
	err := db.GetDB().Db.QueryRowContext(ctx, `
SELECT COUNT(1)
FROM sc_attendance.requests r
`+ws, args...).Scan(&total)
	if err != nil {
		return nil, utils.PageMeta{}, err
	}

	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 10
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: page, PerPage: perPage, Sort: "created_at", Order: "desc",
	})

	sqlList := `
SELECT
  r.id,
  r.kind,
  r.type_id,
  r.requester_id,
  r.minutes,
  r.note,
  r.status,
  r.created_at,
  r.updated_at,
  (
    SELECT COALESCE(json_agg(rd.date ORDER BY rd.date), '[]'::json)
    FROM sc_attendance.request_dates rd
    WHERE rd.request_id = r.id
  ) AS dates,
  (` + leaveUserProfileSelect("r.requester_id") + `) AS requester,
  (
    SELECT row_to_json(rt.*) FROM (
      SELECT
        id,
        kind,
        code,
        name,
        max_days,
        max_minutes,
        default_day_tag,
        default_penalty_category,
        default_penalty_percent,
        affects_payroll
      FROM sc_attendance.request_types
      WHERE id = r.type_id
      LIMIT 1
    ) rt
  ) AS type,
  (
    SELECT COALESCE(json_agg(ra.* ORDER BY ra.step_order), '[]'::json) FROM (
      SELECT
        ra.id,
        ra.approver_id,
        ra.approver_level,
        ra.status,
        ra.note,
        ra.step_order,
        ra.decided_at,
        (` + leaveUserProfileSelect("ra.approver_id") + `) AS approver
      FROM sc_attendance.request_approvals ra
      WHERE ra.request_id = r.id
      ORDER BY ra.step_order
    ) ra
  ) AS approvals,
  (
    SELECT COALESCE(json_agg(att.*), '[]'::json) FROM (
      SELECT id, url, filename, created_at
      FROM sc_attendance.request_attachments
      WHERE request_id = r.id
    ) att
  ) AS attachments
FROM sc_attendance.requests r
` + ws + `
ORDER BY r.created_at DESC
LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	var items []attresp.Leave
	if _, err := db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, utils.PageMeta{}, err
	}
	return items, meta, nil
}
