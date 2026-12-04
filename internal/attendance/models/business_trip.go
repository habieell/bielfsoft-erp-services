package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

// BusinessTripModel ...
type BusinessTripModel struct {
	cache utils.Cache
}

// NewBusinessTripModel ...
func NewBusinessTripModel(cache utils.Cache) *BusinessTripModel {
	return &BusinessTripModel{cache: cache}
}

// btContract ...
type btContract struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	OfficeID     uuid.UUID
	DepartmentID uuid.UUID
}

// btApprover ...
type btApprover struct {
	ApproverID uuid.UUID
	Level      string
}

var (
	ErrNoActiveContract   = errors.New("no_active_contract")
	ErrInvalidRequestType = errors.New("invalid_request_type")
	ErrInvalidPICUser     = errors.New("invalid_pic_user")
	ErrInvalidMemberIDs   = errors.New("invalid_member_ids")

	ErrForbidden       = errors.New("forbidden")
	ErrInvalidStatus   = errors.New("invalid_status")
	ErrOverlapSchedule = errors.New("overlap_schedule")
	ErrNotFound        = errors.New("not_found")
)

var sortBusinessTripCols = map[string]string{
	"start_date": "r.start_date",
	"end_date":   "r.end_date",
	"status":     "r.status",
	"created_at": "r.created_at",
	"updated_at": "r.updated_at",
}

const businessTripUserProfileSelect = `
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
`

var businessTripSelectCols string

func init() {
	businessTripSelectCols = `
	r.id, r.kind, r.type_id, r.requester_id, r.pic_user_id,
	r.start_date, r.end_date, r.start_time, r.end_time,
	r.minutes, r.note, r.status, r.is_canceled, r.cancel_reason,
	r.created_at, r.updated_at,
	(` + fmt.Sprintf(businessTripUserProfileSelect, "r.requester_id") + `) AS requester,
	(
		SELECT row_to_json(t.*)
		FROM (
			SELECT id, kind, code, name
			FROM sc_attendance.request_types
			WHERE id = r.type_id
			LIMIT 1
		) t
	) AS type_info,
	(
		SELECT COALESCE(json_agg(ra.* ORDER BY ra.step_order), '[]'::json)
		FROM (
			SELECT
				ra.id,
				ra.approver_id,
				ra.approver_level,
				ra.status,
				ra.note,
				ra.step_order,
				ra.decided_at,
				(` + fmt.Sprintf(businessTripUserProfileSelect, "ra.approver_id") + `) AS approver
			FROM sc_attendance.request_approvals ra
			WHERE ra.request_id = r.id
			ORDER BY ra.step_order
		) ra
	) AS approvals,
	(
		SELECT COALESCE(json_agg(att.*), '[]'::json)
		FROM (
			SELECT id, url, filename, created_at
			FROM sc_attendance.request_attachments
			WHERE request_id = r.id
		) att
	) AS attachments,
	(
		SELECT COALESCE(json_agg(m.* ORDER BY m.created_at), '[]'::json)
		FROM (
			SELECT
				rm.id,
				rm.role,
				(` + fmt.Sprintf(businessTripUserProfileSelect, "rm.user_id") + `) AS "user",
				rm.created_at,
				rm.updated_at
			FROM sc_attendance.request_members rm
			WHERE rm.request_id = r.id
		) m
	) AS members,
	(
		SELECT json_build_object(
			'id', d.id,
			'request_id', d.request_id,
			'trip_region', d.trip_region,
			'trip_destination', d.trip_destination,
			'requires_company_vehicle', d.requires_company_vehicle,
			'driver_user_id', d.driver_user_id,
			'driver', CASE
				WHEN du.id IS NULL THEN NULL
				ELSE (` + fmt.Sprintf(businessTripUserProfileSelect, "du.id") + `)
			END,
			'transport', d.transport,
			'vehicle_plate', d.vehicle_plate,
			'note', d.note,
			'needs_cash_advance', d.needs_cash_advance,
			'cash_advance_amount', d.cash_advance_amount,
			'cash_advance_note', d.cash_advance_note,
			'created_at', d.created_at,
			'updated_at', d.updated_at
		)
		FROM sc_attendance.business_trip_details d
		LEFT JOIN sc_user.users du ON du.id = d.driver_user_id
		WHERE d.request_id = r.id
	) AS trip_detail,
	(
		SELECT row_to_json(c.*)
		FROM sc_attendance.business_trip_costs c
		WHERE c.request_id = r.id
		LIMIT 1
	) AS trip_costs,
	(
		SELECT COALESCE(json_agg(json_build_object(
			'id', ta.id,
			'requested_by', ta.requested_by,
			'amount', ta.amount,
			'approved_amount', ta.approved_amount,
			'realized_amount', ta.realized_amount,
			'difference_amount', ta.difference_amount,
			'difference_direction', ta.difference_direction,
			'currency_code', ta.currency_code,
			'reason', ta.reason,
			'status', ta.status,
			'realization_status', ta.realization_status,
			'approved_by', ta.approved_by,
			'approved_by_first_name', tu.first_name,
			'approved_by_last_name', tu.last_name,
			'approved_at', ta.approved_at,
			'finance_verified_by', ta.finance_verified_by,
			'finance_verified_at', ta.finance_verified_at,
			'realization_submitted_at', ta.realization_submitted_at,
			'realization_verified_by', ta.realization_verified_by,
			'realization_verified_at', ta.realization_verified_at,
			'disbursed_at', ta.disbursed_at,
			'payment_method', ta.payment_method,
			'payment_ref', ta.payment_ref,
			'created_at', ta.created_at,
			'updated_at', ta.updated_at,
			'items', (
				SELECT COALESCE(json_agg(json_build_object(
					'id', tai.id,
					'label', tai.label,
					'amount', tai.amount,
					'approved_amount', tai.approved_amount,
					'realized_amount', tai.realized_amount,
					'created_at', tai.created_at,
					'updated_at', tai.updated_at
				) ORDER BY tai.created_at), '[]'::json)
				FROM sc_attendance.business_trip_advance_items tai
				WHERE tai.advance_id = ta.id
			)
		) ORDER BY ta.created_at), '[]'::json)
		FROM sc_attendance.business_trip_advances ta
		LEFT JOIN sc_user.users tu ON tu.id = ta.approved_by
		WHERE ta.request_id = r.id
	) AS trip_advances,
	(
		SELECT COALESCE(json_agg(e.*), '[]'::json)
		FROM sc_attendance.business_trip_expenses e
		WHERE e.request_id = r.id
	) AS trip_expenses,
	(
		SELECT json_build_object(
			'id', br.id,
			'request_id', br.request_id,
			'requested_by', br.requested_by,
			'total_amount', br.total_amount,
			'approved_amount', br.approved_amount,
			'currency_code', br.currency_code,
			'pay_to', br.pay_to,
			'status', br.status,
			'note', br.note,
			'created_at', (br.created_at::timestamptz),
			'updated_at', (br.updated_at::timestamptz),
			'items', (
				SELECT COALESCE(json_agg(json_build_object(
					'expense_id', bri.id,
					'amount', bri.amount,
					'approved_amount', bri.approved_amount,
					'currency_code', br.currency_code,
					'note', bri.label,
					'receipt_url', '',
					'status', br.status,
					'created_at', (bri.created_at::timestamptz),
					'updated_at', (bri.updated_at::timestamptz)
				) ORDER BY bri.created_at), '[]'::json)
				FROM sc_attendance.business_trip_reimbursement_items bri
				WHERE bri.reimbursement_id = br.id
			),
			'attachments', (
				SELECT COALESCE(json_agg(json_build_object(
					'id', bra.id,
					'reimbursement_id', bra.reimbursement_id,
					'url', bra.url,
					'filename', bra.filename,
					'note', bra.note,
					'created_at', (bra.created_at::timestamptz)
				) ORDER BY bra.created_at), '[]'::json)
				FROM sc_attendance.business_trip_reimbursement_attachments bra
				WHERE bra.reimbursement_id = br.id
			)
		)
		FROM sc_attendance.business_trip_reimbursements br
		WHERE br.request_id = r.id
		ORDER BY br.created_at DESC
		LIMIT 1
	) AS trip_reimbursement,
	(
		SELECT COALESCE(json_agg(p.*), '[]'::json)
		FROM (
			SELECT
				p.id,
				p.request_id,
				p.advance_id,
				p.expense_id,
				p.kind,
				p.pay_to,
				p.amount,
				p.currency_code,
				p.payment_method,
				p.payment_date,
				p.payment_ref,
				p.note,
				p.created_by,
				p.created_at,
				(
					SELECT COALESCE(json_agg(pa.*), '[]'::json)
					FROM sc_attendance.business_trip_finance_payment_attachments pa
					WHERE pa.payment_id = p.id
				) AS attachments
			FROM sc_attendance.business_trip_finance_payments p
			WHERE p.request_id = r.id
			ORDER BY p.payment_date, p.created_at
		) p
	) AS trip_finance_payments,
	(
		SELECT row_to_json(br.*)
		FROM (
			SELECT
				id,
				request_id,
				summary,
				detail,
				created_by,
				created_at,
				updated_at
			FROM sc_attendance.business_trip_reports
			WHERE request_id = r.id
			LIMIT 1
		) br
	) AS trip_report,
	(
		SELECT CASE
			WHEN COUNT(*) = 0 THEN NULL
			ELSE json_agg(bp ORDER BY bp.visit_date, bp.created_at)
		END
		FROM (
			SELECT
				id,
				request_id,
				visit_date,
				url,
				filename,
				created_at,
				updated_at
			FROM sc_attendance.business_trip_report_evidences
			WHERE request_id = r.id
		) bp
	) AS trip_proofs
`
}

// BusinessTripAttachmentInput ...
type BusinessTripAttachmentInput struct {
	URL      string
	Filename string
}

// BusinessTripMemberInput ...
type BusinessTripMemberInput struct {
	UserID uuid.UUID
	Role   string
}

// BusinessTripDetailInput ...
type BusinessTripDetailInput struct {
	TripRegion             string
	TripDestination        string
	RequiresCompanyVehicle bool
	DriverUserID           *uuid.UUID
	Transport              string
	VehiclePlate           string
	Note                   string
	NeedsCashAdvance       bool
	CashAdvanceAmount      *float64
	CashAdvanceNote        string
}

// BusinessTripCreateInput ...
type BusinessTripCreateInput struct {
	TypeID      *uuid.UUID
	PICUserID   *uuid.UUID
	StartDate   time.Time
	EndDate     time.Time
	StartTime   *time.Time
	EndTime     *time.Time
	Minutes     *int
	Note        string
	Detail      *BusinessTripDetailInput
	Members     []BusinessTripMemberInput
	Attachments []BusinessTripAttachmentInput
}

// BusinessTripUpdateInput ...
type BusinessTripUpdateInput = BusinessTripCreateInput

// beginTx ...
func (m *BusinessTripModel) beginTx(ctx context.Context) (*sql.Tx, error) {
	return db.GetDB().Db.BeginTx(ctx, nil)
}

// nullTimePtr ...
func (m *BusinessTripModel) nullTimePtr(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{Valid: false}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

// ensureUsersExist ...
func (m *BusinessTripModel) ensureUsersExist(ctx context.Context, tx *sql.Tx, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	uniq := make(map[uuid.UUID]struct{}, len(ids))
	var clean []uuid.UUID
	for _, id := range ids {
		if id == uuid.Nil {
			continue
		}
		if _, ok := uniq[id]; ok {
			continue
		}
		uniq[id] = struct{}{}
		clean = append(clean, id)
	}
	if len(clean) == 0 {
		return nil
	}

	q := `
		SELECT COUNT(1)
		FROM sc_user.users
		WHERE id = ANY($1::uuid[])
	`
	var cnt int
	if err := tx.QueryRowContext(ctx, q, clean).Scan(&cnt); err != nil {
		return err
	}
	if cnt != len(clean) {
		return ErrInvalidMemberIDs
	}
	return nil
}

// getActiveContract ...
func (m BusinessTripModel) getActiveContract(ctx context.Context, tx *sql.Tx, userID uuid.UUID) (btContract, error) {
	var c btContract

	q := `
		SELECT id, user_id, office_id, department_id
		FROM sc_contract.contracts
		WHERE user_id=$1
		  AND status='ACTIVE'
		  AND start_date <= CURRENT_DATE
		  AND (end_date IS NULL OR end_date>=CURRENT_DATE)
		ORDER BY start_date DESC NULLS LAST, created_at DESC
		LIMIT 1
	`

	var row *sql.Row
	if tx != nil {
		row = tx.QueryRowContext(ctx, q, userID)
	} else {
		row = db.GetDB().Db.QueryRowContext(ctx, q, userID)
	}

	if err := row.Scan(&c.ID, &c.UserID, &c.OfficeID, &c.DepartmentID); err != nil {
		if err == sql.ErrNoRows {
			return c, ErrNoActiveContract
		}
		return c, err
	}

	return c, nil
}

// buildApprovals ...
func (m BusinessTripModel) buildApprovals(ctx context.Context, tx *sql.Tx, requester uuid.UUID, contract btContract) ([]btApprover, error) {
	var supID, mgrID, dirID, hrID, ownerID sql.NullString

	if contract.DepartmentID != uuid.Nil {
		if err := tx.QueryRowContext(ctx, `
SELECT supervisor_id, manager_id, director_id
FROM sc_company.departments
WHERE id = $1
LIMIT 1
`, contract.DepartmentID).Scan(&supID, &mgrID, &dirID); err != nil && err != sql.ErrNoRows {
			return nil, err
		}
	}

	if contract.OfficeID != uuid.Nil {
		if err := tx.QueryRowContext(ctx, `
SELECT o.hr_id, c.owner_id
FROM sc_company.offices o
LEFT JOIN sc_company.companies c ON c.id = o.company_id
WHERE o.id = $1
LIMIT 1
`, contract.OfficeID).Scan(&hrID, &ownerID); err != nil && err != sql.ErrNoRows {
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

	var res []btApprover
	add := func(id *uuid.UUID, level string) {
		if id == nil || *id == uuid.Nil || *id == requester {
			return
		}
		if len(res) > 0 && res[len(res)-1].ApproverID == *id {
			return
		}
		res = append(res, btApprover{ApproverID: *id, Level: level})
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

// ensureBusinessTripType ...
func (m BusinessTripModel) ensureBusinessTripType(ctx context.Context, tx *sql.Tx, typeID *uuid.UUID) (uuid.UUID, error) {
	if typeID != nil && *typeID != uuid.Nil {
		var id uuid.UUID
		row := tx.QueryRowContext(ctx, `
			SELECT id
			FROM sc_attendance.request_types
			WHERE id=$1 AND kind='BUSINESS_TRIP'
			LIMIT 1
		`, *typeID)
		if err := row.Scan(&id); err != nil {
			if err == sql.ErrNoRows {
				return uuid.Nil, ErrInvalidRequestType
			}
			return uuid.Nil, err
		}
		return id, nil
	}

	var id uuid.UUID
	row := tx.QueryRowContext(ctx, `
		SELECT id
		FROM sc_attendance.request_types
		WHERE kind='BUSINESS_TRIP' AND code='BUSINESS_TRIP_OUT_OF_TOWN'
		LIMIT 1
	`)
	if err := row.Scan(&id); err != nil {
		if err == sql.ErrNoRows {
			return uuid.Nil, ErrInvalidRequestType
		}
		return uuid.Nil, err
	}

	return id, nil
}

// hasOverlap ...
func (m BusinessTripModel) hasOverlap(ctx context.Context, userID uuid.UUID, start, end time.Time, excludeID uuid.UUID) (bool, error) {
	args := []interface{}{userID, start, end}
	q := `
		SELECT 1
		FROM sc_attendance.requests r
		WHERE r.requester_id = $1
		  AND r.kind IN ('LEAVE','PERMIT','BUSINESS_TRIP')
		  AND r.status NOT IN ('REJECTED','CANCELED')
		  AND (
			EXISTS (
				SELECT 1
				FROM sc_attendance.request_dates rd
				WHERE rd.request_id = r.id
				  AND rd.date BETWEEN $2 AND $3
			)
			OR (
				NOT EXISTS (
					SELECT 1
					FROM sc_attendance.request_dates rd2
					WHERE rd2.request_id = r.id
				)
				AND NOT (r.end_date < $2 OR r.start_date > $3)
			)
		  )
	`

	if excludeID != uuid.Nil {
		q += fmt.Sprintf(" AND r.id <> $%d", len(args)+1)
		args = append(args, excludeID)
	}

	q += " LIMIT 1"

	var d int
	err := db.GetDB().Db.QueryRowContext(ctx, q, args...).Scan(&d)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}

// applyAttendanceForApprovedTrip ...
func (m BusinessTripModel) applyAttendanceForApprovedTrip(ctx context.Context, tx *sql.Tx, reqID uuid.UUID) error {
	var requesterID uuid.UUID
	var status string
	var startDate, endDate time.Time
	var startTime, endTime sql.NullTime

	if err := tx.QueryRowContext(ctx, `
		SELECT requester_id, status, start_date, end_date, start_time, end_time
		FROM sc_attendance.requests
		WHERE id = $1 AND kind = 'BUSINESS_TRIP'
		LIMIT 1
	`, reqID).Scan(&requesterID, &status, &startDate, &endDate, &startTime, &endTime); err != nil {
		return err
	}

	if status != "APPROVED" {
		return nil
	}

	isPartial := startTime.Valid || endTime.Valid
	if isPartial {
		return nil
	}

	_, err := tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.attendances
		(id, user_id, date, session_no, day_status, request_id, created_at, updated_at)
		SELECT
			gen_random_uuid(),
			$1,
			dd::date,
			1,
			'ON_TRIP'::sc_attendance.day_tag,
			$2,
			NOW(),
			NOW()
		FROM generate_series($3::date, $4::date, INTERVAL '1 day') AS dd
		ON CONFLICT (user_id, date, session_no) DO NOTHING
	`, requesterID, reqID, startDate, endDate)

	return err
}

// syncRequestStatusAfterApproval ...
func (m BusinessTripModel) syncRequestStatusAfterApproval(ctx context.Context, tx *sql.Tx, reqID uuid.UUID) error {
	var isCanceled bool
	if err := tx.QueryRowContext(ctx, `
		SELECT is_canceled
		FROM sc_attendance.requests
		WHERE id=$1 AND kind='BUSINESS_TRIP'
		LIMIT 1
	`, reqID).Scan(&isCanceled); err != nil {
		return err
	}
	if isCanceled {
		return nil
	}

	var hasReject bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM sc_attendance.request_approvals
			WHERE request_id=$1 AND status='REJECT'
		)
	`, reqID).Scan(&hasReject); err != nil {
		return err
	}
	if hasReject {
		_, err := tx.ExecContext(ctx, `
			UPDATE sc_attendance.requests
			SET status='REJECTED', updated_at=NOW()
			WHERE id=$1
		`, reqID)
		return err
	}

	var allApproved bool
	if err := tx.QueryRowContext(ctx, `
		SELECT NOT EXISTS (
			SELECT 1
			FROM sc_attendance.request_approvals
			WHERE request_id=$1 AND status <> 'APPROVE'
		)
	`, reqID).Scan(&allApproved); err != nil {
		return err
	}

	if allApproved {
		if _, err := tx.ExecContext(ctx, `
			UPDATE sc_attendance.requests
			SET status='APPROVED', updated_at=NOW()
			WHERE id=$1
		`, reqID); err != nil {
			return err
		}
		if err := m.applyAttendanceForApprovedTrip(ctx, tx, reqID); err != nil {
			return err
		}
	}

	return nil
}

// upsertTripDetail ...
func (m *BusinessTripModel) upsertTripDetail(ctx context.Context, tx *sql.Tx, reqID uuid.UUID, d *BusinessTripDetailInput) error {
	if d == nil {
		return nil
	}

	_, err := tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.business_trip_details
		(id, request_id, trip_region, trip_destination, requires_company_vehicle,
		 driver_user_id, transport, vehicle_plate, note,
		 needs_cash_advance, cash_advance_amount, cash_advance_note,
		 created_at, updated_at)
		VALUES
		(gen_random_uuid(), $1, $2, $3, $4,
		 $5, $6, $7, $8,
		 $9, $10, $11,
		 NOW(), NOW())
		ON CONFLICT (request_id) DO UPDATE SET
			trip_region = EXCLUDED.trip_region,
			trip_destination = EXCLUDED.trip_destination,
			requires_company_vehicle = EXCLUDED.requires_company_vehicle,
			driver_user_id = EXCLUDED.driver_user_id,
			transport = EXCLUDED.transport,
			vehicle_plate = EXCLUDED.vehicle_plate,
			note = EXCLUDED.note,
			needs_cash_advance = EXCLUDED.needs_cash_advance,
			cash_advance_amount = EXCLUDED.cash_advance_amount,
			cash_advance_note = EXCLUDED.cash_advance_note,
			updated_at = NOW()
	`, reqID, d.TripRegion, d.TripDestination, d.RequiresCompanyVehicle,
		d.DriverUserID, d.Transport, d.VehiclePlate, d.Note,
		d.NeedsCashAdvance, d.CashAdvanceAmount, d.CashAdvanceNote,
	)
	return err
}

// replaceMembers ...
func (m *BusinessTripModel) replaceMembers(ctx context.Context, tx *sql.Tx, reqID uuid.UUID, requesterID uuid.UUID, picUserID *uuid.UUID, members []BusinessTripMemberInput) error {
	var checkIDs []uuid.UUID
	checkIDs = append(checkIDs, requesterID)
	if picUserID != nil && *picUserID != uuid.Nil {
		checkIDs = append(checkIDs, *picUserID)
	}
	for _, mm := range members {
		if mm.UserID != uuid.Nil {
			checkIDs = append(checkIDs, mm.UserID)
		}
	}
	if err := m.ensureUsersExist(ctx, tx, checkIDs); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM sc_attendance.request_members
		WHERE request_id=$1
	`, reqID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.request_members
		(id, request_id, user_id, role, created_at, updated_at)
		VALUES (gen_random_uuid(), $1, $2, 'REQUESTER', NOW(), NOW())
	`, reqID, requesterID); err != nil {
		return err
	}

	if picUserID != nil && *picUserID != uuid.Nil && *picUserID != requesterID {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.request_members
			(id, request_id, user_id, role, created_at, updated_at)
			VALUES (gen_random_uuid(), $1, $2, 'PIC', NOW(), NOW())
		`, reqID, *picUserID); err != nil {
			return err
		}
	}

	for _, mm := range members {
		if mm.UserID == uuid.Nil {
			continue
		}
		role := strings.TrimSpace(mm.Role)
		if role == "" {
			role = "MEMBER"
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.request_members
			(id, request_id, user_id, role, created_at, updated_at)
			VALUES (gen_random_uuid(), $1, $2, $3, NOW(), NOW())
		`, reqID, mm.UserID, role)
		if err != nil {
			return err
		}
	}
	return nil
}

// replaceAttachments ...
func (m *BusinessTripModel) replaceAttachments(ctx context.Context, tx *sql.Tx, reqID uuid.UUID, atts []BusinessTripAttachmentInput) error {
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM sc_attendance.request_attachments
		WHERE request_id=$1
	`, reqID); err != nil {
		return err
	}
	for _, a := range atts {
		if strings.TrimSpace(a.URL) == "" {
			continue
		}
		fn := strings.TrimSpace(a.Filename)
		_, err := tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.request_attachments
			(id, request_id, url, filename, created_at)
			VALUES (gen_random_uuid(), $1, $2, $3, NOW())
		`, reqID, a.URL, fn)
		if err != nil {
			return err
		}
	}
	return nil
}

// createApprovals ...
func (m *BusinessTripModel) createApprovals(ctx context.Context, tx *sql.Tx, reqID uuid.UUID, requesterID uuid.UUID, contract btContract) error {
	approvers, err := m.buildApprovals(ctx, tx, requesterID, contract)
	if err != nil {
		return err
	}
	step := 1
	for _, ap := range approvers {
		if ap.ApproverID == uuid.Nil {
			continue
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.request_approvals
			(id, request_id, approver_id, approver_level, status, note, step_order, decided_at)
			VALUES (gen_random_uuid(), $1, $2, $3, 'PENDING', '', $4, NULL)
		`, reqID, ap.ApproverID, ap.Level, step)
		if err != nil {
			return err
		}
		step++
	}
	return nil
}

// ensureRequestOwner ...
func (m *BusinessTripModel) ensureRequestOwner(ctx context.Context, tx *sql.Tx, reqID, requesterID uuid.UUID) (string, error) {
	var status string
	var rid uuid.UUID
	err := tx.QueryRowContext(ctx, `
		SELECT requester_id, status
		FROM sc_attendance.requests
		WHERE id=$1 AND kind='BUSINESS_TRIP'
		LIMIT 1
	`, reqID).Scan(&rid, &status)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", ErrNotFound
		}
		return "", err
	}
	if rid != requesterID {
		return "", ErrForbidden
	}
	return status, nil
}

// CreateDraft ...
func (m *BusinessTripModel) CreateDraft(ctx context.Context, requesterID uuid.UUID, in BusinessTripCreateInput) (attresp.BusinessTrip, error) {
	tx, err := m.beginTx(ctx)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := m.getActiveContract(ctx, tx, requesterID); err != nil {
		return attresp.BusinessTrip{}, err
	}

	typeID, err := m.ensureBusinessTripType(ctx, tx, in.TypeID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if in.PICUserID != nil && *in.PICUserID != uuid.Nil {
		if err := m.ensureUsersExist(ctx, tx, []uuid.UUID{*in.PICUserID}); err != nil {
			if err == ErrInvalidMemberIDs {
				return attresp.BusinessTrip{}, ErrInvalidPICUser
			}
			return attresp.BusinessTrip{}, err
		}
	}

	has, err := m.hasOverlap(ctx, requesterID, in.StartDate, in.EndDate, uuid.Nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if has {
		return attresp.BusinessTrip{}, ErrOverlapSchedule
	}

	reqID := uuid.New()
	st := m.nullTimePtr(in.StartTime)
	et := m.nullTimePtr(in.EndTime)

	var minutes interface{} = nil
	if in.Minutes != nil {
		minutes = *in.Minutes
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.requests
		(id, kind, type_id, requester_id, pic_user_id,
		 start_date, end_date, start_time, end_time,
		 minutes, note, status, is_canceled, cancel_reason,
		 created_at, updated_at)
		VALUES
		($1, 'BUSINESS_TRIP', $2, $3, $4,
		 $5, $6, $7, $8,
		 $9, $10, 'DRAFT', FALSE, '',
		 NOW(), NOW())
	`, reqID, typeID, requesterID, in.PICUserID,
		in.StartDate, in.EndDate, st, et,
		minutes, strings.TrimSpace(in.Note),
	)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err := m.upsertTripDetail(ctx, tx, reqID, in.Detail); err != nil {
		return attresp.BusinessTrip{}, err
	}
	if err := m.replaceMembers(ctx, tx, reqID, requesterID, in.PICUserID, in.Members); err != nil {
		return attresp.BusinessTrip{}, err
	}
	if err := m.replaceAttachments(ctx, tx, reqID, in.Attachments); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err := tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// UpdateDraft ...
func (m *BusinessTripModel) UpdateDraft(ctx context.Context, reqID uuid.UUID, requesterID uuid.UUID, in BusinessTripUpdateInput) (attresp.BusinessTrip, error) {
	tx, err := m.beginTx(ctx)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() { _ = tx.Rollback() }()

	status, err := m.ensureRequestOwner(ctx, tx, reqID, requesterID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if status != "DRAFT" {
		return attresp.BusinessTrip{}, ErrInvalidStatus
	}

	typeID, err := m.ensureBusinessTripType(ctx, tx, in.TypeID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	has, err := m.hasOverlap(ctx, requesterID, in.StartDate, in.EndDate, reqID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if has {
		return attresp.BusinessTrip{}, ErrOverlapSchedule
	}

	st := m.nullTimePtr(in.StartTime)
	et := m.nullTimePtr(in.EndTime)

	var minutes interface{} = nil
	if in.Minutes != nil {
		minutes = *in.Minutes
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE sc_attendance.requests
		SET type_id=$2,
			pic_user_id=$3,
			start_date=$4,
			end_date=$5,
			start_time=$6,
			end_time=$7,
			minutes=$8,
			note=$9,
			updated_at=NOW()
		WHERE id=$1 AND kind='BUSINESS_TRIP'
	`, reqID, typeID, in.PICUserID, in.StartDate, in.EndDate, st, et, minutes, strings.TrimSpace(in.Note))
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err := m.upsertTripDetail(ctx, tx, reqID, in.Detail); err != nil {
		return attresp.BusinessTrip{}, err
	}
	if err := m.replaceMembers(ctx, tx, reqID, requesterID, in.PICUserID, in.Members); err != nil {
		return attresp.BusinessTrip{}, err
	}
	if err := m.replaceAttachments(ctx, tx, reqID, in.Attachments); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err := tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// Submit ...
func (m *BusinessTripModel) Submit(ctx context.Context, reqID uuid.UUID, requesterID uuid.UUID) (attresp.BusinessTrip, error) {
	tx, err := m.beginTx(ctx)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() { _ = tx.Rollback() }()

	status, err := m.ensureRequestOwner(ctx, tx, reqID, requesterID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if status != "DRAFT" {
		return attresp.BusinessTrip{}, ErrInvalidStatus
	}

	contract, err := m.getActiveContract(ctx, tx, requesterID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	var startDate, endDate time.Time
	if err := tx.QueryRowContext(ctx, `
		SELECT start_date, end_date
		FROM sc_attendance.requests
		WHERE id=$1 AND kind='BUSINESS_TRIP'
		LIMIT 1
	`, reqID).Scan(&startDate, &endDate); err != nil {
		return attresp.BusinessTrip{}, err
	}
	has, err := m.hasOverlap(ctx, requesterID, startDate, endDate, reqID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if has {
		return attresp.BusinessTrip{}, ErrOverlapSchedule
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE sc_attendance.requests
		SET status='SUBMITTED', updated_at=NOW()
		WHERE id=$1 AND kind='BUSINESS_TRIP'
	`, reqID); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM sc_attendance.request_approvals
		WHERE request_id=$1
	`, reqID); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err := m.createApprovals(ctx, tx, reqID, requesterID, contract); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err := tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// Cancel ...
func (m *BusinessTripModel) Cancel(ctx context.Context, reqID uuid.UUID, requesterID uuid.UUID, reason string) (attresp.BusinessTrip, error) {
	tx, err := m.beginTx(ctx)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() { _ = tx.Rollback() }()

	status, err := m.ensureRequestOwner(ctx, tx, reqID, requesterID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if status == "APPROVED" {
		return attresp.BusinessTrip{}, ErrInvalidStatus
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE sc_attendance.requests
		SET status='CANCELED',
			is_canceled=TRUE,
			cancel_reason=$3,
			updated_at=NOW()
		WHERE id=$1 AND kind='BUSINESS_TRIP' AND requester_id=$2
	`, reqID, requesterID, strings.TrimSpace(reason)); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err := tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// DecideApproval ...
func (m *BusinessTripModel) DecideApproval(ctx context.Context, reqID uuid.UUID, approverID uuid.UUID, decision string, note string) (attresp.BusinessTrip, error) {
	decision = strings.ToUpper(strings.TrimSpace(decision))
	if decision != "APPROVE" && decision != "REJECT" {
		return attresp.BusinessTrip{}, errors.New("invalid_decision")
	}

	tx, err := m.beginTx(ctx)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	var isCanceled bool
	if err := tx.QueryRowContext(ctx, `
		SELECT status, is_canceled
		FROM sc_attendance.requests
		WHERE id=$1 AND kind='BUSINESS_TRIP'
		LIMIT 1
	`, reqID).Scan(&status, &isCanceled); err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, ErrNotFound
		}
		return attresp.BusinessTrip{}, err
	}
	if isCanceled || status != "SUBMITTED" {
		return attresp.BusinessTrip{}, ErrInvalidStatus
	}

	var approvalID uuid.UUID
	err = tx.QueryRowContext(ctx, `
		SELECT ra.id
		FROM sc_attendance.request_approvals ra
		WHERE ra.request_id=$1
		  AND ra.approver_id=$2
		  AND ra.status='PENDING'
		  AND NOT EXISTS (
			  SELECT 1
			  FROM sc_attendance.request_approvals ra_prev
			  WHERE ra_prev.request_id = ra.request_id
			    AND ra_prev.step_order < ra.step_order
			    AND ra_prev.status = 'PENDING'
		  )
		LIMIT 1
	`, reqID, approverID).Scan(&approvalID)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, ErrForbidden
		}
		return attresp.BusinessTrip{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE sc_attendance.request_approvals
		SET status=$2,
			note=$3,
			decided_at=NOW()
		WHERE id=$1
	`, approvalID, decision, strings.TrimSpace(note)); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err := m.syncRequestStatusAfterApproval(ctx, tx, reqID); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err := tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// GetOne ...
func (m BusinessTripModel) GetOne(ctx context.Context, id uuid.UUID) (attresp.BusinessTrip, error) {
	q := `
		SELECT
			` + businessTripSelectCols + `
		FROM sc_attendance.requests r
		WHERE r.id=$1 AND r.kind='BUSINESS_TRIP'
		LIMIT 1
	`

	var list []attresp.BusinessTrip
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return attresp.BusinessTrip{}, err
	}
	if len(list) == 0 {
		return attresp.BusinessTrip{}, sql.ErrNoRows
	}
	return list[0], nil
}

// GetAll ...
func (m BusinessTripModel) GetAll(ctx context.Context, qy attresp.BusinessTripQuery) (items []attresp.BusinessTrip, meta utils.PageMeta, err error) {
	wheres := []string{"r.kind='BUSINESS_TRIP'"}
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
		add(fmt.Sprintf("r.start_date >= $%d", len(args)+1), *qy.FromDate)
	}
	if qy.ToDate != nil {
		add(fmt.Sprintf("r.end_date <= $%d", len(args)+1), *qy.ToDate)
	}

	if qy.ApproverID != nil {
		if qy.OnlyPending {
			add("r.status = 'SUBMITTED'")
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

	if qy.Page <= 0 {
		qy.Page = 1
	}
	if qy.PerPage <= 0 {
		qy.PerPage = 10
	}
	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: qy.Page, PerPage: qy.PerPage, Sort: qy.Sort, Order: qy.Order,
	})
	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, sortBusinessTripCols, "r.created_at")

	sqlList := `
		SELECT
			` + businessTripSelectCols + `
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
