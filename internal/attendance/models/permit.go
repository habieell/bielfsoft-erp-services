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

// PermitModel ...
type PermitModel struct {
	Cache    utils.Cache
	detailDB *gorp.DbMap
}

// NewPermitModel ...
func NewPermitModel(cache utils.Cache) *PermitModel { return &PermitModel{Cache: cache} }

const (
	PermitCachePrefixDetail = "permit"
	PermitCachePrefixList   = "permits"
)

// permitJakartaLoc ...
func permitJakartaLoc() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

// permitDateOnlyJakarta ...
func permitDateOnlyJakarta(t time.Time) time.Time {
	loc := permitJakartaLoc()
	tt := t.In(loc)
	y, m, d := tt.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// permitDateStrJakarta ...
func permitDateStrJakarta(t time.Time) string {
	return permitDateOnlyJakarta(t).Format("2006-01-02")
}

// permitTodayJakarta ...
func permitTodayJakarta() time.Time {
	return permitDateOnlyJakarta(time.Now())
}

// contractPermit ...
type contractPermit struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	OfficeID     uuid.UUID
	DepartmentID uuid.UUID
}

// getActiveContract ...
func (m PermitModel) getActiveContract(ctx context.Context, tx *sql.Tx, userID uuid.UUID, onDate time.Time) (contractPermit, error) {
	var c contractPermit
	ds := permitDateStrJakarta(onDate)

	q := `
SELECT id, user_id, office_id, department_id
FROM sc_contract.contracts
WHERE user_id=$1
  AND status='ACTIVE'
  AND (start_date IS NULL OR start_date <= $2::date)
  AND (end_date IS NULL OR end_date >= $2::date)
ORDER BY start_date DESC NULLS LAST, created_at DESC
LIMIT 1
`
	var row *sql.Row
	if tx != nil {
		row = tx.QueryRowContext(ctx, q, userID, ds)
	} else {
		row = db.GetDB().Db.QueryRowContext(ctx, q, userID, ds)
	}
	if err := row.Scan(&c.ID, &c.UserID, &c.OfficeID, &c.DepartmentID); err != nil {
		return c, err
	}
	return c, nil
}

// ensurePermitType ...
func (m PermitModel) ensurePermitType(ctx context.Context, tx *sql.Tx, typeID uuid.UUID) (uuid.UUID, error) {
	if typeID == uuid.Nil {
		return uuid.Nil, errors.New("invalid_permit_type")
	}

	var id uuid.UUID
	var row *sql.Row
	if tx != nil {
		row = tx.QueryRowContext(ctx, `
SELECT id
FROM sc_attendance.request_types
WHERE id=$1
  AND kind='PERMIT'
LIMIT 1
`, typeID)
	} else {
		row = db.GetDB().Db.QueryRowContext(ctx, `
SELECT id
FROM sc_attendance.request_types
WHERE id=$1
  AND kind='PERMIT'
LIMIT 1
`, typeID)
	}

	if err := row.Scan(&id); err != nil {
		if err == sql.ErrNoRows {
			return uuid.Nil, errors.New("invalid_permit_type")
		}
		return uuid.Nil, err
	}

	return id, nil
}

// hasRequestOverlapRange ...
func (m PermitModel) hasRequestOverlapRange(
	ctx context.Context,
	tx *sql.Tx,
	userID uuid.UUID,
	start, end time.Time,
	excludeID uuid.UUID,
) (bool, error) {
	s := permitDateStrJakarta(start)
	e := permitDateStrJakarta(end)

	args := []interface{}{userID, s, e}

	q := `
WITH base AS (
  SELECT
    id,
    COALESCE(start_date, created_at::date) AS s,
    COALESCE(end_date, start_date, created_at::date) AS e
  FROM sc_attendance.requests
  WHERE requester_id = $1
    AND status NOT IN ('REJECTED','CANCELED')
    AND kind IN ('LEAVE','PERMIT','BUSINESS_TRIP')
)
SELECT 1
FROM base b
WHERE
  EXISTS (
    SELECT 1
    FROM sc_attendance.request_dates rd
    WHERE rd.request_id = b.id
      AND rd.date BETWEEN $2::date AND $3::date
  )
  OR (
    NOT EXISTS (
      SELECT 1
      FROM sc_attendance.request_dates rd
      WHERE rd.request_id = b.id
    )
    AND NOT (b.e < $2::date OR b.s > $3::date)
  )
`

	if excludeID != uuid.Nil {
		q = strings.Replace(q,
			"AND kind IN ('LEAVE','PERMIT','BUSINESS_TRIP')",
			fmt.Sprintf("AND kind IN ('LEAVE','PERMIT','BUSINESS_TRIP') AND id <> $%d", len(args)+1),
			1,
		)
		args = append(args, excludeID)
	}

	q += " LIMIT 1"

	var d int
	var err error
	if tx != nil {
		err = tx.QueryRowContext(ctx, q, args...).Scan(&d)
	} else {
		err = db.GetDB().Db.QueryRowContext(ctx, q, args...).Scan(&d)
	}

	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// hasCheckoutOnDate ...
func (m PermitModel) hasCheckoutOnDate(ctx context.Context, tx *sql.Tx, userID uuid.UUID, d time.Time) (bool, error) {
	ds := permitDateStrJakarta(d)

	q := `
SELECT 1
FROM sc_attendance.attendances a
JOIN sc_attendance.attendance_checkouts co ON co.attendance_id = a.id
WHERE a.user_id = $1
  AND a.date = $2::date
LIMIT 1
`
	var v int
	var err error
	if tx != nil {
		err = tx.QueryRowContext(ctx, q, userID, ds).Scan(&v)
	} else {
		err = db.GetDB().Db.QueryRowContext(ctx, q, userID, ds).Scan(&v)
	}

	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// approverInfo ...
type approverInfo struct {
	ApproverID uuid.UUID
	Level      string
}

// buildApprovals ...
func (m PermitModel) buildApprovals(ctx context.Context, tx *sql.Tx, requester uuid.UUID, onDate time.Time) ([]approverInfo, error) {
	c, err := m.getActiveContract(ctx, tx, requester, onDate)
	if err != nil {
		return nil, err
	}

	var supID, mgrID, dirID, hrID, ownerID sql.NullString

	if c.DepartmentID != uuid.Nil {
		if err := tx.QueryRowContext(ctx, `
SELECT supervisor_id, manager_id, director_id
FROM sc_company.departments
WHERE id = $1
LIMIT 1
`, c.DepartmentID).Scan(&supID, &mgrID, &dirID); err != nil && err != sql.ErrNoRows {
			return nil, err
		}
	}

	if c.OfficeID != uuid.Nil {
		if err := tx.QueryRowContext(ctx, `
SELECT o.hr_id, c.owner_id
FROM sc_company.offices o
LEFT JOIN sc_company.companies c ON c.id = o.company_id
WHERE o.id = $1
LIMIT 1
`, c.OfficeID).Scan(&hrID, &ownerID); err != nil && err != sql.ErrNoRows {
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

	var res []approverInfo
	add := func(id *uuid.UUID, level string) {
		if id == nil || *id == uuid.Nil || *id == requester {
			return
		}
		if len(res) > 0 && res[len(res)-1].ApproverID == *id {
			return
		}
		res = append(res, approverInfo{ApproverID: *id, Level: level})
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

	return res, nil
}

// addStatusHistory ...
func (m PermitModel) addStatusHistory(
	ctx context.Context,
	tx *sql.Tx,
	reqID uuid.UUID,
	actorID *uuid.UUID,
	oldStatus, newStatus, note string,
) error {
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

// permitUserProfileSelect ...
func permitUserProfileSelect(userExpr string) string {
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
func (m PermitModel) GetOne(ctx context.Context, id uuid.UUID) (attresp.Permit, error) {
	key := utils.DetailKey(PermitCachePrefixDetail, id)
	var one attresp.Permit
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
SELECT
  r.id, r.kind, r.type_id, r.requester_id,
  r.start_date, r.end_date, r.start_time, r.end_time,
  r.note, r.status, r.created_at, r.updated_at,
  (` + permitUserProfileSelect("r.requester_id") + `) AS requester,
  (SELECT row_to_json(t.*) FROM (SELECT id, kind, code, name FROM sc_attendance.request_types WHERE id=r.type_id LIMIT 1) t) AS type_info,
  (
    SELECT COALESCE(json_agg(ra.* ORDER BY ra.step_order),'[]'::json) FROM (
      SELECT
        ra.id,
        ra.approver_id,
        ra.approver_level,
        ra.status,
        ra.note,
        ra.step_order,
        ra.decided_at,
        (` + permitUserProfileSelect("ra.approver_id") + `) AS approver
      FROM sc_attendance.request_approvals ra
      WHERE ra.request_id=r.id
      ORDER BY ra.step_order
    ) ra
  ) AS approvals,
  (
    SELECT COALESCE(json_agg(att.*),'[]'::json) FROM (
      SELECT id, url, filename, created_at
      FROM sc_attendance.request_attachments
      WHERE request_id=r.id
    ) att
  ) AS attachments
FROM sc_attendance.requests r
WHERE r.id=$1 AND r.kind='PERMIT'
LIMIT 1
`
	var list []attresp.Permit
	if _, err := requestDetailDB(m.detailDB).Select(&list, q, id); err != nil {
		return attresp.Permit{}, err
	}
	if len(list) == 0 {
		return attresp.Permit{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m PermitModel) GetAll(ctx context.Context, qy attresp.PermitQuery) (items []attresp.Permit, meta utils.PageMeta, err error) {
	wheres := []string{"r.kind='PERMIT'"}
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
		add(fmt.Sprintf("r.requester_id = $%d", len(args)+1), *qy.UserID)
	}
	if s := strings.TrimSpace(qy.Status); s != "" {
		add(fmt.Sprintf("r.status = $%d", len(args)+1), strings.ToUpper(s))
	}
	if qy.FromDate != nil {
		add(fmt.Sprintf("r.start_date >= $%d", len(args)+1), qy.FromDate.Format("2006-01-02"))
	}
	if qy.ToDate != nil {
		add(fmt.Sprintf("r.end_date <= $%d", len(args)+1), qy.ToDate.Format("2006-01-02"))
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	listKeyParts := []string{
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.UserID),
		strings.ToUpper(strings.TrimSpace(qy.Status)),
		utils.TimeOrNil(qy.FromDate),
		utils.TimeOrNil(qy.ToDate),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		fmt.Sprint(qy.Page),
		fmt.Sprint(qy.PerPage),
	}
	kList := utils.ListKey(PermitCachePrefixList, listKeyParts...)
	kCount := utils.CountListKey(PermitCachePrefixList, listKeyParts...)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
SELECT COUNT(1)
FROM sc_attendance.requests r
JOIN sc_user.users u ON u.id=r.requester_id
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
		"start_date": "r.start_date",
		"end_date":   "r.end_date",
		"status":     "r.status",
		"created_at": "r.created_at",
		"updated_at": "r.updated_at",
	}, "r.start_date")

	var cached struct {
		Items []attresp.Permit
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
  r.id, r.kind, r.type_id, r.requester_id,
  r.start_date, r.end_date, r.start_time, r.end_time,
  r.note, r.status, r.created_at, r.updated_at,
  (` + permitUserProfileSelect("r.requester_id") + `) AS requester,
  (SELECT row_to_json(t.*)  FROM (SELECT id, kind, code, name FROM sc_attendance.request_types WHERE id=r.type_id LIMIT 1) t) AS type_info,
  (
    SELECT COALESCE(json_agg(ra.* ORDER BY ra.step_order),'[]'::json) FROM (
      SELECT
        ra.id,
        ra.approver_id,
        ra.approver_level,
        ra.status,
        ra.note,
        ra.step_order,
        ra.decided_at,
        (` + permitUserProfileSelect("ra.approver_id") + `) AS approver
      FROM sc_attendance.request_approvals ra
      WHERE ra.request_id=r.id
      ORDER BY ra.step_order
    ) ra
  ) AS approvals,
  (
    SELECT COALESCE(json_agg(att.*),'[]'::json) FROM (
      SELECT id, url, filename, created_at FROM sc_attendance.request_attachments WHERE request_id=r.id
    ) att
  ) AS attachments
FROM sc_attendance.requests r
JOIN sc_user.users u ON u.id=r.requester_id
` + ws + `
ORDER BY ` + col + ` ` + dir + `
LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []attresp.Permit
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}

// GetAllAdmin ...
func (m PermitModel) GetAllAdmin(ctx context.Context, qy attresp.PermitQuery) (items []attresp.Permit, meta utils.PageMeta, err error) {
	wheres := []string{"r.kind='PERMIT'"}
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
	if s := strings.TrimSpace(qy.Status); s != "" {
		add(fmt.Sprintf("r.status = $%d", len(args)+1), strings.ToUpper(s))
	}
	if qy.FromDate != nil {
		add(fmt.Sprintf("r.start_date >= $%d", len(args)+1), qy.FromDate.Format("2006-01-02"))
	}
	if qy.ToDate != nil {
		add(fmt.Sprintf("r.end_date <= $%d", len(args)+1), qy.ToDate.Format("2006-01-02"))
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
JOIN sc_user.users u ON u.id=r.requester_id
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
		"start_date": "r.start_date",
		"end_date":   "r.end_date",
		"status":     "r.status",
		"created_at": "r.created_at",
		"updated_at": "r.updated_at",
	}, "r.start_date")

	sqlList := `
SELECT
  r.id, r.kind, r.type_id, r.requester_id,
  r.start_date, r.end_date, r.start_time, r.end_time,
  r.note, r.status, r.created_at, r.updated_at,
  (` + permitUserProfileSelect("r.requester_id") + `) AS requester,
  (SELECT row_to_json(t.*) FROM (SELECT id, kind, code, name FROM sc_attendance.request_types WHERE id=r.type_id LIMIT 1) t) AS type_info,
  (
    SELECT COALESCE(json_agg(ra.* ORDER BY ra.step_order),'[]'::json) FROM (
      SELECT
        ra.id,
        ra.approver_id,
        ra.approver_level,
        ra.status,
        ra.note,
        ra.step_order,
        ra.decided_at,
        (` + permitUserProfileSelect("ra.approver_id") + `) AS approver
      FROM sc_attendance.request_approvals ra
      WHERE ra.request_id=r.id
      ORDER BY ra.step_order
    ) ra
  ) AS approvals,
  (
    SELECT COALESCE(json_agg(att.*),'[]'::json) FROM (
      SELECT id, url, filename, created_at
      FROM sc_attendance.request_attachments
      WHERE request_id=r.id
    ) att
  ) AS attachments
FROM sc_attendance.requests r
JOIN sc_user.users u ON u.id=r.requester_id
` + ws + `
ORDER BY ` + col + ` ` + dir + `
LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	return items, meta, nil
}

// Create ...
func (m PermitModel) Create(ctx context.Context, p attpayload.PermitCreateParams) (attresp.Permit, error) {
	if p.TypeID == uuid.Nil {
		return attresp.Permit{}, errors.New("invalid_permit_type")
	}
	if p.StartDate.IsZero() || p.EndDate.IsZero() || p.EndDate.Before(p.StartDate) {
		return attresp.Permit{}, errors.New("invalid_date")
	}

	start := permitDateOnlyJakarta(p.StartDate)
	end := permitDateOnlyJakarta(p.EndDate)

	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.Permit{}, err
	}
	defer func() { _ = tx.Rollback() }()

	today := permitTodayJakarta()
	if start.Equal(today) {
		hasCo, err := m.hasCheckoutOnDate(ctx, tx, p.RequesterID, today)
		if err != nil {
			return attresp.Permit{}, err
		}
		if hasCo {
			return attresp.Permit{}, errors.New("today_has_checkout")
		}
	}

	ov, err := m.hasRequestOverlapRange(ctx, tx, p.RequesterID, start, end, uuid.Nil)
	if err != nil {
		return attresp.Permit{}, err
	}
	if ov {
		return attresp.Permit{}, errors.New("conflict_request")
	}

	rtypeID, err := m.ensurePermitType(ctx, tx, p.TypeID)
	if err != nil {
		return attresp.Permit{}, err
	}

	aps, err := m.buildApprovals(ctx, tx, p.RequesterID, start)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.Permit{}, err
		}
		return attresp.Permit{}, err
	}

	reqID := uuid.New()
	sStr := permitDateStrJakarta(start)
	eStr := permitDateStrJakarta(end)

	_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.requests
  (id, kind, type_id, requester_id, start_date, end_date, start_time, end_time, note, status, created_at, updated_at)
VALUES
  ($1,'PERMIT',$2,$3,$4::date,$5::date,$6,$7,$8,'SUBMITTED',NOW(),NOW())
`,
		reqID,
		rtypeID,
		p.RequesterID,
		sStr,
		eStr,
		p.StartTime,
		p.EndTime,
		strings.TrimSpace(p.Note),
	)
	if err != nil {
		return attresp.Permit{}, err
	}

	if err := m.addStatusHistory(ctx, tx, reqID, &p.RequesterID, "", "SUBMITTED", p.Note); err != nil {
		return attresp.Permit{}, err
	}

	if len(p.Attachments) > 0 {
		for _, a := range p.Attachments {
			if strings.TrimSpace(a.URL) == "" {
				continue
			}
			_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.request_attachments
  (id, request_id, url, filename, created_at)
VALUES
  (gen_random_uuid(), $1, $2, $3, COALESCE($4, NOW()))
`,
				reqID,
				strings.TrimSpace(a.URL),
				strings.TrimSpace(a.Filename),
				a.CreatedAt,
			)
			if err != nil {
				return attresp.Permit{}, err
			}
		}
	}

	for i, ap := range aps {
		_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.request_approvals
  (id, request_id, approver_id, approver_level, status, note, step_order, created_at, updated_at)
VALUES
  (gen_random_uuid(), $1, $2, $3, 'PENDING', NULL, $4, NOW(), NOW())
`, reqID, ap.ApproverID, ap.Level, i+1)
		if err != nil {
			return attresp.Permit{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return attresp.Permit{}, err
	}

	return m.GetOne(ctx, reqID)
}

// Approve ...
func (m PermitModel) Approve(ctx context.Context, reqID, actorID uuid.UUID, note string) (attresp.Permit, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.Permit{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	var requesterID uuid.UUID
	var startTime, endTime sql.NullTime

	err = tx.QueryRowContext(ctx, `
SELECT requester_id, status, start_time, end_time
FROM sc_attendance.requests
WHERE id = $1 AND kind = 'PERMIT'
FOR UPDATE
`, reqID).Scan(&requesterID, &status, &startTime, &endTime)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.Permit{}, errors.New("not_found")
		}
		return attresp.Permit{}, err
	}
	if status == "REJECTED" || status == "APPROVED" {
		return attresp.Permit{}, errors.New("not_your_turn")
	}

	rows, err := tx.QueryContext(ctx, `
SELECT id, approver_id, status, step_order, approver_level
FROM sc_attendance.request_approvals
WHERE request_id = $1
ORDER BY step_order
FOR UPDATE
`, reqID)
	if err != nil {
		return attresp.Permit{}, err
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
			return attresp.Permit{}, err
		}
		aps = append(aps, it)
	}
	if len(aps) == 0 {
		return attresp.Permit{}, errors.New("not_approver")
	}
	for i := range aps {
		if aps[i].Status == "PENDING" {
			current = &aps[i]
			break
		}
	}
	if current == nil {
		return attresp.Permit{}, errors.New("not_your_turn")
	}

	var actorAp *ap
	for i := range aps {
		if aps[i].Approver == actorID {
			actorAp = &aps[i]
			break
		}
	}
	if actorAp == nil {
		return attresp.Permit{}, errors.New("not_approver")
	}
	if actorAp.StepOrder != current.StepOrder {
		return attresp.Permit{}, errors.New("not_your_turn")
	}

	apRes, err := tx.ExecContext(ctx, `
UPDATE sc_attendance.request_approvals
SET status = 'APPROVE', note = $3, decided_at = NOW(), updated_at = NOW()
WHERE id = $1 AND approver_id = $2 AND status = 'PENDING'
`, actorAp.ID, actorID, strings.TrimSpace(note))
	if err != nil {
		return attresp.Permit{}, err
	}
	if n, _ := apRes.RowsAffected(); n != 1 {
		return attresp.Permit{}, errors.New("not_your_turn")
	}

	var leftPending int
	if err = tx.QueryRowContext(ctx, `
SELECT COUNT(1)
FROM sc_attendance.request_approvals
WHERE request_id = $1 AND status = 'PENDING'
`, reqID).Scan(&leftPending); err != nil {
		return attresp.Permit{}, err
	}

	if leftPending == 0 {
		_, err = tx.ExecContext(ctx, `
UPDATE sc_attendance.requests
SET status = 'APPROVED', updated_at = NOW()
WHERE id = $1
`, reqID)
		if err != nil {
			return attresp.Permit{}, err
		}

		if err := m.addStatusHistory(ctx, tx, reqID, &actorID, status, "APPROVED", note); err != nil {
			return attresp.Permit{}, err
		}

		isPartial := startTime.Valid || endTime.Valid
		if !isPartial {
			_, err = tx.ExecContext(ctx, `
INSERT INTO sc_attendance.attendances
  (id, user_id, date, session_no, day_status, request_id, created_at, updated_at)
SELECT gen_random_uuid(), $1, dd::date, 1, 'ON_PERMIT', $2, NOW(), NOW()
FROM generate_series(
  (SELECT start_date FROM sc_attendance.requests WHERE id = $2),
  (SELECT end_date   FROM sc_attendance.requests WHERE id = $2),
  INTERVAL '1 day'
) AS dd
ON CONFLICT (user_id, date, session_no) DO NOTHING
`, requesterID, reqID)
			if err != nil {
				return attresp.Permit{}, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return attresp.Permit{}, err
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(PermitCachePrefixDetail, reqID))
	utils.InvalidateLists(m.Cache, ctx, PermitCachePrefixList)
	return m.GetOne(ctx, reqID)
}

// Reject ...
func (m PermitModel) Reject(ctx context.Context, reqID, actorID uuid.UUID, note string) (attresp.Permit, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.Permit{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	err = tx.QueryRowContext(ctx, `
SELECT status
FROM sc_attendance.requests
WHERE id=$1 AND kind='PERMIT'
FOR UPDATE
`, reqID).Scan(&status)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.Permit{}, errors.New("not_found")
		}
		return attresp.Permit{}, err
	}
	if status == "REJECTED" || status == "APPROVED" {
		return attresp.Permit{}, errors.New("not_your_turn")
	}

	rows, err := tx.QueryContext(ctx, `
SELECT id, approver_id, status, step_order
FROM sc_attendance.request_approvals
WHERE request_id=$1
ORDER BY step_order
FOR UPDATE
`, reqID)
	if err != nil {
		return attresp.Permit{}, err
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
			return attresp.Permit{}, err
		}
		aps = append(aps, it)
	}
	if len(aps) == 0 {
		return attresp.Permit{}, errors.New("not_approver")
	}
	for i := range aps {
		if aps[i].Status == "PENDING" {
			current = &aps[i]
			break
		}
	}
	if current == nil {
		return attresp.Permit{}, errors.New("not_your_turn")
	}

	var actorAp *ap
	for i := range aps {
		if aps[i].Approver == actorID {
			actorAp = &aps[i]
			break
		}
	}
	if actorAp == nil {
		return attresp.Permit{}, errors.New("not_approver")
	}
	if actorAp.StepOrder != current.StepOrder {
		return attresp.Permit{}, errors.New("not_your_turn")
	}

	apRes, err := tx.ExecContext(ctx, `
UPDATE sc_attendance.request_approvals
SET status='REJECT', note=$3, decided_at=NOW(), updated_at=NOW()
WHERE id=$1 AND approver_id=$2 AND status='PENDING'
`, actorAp.ID, actorID, strings.TrimSpace(note))
	if err != nil {
		return attresp.Permit{}, err
	}
	if n, _ := apRes.RowsAffected(); n != 1 {
		return attresp.Permit{}, errors.New("not_your_turn")
	}

	_, err = tx.ExecContext(ctx, `
UPDATE sc_attendance.requests
SET status='REJECTED', updated_at=NOW()
WHERE id=$1
`, reqID)
	if err != nil {
		return attresp.Permit{}, err
	}

	if err := m.addStatusHistory(ctx, tx, reqID, &actorID, status, "REJECTED", note); err != nil {
		return attresp.Permit{}, err
	}

	if err := tx.Commit(); err != nil {
		return attresp.Permit{}, err
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(PermitCachePrefixDetail, reqID))
	utils.InvalidateLists(m.Cache, ctx, PermitCachePrefixList)
	return m.GetOne(ctx, reqID)
}

// GetForApprover ...
func (m PermitModel) GetForApprover(ctx context.Context, q attpayload.PermitApproverQuery) ([]attresp.Permit, utils.PageMeta, error) {
	wheres := []string{"r.kind='PERMIT'"}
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
	if err := db.GetDB().Db.QueryRowContext(ctx, `SELECT COUNT(1) FROM sc_attendance.requests r `+ws, args...).Scan(&total); err != nil {
		return nil, utils.PageMeta{}, err
	}
	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}
	limit, offset, meta := utils.Paginate(total, utils.PageParams{Page: q.Page, PerPage: q.PerPage, Sort: "created_at", Order: "desc"})

	sqlList := `
SELECT
  r.id, r.kind, r.type_id, r.requester_id,
  r.start_date, r.end_date, r.start_time, r.end_time,
  r.note, r.status, r.created_at, r.updated_at,
  (` + permitUserProfileSelect("r.requester_id") + `) AS requester,
  (SELECT row_to_json(t.*) FROM (SELECT id, kind, code, name FROM sc_attendance.request_types WHERE id=r.type_id LIMIT 1) t) AS type_info,
  (
    SELECT COALESCE(json_agg(ra.* ORDER BY ra.step_order),'[]'::json) FROM (
      SELECT
        ra.id,
        ra.approver_id,
        ra.approver_level,
        ra.status,
        ra.note,
        ra.step_order,
        ra.decided_at,
        (` + permitUserProfileSelect("ra.approver_id") + `) AS approver
      FROM sc_attendance.request_approvals ra
      WHERE ra.request_id=r.id
      ORDER BY ra.step_order
    ) ra
  ) AS approvals,
  (
    SELECT COALESCE(json_agg(att.*),'[]'::json) FROM (
      SELECT id, url, filename, created_at FROM sc_attendance.request_attachments WHERE request_id=r.id
    ) att
  ) AS attachments
FROM sc_attendance.requests r
` + ws + `
ORDER BY r.created_at DESC
LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	var items []attresp.Permit
	if _, err := db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, utils.PageMeta{}, err
	}
	return items, meta, nil
}

// GetHistory ...
func (m PermitModel) GetHistory(ctx context.Context, q attpayload.PermitHistoryQuery) ([]attresp.Permit, utils.PageMeta, error) {
	wheres := []string{
		"r.kind='PERMIT'",
		"(r.requester_id = $1 OR EXISTS (SELECT 1 FROM sc_attendance.request_approvals ra WHERE ra.request_id=r.id AND ra.approver_id=$1))",
	}
	args := []interface{}{q.ActorID}

	if s := strings.TrimSpace(q.Search); s != "" {
		wheres = append(wheres, fmt.Sprintf("(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d)", len(args)+1, len(args)+2, len(args)+3))
		args = append(args, "%"+s+"%", "%"+s+"%", "%"+s+"%")
	}
	if s := strings.TrimSpace(q.Status); s != "" {
		wheres = append(wheres, fmt.Sprintf("r.status = $%d", len(args)+1))
		args = append(args, strings.ToUpper(s))
	}
	if q.FromDate != nil {
		wheres = append(wheres, fmt.Sprintf("r.start_date >= $%d", len(args)+1))
		args = append(args, q.FromDate.Format("2006-01-02"))
	}
	if q.ToDate != nil {
		wheres = append(wheres, fmt.Sprintf("r.end_date <= $%d", len(args)+1))
		args = append(args, q.ToDate.Format("2006-01-02"))
	}

	ws := " WHERE " + strings.Join(wheres, " AND ")

	var total int64
	if err := db.GetDB().Db.QueryRowContext(ctx, `
SELECT COUNT(1)
FROM sc_attendance.requests r
JOIN sc_user.users u ON u.id=r.requester_id
`+ws, args...).Scan(&total); err != nil {
		return nil, utils.PageMeta{}, err
	}

	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}
	limit, offset, meta := utils.Paginate(total, utils.PageParams{Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, map[string]string{
		"start_date": "r.start_date",
		"end_date":   "r.end_date",
		"status":     "r.status",
		"created_at": "r.created_at",
		"updated_at": "r.updated_at",
	}, "r.created_at")

	sqlList := `
SELECT
  r.id, r.kind, r.type_id, r.requester_id,
  r.start_date, r.end_date, r.start_time, r.end_time,
  r.note, r.status, r.created_at, r.updated_at,
  (` + permitUserProfileSelect("r.requester_id") + `) AS requester,
  (SELECT row_to_json(t.*)  FROM (SELECT id, kind, code, name FROM sc_attendance.request_types WHERE id=r.type_id LIMIT 1) t) AS type_info,
  (
    SELECT COALESCE(json_agg(ra.* ORDER BY ra.step_order),'[]'::json) FROM (
      SELECT
        ra.id,
        ra.approver_id,
        ra.approver_level,
        ra.status,
        ra.note,
        ra.step_order,
        ra.decided_at,
        (` + permitUserProfileSelect("ra.approver_id") + `) AS approver
      FROM sc_attendance.request_approvals ra
      WHERE ra.request_id=r.id
      ORDER BY ra.step_order
    ) ra
  ) AS approvals,
  (
    SELECT COALESCE(json_agg(att.*),'[]'::json) FROM (
      SELECT id, url, filename, created_at FROM sc_attendance.request_attachments WHERE request_id=r.id
    ) att
  ) AS attachments
FROM sc_attendance.requests r
JOIN sc_user.users u ON u.id=r.requester_id
` + ws + `
ORDER BY ` + col + ` ` + dir + `
LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	var items []attresp.Permit
	if _, err := db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, utils.PageMeta{}, err
	}
	return items, meta, nil
}
