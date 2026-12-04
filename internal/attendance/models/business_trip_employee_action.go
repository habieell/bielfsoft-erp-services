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
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
)

var mbt BusinessTripModel

// Create ...
func (m *BusinessTripEmployeeModel) Create(ctx context.Context, params attpayload.BusinessTripEmployeeCreateParams) (attresp.BusinessTrip, error) {
	d := db.GetDB()

	tx, err := d.Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if params.EndDate.Before(params.StartDate) {
		return attresp.BusinessTrip{}, errors.New("invalid_date")
	}

	contract, err := mbt.getActiveContract(ctx, tx, params.RequesterID)
	if err != nil {
		if errors.Is(err, ErrNoActiveContract) {
			return attresp.BusinessTrip{}, ErrNoActiveContract
		}
		return attresp.BusinessTrip{}, err
	}

	typeID, err := mbt.ensureBusinessTripType(ctx, tx, params.TypeID)
	if err != nil {
		if errors.Is(err, ErrInvalidRequestType) {
			return attresp.BusinessTrip{}, ErrInvalidRequestType
		}
		return attresp.BusinessTrip{}, err
	}

	if params.PicUserID != nil && *params.PicUserID != uuid.Nil {
		var exists bool
		if err = tx.QueryRowContext(ctx, `
			SELECT EXISTS(SELECT 1 FROM sc_user.users WHERE id = $1)
		`, *params.PicUserID).Scan(&exists); err != nil {
			return attresp.BusinessTrip{}, err
		}
		if !exists {
			return attresp.BusinessTrip{}, ErrInvalidPICUser
		}
	}

	if len(params.MemberIDs) > 0 {
		for _, mid := range params.MemberIDs {
			if mid == uuid.Nil {
				continue
			}
			var exists bool
			if err = tx.QueryRowContext(ctx, `
				SELECT EXISTS(SELECT 1 FROM sc_user.users WHERE id = $1)
			`, mid).Scan(&exists); err != nil {
				return attresp.BusinessTrip{}, err
			}
			if !exists {
				return attresp.BusinessTrip{}, ErrInvalidMemberIDs
			}
		}
	}

	hasOverlap, err := mbt.hasOverlap(ctx, params.RequesterID, params.StartDate, params.EndDate, uuid.Nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if hasOverlap {
		return attresp.BusinessTrip{}, errors.New("pengajuan di tanggal tersebut sudah dibuat")
	}

	reqID := uuid.New()
	now := time.Now()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.requests (
			id, kind, type_id, requester_id, pic_user_id,
			start_date, end_date, start_time, end_time,
			minutes, note, status, is_canceled, cancel_reason,
			created_at, updated_at
		) VALUES (
			$1, 'BUSINESS_TRIP', $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, 'SUBMITTED', false, NULL,
			$11, $11
		)
	`,
		reqID,
		typeID,
		params.RequesterID,
		params.PicUserID,
		params.StartDate,
		params.EndDate,
		params.StartTime,
		params.EndTime,
		params.Minutes,
		strings.TrimSpace(params.Note),
		now,
	)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.business_trip_details (
			id, request_id, trip_destination,
			requires_company_vehicle, driver_user_id, transport,
			vehicle_plate, note, needs_cash_advance,
			cash_advance_amount, cash_advance_note,
			created_at, updated_at
		) VALUES (
			$1, $2, $3,
			$4, $5, $6,
			$7, $8, $9,
			$10, $11,
			$12, $12
		)
	`,
		uuid.New(),
		reqID,
		strings.TrimSpace(params.Destination),
		params.RequiresCompanyVehicle,
		params.DriverUserID,
		strings.TrimSpace(params.Transport),
		strings.TrimSpace(params.VehiclePlate),
		strings.TrimSpace(params.TripNote),
		params.NeedsCashAdvance,
		params.CashAdvanceAmount,
		strings.TrimSpace(params.CashAdvanceNote),
		now,
	)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if params.PicUserID != nil && *params.PicUserID != uuid.Nil {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.request_members (
				id, request_id, user_id, role, created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, $5)
		`,
			uuid.New(),
			reqID,
			*params.PicUserID,
			"PIC",
			now,
		)
		if err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	for _, mid := range params.MemberIDs {
		if mid == uuid.Nil {
			continue
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.request_members (
				id, request_id, user_id, role, created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, $5)
		`,
			uuid.New(),
			reqID,
			mid,
			"MEMBER",
			now,
		)
		if err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	for _, att := range params.Attachments {
		if strings.TrimSpace(att.URL) == "" {
			continue
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.request_attachments (
				id, request_id, url, filename, created_at
			) VALUES ($1, $2, $3, $4, $5)
		`,
			uuid.New(),
			reqID,
			att.URL,
			strings.TrimSpace(att.Filename),
			now,
		)
		if err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	approvers, err := mbt.buildApprovals(ctx, tx, params.RequesterID, contract)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if params.NeedsCashAdvance {
		hasHR := false
		for _, ap := range approvers {
			if strings.EqualFold(strings.TrimSpace(fmt.Sprint(ap.Level)), "HR") {
				hasHR = true
				break
			}
		}
		if !hasHR {
			return attresp.BusinessTrip{}, errors.New("hr_approver_required")
		}
	}

	for i, ap := range approvers {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.request_approvals (
				id, request_id, approver_id, approver_level,
				status, note, step_order, decided_at,
				created_at, updated_at
			) VALUES (
				$1, $2, $3, $4,
				'PENDING', NULL, $5, NULL,
				$6, $6
			)
		`,
			uuid.New(),
			reqID,
			ap.ApproverID,
			ap.Level,
			i+1,
			now,
		)
		if err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	if params.NeedsCashAdvance {
		var total float64
		if params.CashAdvanceAmount != nil {
			total = *params.CashAdvanceAmount
		} else {
			for _, it := range params.AdvanceItems {
				total += it.Amount
			}
		}

		advID := uuid.New()
		_, err = tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.business_trip_advances (
				id, request_id, requested_by, amount,
				approved_amount, realized_amount, difference_amount,
				difference_direction, currency_code, reason,
				status, realization_status,
				approved_by, approved_at,
				finance_verified_by, finance_verified_at,
				realization_submitted_at, realization_verified_by,
				realization_verified_at, disbursed_at,
				payment_method, payment_ref,
				created_at, updated_at
			) VALUES (
				$1, $2, $3, $4,
				0, 0, 0,
				NULL, $5, $6,
				'PENDING', 'DRAFT',
				NULL, NULL,
				NULL, NULL,
				NULL, NULL,
				NULL, NULL,
				'', '',
				$7, $7
			)
		`,
			advID,
			reqID,
			params.RequesterID,
			total,
			"IDR",
			strings.TrimSpace(params.CashAdvanceNote),
			now,
		)
		if err != nil {
			return attresp.BusinessTrip{}, err
		}

		for _, it := range params.AdvanceItems {
			label := strings.TrimSpace(it.Label)
			if label == "" {
				continue
			}
			_, err = tx.ExecContext(ctx, `
				INSERT INTO sc_attendance.business_trip_advance_items (
					id, advance_id, label, amount,
					approved_amount, realized_amount,
					created_at, updated_at
				) VALUES (
					$1, $2, $3, $4,
					0, 0,
					$5, $5
				)
			`,
				uuid.New(),
				advID,
				label,
				it.Amount,
				now,
			)
			if err != nil {
				return attresp.BusinessTrip{}, err
			}
		}
	}

	if err = tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// Cancel ...
func (m *BusinessTripEmployeeModel) Cancel(ctx context.Context, reqID, actorID uuid.UUID, form attpayload.BusinessTripEmployeeCancelForm) (attresp.BusinessTrip, error) {
	d := db.GetDB()

	tx, err := d.Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var requesterID uuid.UUID
	var status string
	var isCanceled bool
	var kind string

	err = tx.QueryRowContext(ctx, `
		SELECT requester_id, status, is_canceled, kind
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&requesterID, &status, &isCanceled, &kind)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}
	if kind != "BUSINESS_TRIP" {
		return attresp.BusinessTrip{}, errors.New("not_found")
	}
	if requesterID != actorID {
		return attresp.BusinessTrip{}, errors.New("forbidden")
	}
	if isCanceled || status == "CANCELED" || status == "REJECTED" {
		return attresp.BusinessTrip{}, errors.New("already_final")
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE sc_attendance.requests
		SET is_canceled = TRUE,
			cancel_reason = $2,
			status = 'CANCELED',
			updated_at = NOW()
		WHERE id = $1
	`, reqID, strings.TrimSpace(form.Reason))
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err = tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// Approve ...
func (m *BusinessTripEmployeeModel) Approve(ctx context.Context, reqID, actorID uuid.UUID, note string) (attresp.BusinessTrip, error) {
	d := db.GetDB()

	tx, err := d.Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var status string
	var isCanceled bool
	var kind string

	err = tx.QueryRowContext(ctx, `
		SELECT status, is_canceled, kind
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&status, &isCanceled, &kind)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}
	if kind != "BUSINESS_TRIP" {
		return attresp.BusinessTrip{}, errors.New("not_found")
	}
	if isCanceled || status == "CANCELED" || status == "REJECTED" {
		return attresp.BusinessTrip{}, errors.New("already_final")
	}

	var rapprovalID uuid.UUID
	var raStatus string
	var stepOrder int

	err = tx.QueryRowContext(ctx, `
		SELECT id, status, step_order
		FROM sc_attendance.request_approvals
		WHERE request_id = $1
		  AND approver_id = $2
		ORDER BY step_order
		LIMIT 1
	`, reqID, actorID).Scan(&rapprovalID, &raStatus, &stepOrder)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("forbidden")
		}
		return attresp.BusinessTrip{}, err
	}

	var hasPrevPending bool
	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM sc_attendance.request_approvals
			WHERE request_id = $1
			  AND step_order < $2
			  AND status = 'PENDING'
		)
	`, reqID, stepOrder).Scan(&hasPrevPending)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if raStatus != "PENDING" || hasPrevPending {
		return attresp.BusinessTrip{}, errors.New("not_pending")
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE sc_attendance.request_approvals
		SET status = 'APPROVE',
			note = $2,
			decided_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`, rapprovalID, strings.TrimSpace(note))
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err = mbt.syncRequestStatusAfterApproval(ctx, tx, reqID); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err = tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// Reject ...
func (m *BusinessTripEmployeeModel) Reject(ctx context.Context, reqID, actorID uuid.UUID, note string) (attresp.BusinessTrip, error) {
	d := db.GetDB()

	tx, err := d.Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var status string
	var isCanceled bool
	var kind string

	err = tx.QueryRowContext(ctx, `
		SELECT status, is_canceled, kind
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&status, &isCanceled, &kind)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}
	if kind != "BUSINESS_TRIP" {
		return attresp.BusinessTrip{}, errors.New("not_found")
	}
	if isCanceled || status == "CANCELED" || status == "REJECTED" {
		return attresp.BusinessTrip{}, errors.New("already_final")
	}

	var rapprovalID uuid.UUID
	var raStatus string
	var stepOrder int

	err = tx.QueryRowContext(ctx, `
		SELECT id, status, step_order
		FROM sc_attendance.request_approvals
		WHERE request_id = $1
		  AND approver_id = $2
		ORDER BY step_order
		LIMIT 1
	`, reqID, actorID).Scan(&rapprovalID, &raStatus, &stepOrder)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("forbidden")
		}
		return attresp.BusinessTrip{}, err
	}

	var hasPrevPending bool
	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM sc_attendance.request_approvals
			WHERE request_id = $1
			  AND step_order < $2
			  AND status = 'PENDING'
		)
	`, reqID, stepOrder).Scan(&hasPrevPending)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if raStatus != "PENDING" || hasPrevPending {
		return attresp.BusinessTrip{}, errors.New("not_pending")
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE sc_attendance.request_approvals
		SET status = 'REJECT',
			note = $2,
			decided_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`, rapprovalID, strings.TrimSpace(note))
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err = mbt.syncRequestStatusAfterApproval(ctx, tx, reqID); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err = tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// CreateReimbursement ...
func (m *BusinessTripEmployeeModel) CreateReimbursement(ctx context.Context, reqID, actorID uuid.UUID, params attpayload.BusinessTripReimbursementCreateParams) (attresp.BusinessTrip, error) {
	d := db.GetDB()

	tx, err := d.Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var requesterID uuid.UUID
	var status string
	var kind string

	err = tx.QueryRowContext(ctx, `
		SELECT requester_id, status, kind
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&requesterID, &status, &kind)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}
	if kind != "BUSINESS_TRIP" {
		return attresp.BusinessTrip{}, errors.New("not_found")
	}
	if requesterID != actorID {
		return attresp.BusinessTrip{}, errors.New("forbidden")
	}
	if status != "APPROVED" && status != "COMPLETED" {
		return attresp.BusinessTrip{}, errors.New("invalid_status")
	}

	var exists bool
	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM sc_attendance.business_trip_reimbursements
			WHERE request_id = $1
		)
	`, reqID).Scan(&exists)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if exists {
		return attresp.BusinessTrip{}, errors.New("already_reimbursed")
	}

	if len(params.Items) == 0 {
		return attresp.BusinessTrip{}, errors.New("no_items")
	}

	var total float64
	for _, it := range params.Items {
		if it.Amount <= 0 {
			return attresp.BusinessTrip{}, errors.New("no_items")
		}
		total += it.Amount
	}

	now := time.Now()
	reimbID := uuid.New()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.business_trip_reimbursements (
			id,
			request_id,
			requested_by,
			total_amount,
			approved_amount,
			currency_code,
			pay_to,
			note,
			status,
			created_by,
			created_at,
			updated_at
		) VALUES (
			$1,
			$2,
			$3,
			$4,
			NULL,
			'IDR',
			'EMPLOYEE',
			$5,
			'PENDING',
			$3,
			$6,
			$6
		)
	`,
		reimbID,
		reqID,
		actorID,
		total,
		strings.TrimSpace(params.Note),
		now,
	)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	for _, it := range params.Items {
		label := strings.TrimSpace(it.Label)
		if label == "" {
			continue
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.business_trip_reimbursement_items (
				id,
				reimbursement_id,
				label,
				amount,
				approved_amount,
				created_at,
				updated_at
			) VALUES (
				$1,
				$2,
				$3,
				$4,
				NULL,
				$5,
				$5
			)
		`,
			uuid.New(),
			reimbID,
			label,
			it.Amount,
			now,
		)
		if err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	for _, att := range params.Attachments {
		if strings.TrimSpace(att.URL) == "" {
			continue
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.business_trip_reimbursement_attachments (
				id,
				reimbursement_id,
				url,
				filename,
				created_at
			) VALUES (
				$1,
				$2,
				$3,
				$4,
				$5
			)
		`,
			uuid.New(),
			reimbID,
			att.URL,
			strings.TrimSpace(att.Filename),
			now,
		)
		if err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	var receiptURL *string
	if len(params.Attachments) > 0 {
		u := strings.TrimSpace(params.Attachments[0].URL)
		if u != "" {
			receiptURL = &u
		}
	}

	expenseID := uuid.New()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.business_trip_expenses (
			id,
			request_id,
			expense_category,
			expense_amount,
			approved_amount,
			currency_code,
			payer_type,
			pay_to,
			receipt_url,
			note,
			is_realization,
			tax_amount,
			status,
			paid_at,
			paid_by,
			payment_method,
			payment_ref,
			created_at,
			updated_at
		) VALUES (
			$1,
			$2,
			'OTHER',
			$3,
			NULL,
			'IDR',
			'EMPLOYEE',
			'EMPLOYEE',
			$4,
			$5,
			FALSE,
			0,
			'SUBMITTED',
			NULL,
			NULL,
			NULL,
			NULL,
			$6,
			$6
		)
	`,
		expenseID,
		reqID,
		total,
		receiptURL,
		strings.TrimSpace(params.Note),
		now,
	)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err = tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// CreateRealization ...
func (m *BusinessTripEmployeeModel) CreateRealization(ctx context.Context, reqID, actorID uuid.UUID, params attpayload.BusinessTripRealizationCreateParams) (attresp.BusinessTrip, error) {
	d := db.GetDB()

	tx, err := d.Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var requesterID uuid.UUID
	var status string
	var kind string

	err = tx.QueryRowContext(ctx, `
		SELECT requester_id, status, kind
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&requesterID, &status, &kind)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}
	if kind != "BUSINESS_TRIP" {
		return attresp.BusinessTrip{}, errors.New("not_found")
	}
	if requesterID != actorID {
		return attresp.BusinessTrip{}, errors.New("forbidden")
	}
	if status != "APPROVED" && status != "COMPLETED" {
		return attresp.BusinessTrip{}, errors.New("invalid_status")
	}

	var hasAdvance bool
	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM sc_attendance.business_trip_advances
			WHERE request_id = $1
		)
	`, reqID).Scan(&hasAdvance)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if !hasAdvance {
		return attresp.BusinessTrip{}, errors.New("no_cash_advance")
	}

	expenseID := uuid.New()
	now := time.Now()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.business_trip_expenses (
			id,
			request_id,
			expense_category,
			expense_amount,
			approved_amount,
			currency_code,
			payer_type,
			pay_to,
			receipt_url,
			note,
			is_realization,
			tax_amount,
			status,
			paid_at,
			paid_by,
			payment_method,
			payment_ref,
			created_at,
			updated_at
		) VALUES (
			$1,
			$2,
			$3,
			$4,
			NULL,
			$5,
			'ADVANCE',
			$6,
			NULL,
			$7,
			TRUE,
			0,
			'SUBMITTED',
			NULL,
			NULL,
			NULL,
			NULL,
			$8,
			$8
		)
	`,
		expenseID,
		reqID,
		params.ExpenseCategory,
		params.ExpenseAmount,
		params.CurrencyCode,
		params.PayTo,
		strings.TrimSpace(params.Note),
		now,
	)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	for _, att := range params.Attachments {
		if strings.TrimSpace(att.URL) == "" {
			continue
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.business_trip_expense_attachments (
				id, expense_id, url, filename, created_at
			) VALUES (
				$1, $2, $3, $4, $5
			)
		`,
			uuid.New(),
			expenseID,
			att.URL,
			strings.TrimSpace(att.Filename),
			now,
		)
		if err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	if err = tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// CreateReport ...
func (m *BusinessTripEmployeeModel) CreateReport(ctx context.Context, reqID, actorID uuid.UUID, params attpayload.BusinessTripReportParams) (attresp.BusinessTrip, error) {
	d := db.GetDB()

	tx, err := d.Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var requesterID uuid.UUID
	var status string
	var kind string

	err = tx.QueryRowContext(ctx, `
		SELECT requester_id, status, kind
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&requesterID, &status, &kind)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}
	if kind != "BUSINESS_TRIP" {
		return attresp.BusinessTrip{}, errors.New("not_found")
	}
	if requesterID != actorID {
		return attresp.BusinessTrip{}, errors.New("forbidden")
	}
	if status != "APPROVED" && status != "COMPLETED" {
		return attresp.BusinessTrip{}, errors.New("invalid_status")
	}

	now := time.Now()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.business_trip_reports (
			id,
			request_id,
			summary,
			detail,
			created_by,
			created_at,
			updated_at
		) VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$6
		)
		ON CONFLICT (request_id)
		DO UPDATE SET
			summary = EXCLUDED.summary,
			detail = EXCLUDED.detail,
			created_by = EXCLUDED.created_by,
			updated_at = EXCLUDED.updated_at
	`,
		uuid.New(),
		reqID,
		strings.TrimSpace(params.Summary),
		strings.TrimSpace(params.Detail),
		actorID,
		now,
	)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err = tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// CreateProofs ...
func (m *BusinessTripEmployeeModel) CreateProofs(ctx context.Context, reqID, actorID uuid.UUID, params attpayload.BusinessTripProofParams) (attresp.BusinessTrip, error) {
	d := db.GetDB()

	tx, err := d.Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var requesterID uuid.UUID
	var status string
	var kind string

	err = tx.QueryRowContext(ctx, `
		SELECT requester_id, status, kind
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&requesterID, &status, &kind)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}
	if kind != "BUSINESS_TRIP" {
		return attresp.BusinessTrip{}, errors.New("not_found")
	}
	if requesterID != actorID {
		return attresp.BusinessTrip{}, errors.New("forbidden")
	}
	if status != "APPROVED" && status != "COMPLETED" {
		return attresp.BusinessTrip{}, errors.New("invalid_status")
	}

	if len(params.Items) == 0 {
		return attresp.BusinessTrip{}, errors.New("no_items")
	}

	now := time.Now()

	_, err = tx.ExecContext(ctx, `
		DELETE FROM sc_attendance.business_trip_report_evidences
		WHERE request_id = $1
	`, reqID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	inserted := 0

	for _, it := range params.Items {
		url := strings.TrimSpace(it.URL)
		filename := strings.TrimSpace(it.Filename)

		if it.VisitDate.IsZero() || url == "" {
			continue
		}

		_, err = tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.business_trip_report_evidences (
				id,
				request_id,
				visit_date,
				url,
				filename,
				created_at,
				updated_at
			) VALUES (
				$1,
				$2,
				$3,
				$4,
				$5,
				$6,
				$6
			)
		`,
			uuid.New(),
			reqID,
			it.VisitDate,
			url,
			filename,
			now,
		)
		if err != nil {
			return attresp.BusinessTrip{}, err
		}

		inserted++
	}

	if inserted == 0 {
		return attresp.BusinessTrip{}, errors.New("no_items")
	}

	if err = tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}
