package models

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
)

// FinanceApproveAdvance ...
func (m *BusinessTripFinanceModel) FinanceApproveAdvance(
	ctx context.Context,
	advanceID, financeID uuid.UUID,
	p attpayload.BusinessTripAdvanceApproveParams,
) (attresp.BusinessTrip, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		reqID      uuid.UUID
		reqStatus  string
		isCanceled bool
		advStatus  string
	)

	if err := tx.QueryRowContext(ctx, `
		SELECT r.id, r.status, r.is_canceled, ta.status
		FROM sc_attendance.business_trip_advances ta
		JOIN sc_attendance.requests r ON r.id = ta.request_id
		WHERE ta.id = $1
		FOR UPDATE OF ta
	`, advanceID).Scan(&reqID, &reqStatus, &isCanceled, &advStatus); err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}

	if isCanceled || reqStatus == "REJECTED" || reqStatus == "CANCELED" {
		return attresp.BusinessTrip{}, errors.New("already_final")
	}

	var blocked bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM sc_attendance.request_approvals
			WHERE request_id = $1
			  AND approver_level IN ('SUPERVISOR','MANAGER','DIRECTOR','HR','OWNER')
			  AND status <> 'APPROVE'
		)
	`, reqID).Scan(&blocked); err != nil {
		return attresp.BusinessTrip{}, err
	}
	if blocked {
		return attresp.BusinessTrip{}, errors.New("not_ready")
	}

	if advStatus != "PENDING" {
		return attresp.BusinessTrip{}, errors.New("already_final")
	}

	type dbItem struct {
		ID     uuid.UUID
		Amount float64
	}
	var dbItems []dbItem

	rows, err := tx.QueryContext(ctx, `
		SELECT id, amount
		FROM sc_attendance.business_trip_advance_items
		WHERE advance_id = $1
		ORDER BY created_at
	`, advanceID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	for rows.Next() {
		var di dbItem
		if err := rows.Scan(&di.ID, &di.Amount); err != nil {
			_ = rows.Close()
			return attresp.BusinessTrip{}, err
		}
		dbItems = append(dbItems, di)
	}
	_ = rows.Close()
	if len(dbItems) == 0 {
		return attresp.BusinessTrip{}, errors.New("no_advance_items")
	}

	itemAmounts := make([]float64, len(p.Items))
	for i, it := range p.Items {
		if it.ApprovedAmount < 0 {
			return attresp.BusinessTrip{}, errors.New("invalid_approved_amount")
		}
		itemAmounts[i] = it.ApprovedAmount
	}

	hasIDMatch := false
	for _, it := range p.Items {
		for _, di := range dbItems {
			if it.ItemID == di.ID {
				hasIDMatch = true
				break
			}
		}
		if hasIDMatch {
			break
		}
	}

	var totalApproved float64

	if hasIDMatch {
		amountByID := make(map[uuid.UUID]float64)
		for i, it := range p.Items {
			amountByID[it.ItemID] = itemAmounts[i]
		}

		for _, di := range dbItems {
			amt, ok := amountByID[di.ID]
			if !ok {
				amt = di.Amount
			}
			if amt < 0 {
				return attresp.BusinessTrip{}, errors.New("invalid_approved_amount")
			}
			totalApproved += amt

			if _, err := tx.ExecContext(ctx, `
				UPDATE sc_attendance.business_trip_advance_items
				SET approved_amount = $2,
				    updated_at = NOW()
				WHERE id = $1
			`, di.ID, amt); err != nil {
				return attresp.BusinessTrip{}, err
			}
		}
	} else {
		for i, di := range dbItems {
			var amt float64
			if i < len(itemAmounts) {
				amt = itemAmounts[i]
			} else {
				amt = di.Amount
			}
			if amt < 0 {
				return attresp.BusinessTrip{}, errors.New("invalid_approved_amount")
			}
			totalApproved += amt

			if _, err := tx.ExecContext(ctx, `
				UPDATE sc_attendance.business_trip_advance_items
				SET approved_amount = $2,
				    updated_at = NOW()
				WHERE id = $1
			`, di.ID, amt); err != nil {
				return attresp.BusinessTrip{}, err
			}
		}
	}

	advUpdRes, err := tx.ExecContext(ctx, `
		UPDATE sc_attendance.business_trip_advances
		SET approved_amount = $2,
		    status = 'APPROVED',
		    approved_by = $3,
		    approved_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1 AND status = 'PENDING'
	`, advanceID, totalApproved, financeID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if n, _ := advUpdRes.RowsAffected(); n != 1 {
		return attresp.BusinessTrip{}, errors.New("already_final")
	}

	if err := mbt.syncRequestStatusAfterApproval(ctx, tx, reqID); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err := tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// FinancePayAdvance ...
func (m *BusinessTripFinanceModel) FinancePayAdvance(
	ctx context.Context,
	advanceID, financeID uuid.UUID,
	p attpayload.BusinessTripFinancePaymentCreateParams,
) (attresp.BusinessTrip, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if len(p.Attachments) == 0 {
		return attresp.BusinessTrip{}, errors.New("attachments_required")
	}

	var (
		reqID          uuid.UUID
		advStatus      string
		approvedAmount sql.NullFloat64
	)
	if err := tx.QueryRowContext(ctx, `
		SELECT request_id, status, approved_amount
		FROM sc_attendance.business_trip_advances
		WHERE id = $1
		FOR UPDATE
	`, advanceID).Scan(&reqID, &advStatus, &approvedAmount); err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("no_cash_advance")
		}
		return attresp.BusinessTrip{}, err
	}
	if advStatus != "APPROVED" {
		return attresp.BusinessTrip{}, errors.New("invalid_status")
	}
	if !approvedAmount.Valid || approvedAmount.Float64 <= 0 {
		return attresp.BusinessTrip{}, errors.New("no_approved_amount")
	}

	method := strings.TrimSpace(p.PaymentMethod)
	if method == "" {
		return attresp.BusinessTrip{}, errors.New("invalid_method")
	}
	cc := strings.TrimSpace(p.CurrencyCode)
	if cc == "" {
		cc = "IDR"
	}
	payTo := strings.ToUpper(strings.TrimSpace(p.PayTo))
	if payTo == "" {
		payTo = "EMPLOYEE"
	}

	if p.PayToMemberID != nil {
		if payTo != "EMPLOYEE" {
			return attresp.BusinessTrip{}, errors.New("invalid_pay_to_member")
		}
		var exists bool
		if err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM sc_attendance.request_members
				WHERE id = $1
				  AND request_id = $2
			)
		`, *p.PayToMemberID, reqID).Scan(&exists); err != nil {
			return attresp.BusinessTrip{}, err
		}
		if !exists {
			return attresp.BusinessTrip{}, errors.New("invalid_pay_to_member")
		}
	}

	amount := p.Amount
	if amount <= 0 {
		amount = approvedAmount.Float64
	}
	if amount != approvedAmount.Float64 {
		return attresp.BusinessTrip{}, errors.New("amount_mismatch_with_approved")
	}

	payDate := p.PaymentDate
	if payDate.IsZero() {
		payDate = time.Now()
	}
	note := strings.TrimSpace(p.Note)
	if note == "" {
		note = "advance payment"
	}

	paymentID := uuid.New()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.business_trip_finance_payments (
			id, request_id, advance_id, expense_id,
			kind, pay_to, amount, currency_code,
			payment_method, payment_date, payment_ref,
			note, created_by, created_at
		)
		VALUES (
			$1, $2, $3, NULL,
			'ADVANCE', $4, $5, $6,
			$7, $8, $9,
			$10, $11, NOW()
		)
	`, paymentID, reqID, advanceID,
		payTo, amount, cc,
		method, payDate, strings.TrimSpace(p.PaymentRef),
		note, financeID,
	); err != nil {
		return attresp.BusinessTrip{}, err
	}

	for _, a := range p.Attachments {
		if strings.TrimSpace(a.URL) == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.business_trip_finance_payment_attachments (
				id, payment_id, url, filename, note, created_at
			)
			VALUES (
				gen_random_uuid(), $1, $2, $3, NULL, NOW()
			)
		`, paymentID, strings.TrimSpace(a.URL), strings.TrimSpace(a.Filename)); err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	updRes, err := tx.ExecContext(ctx, `
		UPDATE sc_attendance.business_trip_advances
		SET status = 'DISBURSED',
		    finance_verified_by = $2,
		    finance_verified_at = NOW(),
		    disbursed_at = $3,
		    payment_method = $4,
		    payment_ref = $5,
		    realization_status = 'PENDING',
		    updated_at = NOW()
		WHERE id = $1 AND status = 'APPROVED'
	`, advanceID, financeID, payDate, method, strings.TrimSpace(p.PaymentRef))
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if n, _ := updRes.RowsAffected(); n != 1 {
		return attresp.BusinessTrip{}, errors.New("invalid_status")
	}

	if err := m.createTripAttendances(ctx, tx, reqID); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err := tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}
	return m.GetOne(ctx, reqID)
}

// FinanceSaveRealization ...
func (m *BusinessTripFinanceModel) FinanceSaveRealization(
	ctx context.Context,
	advanceID, actorID uuid.UUID,
	p attpayload.BusinessTripAdvanceRealizationParams,
) (attresp.BusinessTrip, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if len(p.Attachments) == 0 {
		return attresp.BusinessTrip{}, errors.New("attachments_required")
	}
	if len(p.Items) == 0 {
		return attresp.BusinessTrip{}, errors.New("no_items")
	}

	var (
		reqID             uuid.UUID
		status            string
		currency          string
		amount            float64
		approvedAmount    sql.NullFloat64
		realizationStatus string
	)

	if err := tx.QueryRowContext(ctx, `
		SELECT request_id, status, currency_code, amount, approved_amount, realization_status
		FROM sc_attendance.business_trip_advances
		WHERE id = $1
		FOR UPDATE
	`, advanceID).Scan(&reqID, &status, &currency, &amount, &approvedAmount, &realizationStatus); err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}

	if status != "DISBURSED" && status != "SETTLED" {
		return attresp.BusinessTrip{}, errors.New("invalid_status")
	}
	if realizationStatus == "VERIFIED" {
		return attresp.BusinessTrip{}, errors.New("already_realized")
	}
	if currency == "" {
		currency = "IDR"
	}

	amountByID := make(map[uuid.UUID]float64)
	for _, it := range p.Items {
		if it.RealizedAmount < 0 {
			return attresp.BusinessTrip{}, errors.New("invalid_amount")
		}
		amountByID[it.AdvanceItemID] = it.RealizedAmount
	}

	type dbItem struct {
		ID uuid.UUID
	}
	var dbItems []dbItem

	rows, err := tx.QueryContext(ctx, `
		SELECT id
		FROM sc_attendance.business_trip_advance_items
		WHERE advance_id = $1
		ORDER BY created_at
	`, advanceID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	for rows.Next() {
		var di dbItem
		if err := rows.Scan(&di.ID); err != nil {
			_ = rows.Close()
			return attresp.BusinessTrip{}, err
		}
		dbItems = append(dbItems, di)
	}
	_ = rows.Close()

	if len(dbItems) == 0 {
		return attresp.BusinessTrip{}, errors.New("no_advance_items")
	}

	var totalRealized float64
	for _, di := range dbItems {
		amt, ok := amountByID[di.ID]
		if !ok {
			amt = 0
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE sc_attendance.business_trip_advance_items
			SET realized_amount = $2,
			    updated_at = NOW()
			WHERE id = $1
		`, di.ID, amt); err != nil {
			return attresp.BusinessTrip{}, err
		}
		totalRealized += amt
	}

	receiptURL := ""
	if len(p.Attachments) > 0 {
		receiptURL = strings.TrimSpace(p.Attachments[0].URL)
	}

	var expenseID uuid.UUID
	if err := tx.QueryRowContext(ctx, `
		SELECT id
		FROM sc_attendance.business_trip_expenses
		WHERE request_id = $1
		  AND is_realization = TRUE
		ORDER BY created_at
		LIMIT 1
	`, reqID).Scan(&expenseID); err != nil {
		if err != sql.ErrNoRows {
			return attresp.BusinessTrip{}, err
		}
	}

	note := strings.TrimSpace(p.Note)

	if expenseID == uuid.Nil {
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO sc_attendance.business_trip_expenses (
				id, request_id, expense_category, expense_amount,
				currency_code, payer_type, pay_to, receipt_url, note,
				is_realization, tax_amount, status, created_at, updated_at
			)
			VALUES (
				gen_random_uuid(), $1, 'OTHER', $2,
				$3, 'ADVANCE', 'COMPANY', $4, $5,
				TRUE, 0, 'SUBMITTED', NOW(), NOW()
			)
			RETURNING id
		`, reqID, totalRealized, currency, receiptURL, note).Scan(&expenseID); err != nil {
			return attresp.BusinessTrip{}, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			UPDATE sc_attendance.business_trip_expenses
			SET expense_amount = $2,
			    currency_code = $3,
			    receipt_url = $4,
			    note = $5,
			    updated_at = NOW()
			WHERE id = $1
		`, expenseID, totalRealized, currency, receiptURL, note); err != nil {
			return attresp.BusinessTrip{}, err
		}

		if _, err := tx.ExecContext(ctx, `
			DELETE FROM sc_attendance.business_trip_expense_attachments
			WHERE expense_id = $1
		`, expenseID); err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	for _, a := range p.Attachments {
		if strings.TrimSpace(a.URL) == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.business_trip_expense_attachments (
				id, expense_id, url, filename, note, created_at
			)
			VALUES (
				gen_random_uuid(), $1, $2, $3, NULL, NOW()
			)
		`, expenseID, strings.TrimSpace(a.URL), strings.TrimSpace(a.Filename)); err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	baseAmount := amount
	if approvedAmount.Valid && approvedAmount.Float64 > 0 {
		baseAmount = approvedAmount.Float64
	}

	diffRaw := baseAmount - totalRealized
	var (
		diffAmount float64
		diffDir    string
	)

	switch {
	case diffRaw > 0:
		diffAmount = diffRaw
		diffDir = "EXCESS"
	case diffRaw < 0:
		diffAmount = -diffRaw
		diffDir = "SHORT"
	default:
		diffAmount = 0
		diffDir = "EVEN"
	}

	realRes, err := tx.ExecContext(ctx, `
		UPDATE sc_attendance.business_trip_advances
		SET realized_amount          = $2,
		    difference_amount       = $3,
		    difference_direction    = $4,
		    realization_status      = 'VERIFIED',
		    realization_verified_by = $5,
		    realization_verified_at = NOW(),
		    updated_at              = NOW()
		WHERE id = $1 AND realization_status <> 'VERIFIED'
	`, advanceID, totalRealized, diffAmount, diffDir, actorID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if n, _ := realRes.RowsAffected(); n != 1 {
		return attresp.BusinessTrip{}, errors.New("already_realized")
	}

	if err := tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// FinanceCreatePayment ...
func (m *BusinessTripFinanceModel) FinanceCreatePayment(
	ctx context.Context,
	reqID, actorID uuid.UUID,
	p attpayload.BusinessTripFinancePaymentCreateParams,
) (attresp.BusinessTrip, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	if err := tx.QueryRowContext(ctx, `
		SELECT 1
		FROM sc_attendance.requests
		WHERE id = $1 AND kind = 'BUSINESS_TRIP'
		FOR UPDATE
	`, reqID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}

	cc := strings.TrimSpace(p.CurrencyCode)
	if cc == "" {
		cc = "IDR"
	}
	payTo := strings.ToUpper(strings.TrimSpace(p.PayTo))
	if payTo == "" {
		payTo = "EMPLOYEE"
	}
	kind := strings.ToUpper(strings.TrimSpace(p.Kind))
	if kind == "" {
		kind = "OTHER"
	}

	if p.Amount < 0 {
		return attresp.BusinessTrip{}, errors.New("invalid_amount")
	}

	method := strings.TrimSpace(p.PaymentMethod)
	if method == "" {
		return attresp.BusinessTrip{}, errors.New("invalid_method")
	}
	payDate := p.PaymentDate
	if payDate.IsZero() {
		payDate = time.Now()
	}

	if p.PayToMemberID != nil {
		if payTo != "EMPLOYEE" {
			return attresp.BusinessTrip{}, errors.New("invalid_pay_to_member")
		}
		var mExists bool
		if err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM sc_attendance.request_members
				WHERE id = $1
				  AND request_id = $2
			)
		`, *p.PayToMemberID, reqID).Scan(&mExists); err != nil {
			return attresp.BusinessTrip{}, err
		}
		if !mExists {
			return attresp.BusinessTrip{}, errors.New("invalid_pay_to_member")
		}
	}

	var reimbID uuid.UUID
	if kind == "REIMBURSEMENT" {
		var status string
		var approvedAmount sql.NullFloat64
		var paidAt sql.NullTime

		err = tx.QueryRowContext(ctx, `
			SELECT id, status, approved_amount, paid_at
			FROM sc_attendance.business_trip_reimbursements
			WHERE request_id = $1
			FOR UPDATE
		`, reqID).Scan(&reimbID, &status, &approvedAmount, &paidAt)
		if err != nil {
			if err == sql.ErrNoRows {
				return attresp.BusinessTrip{}, errors.New("reimb_not_found")
			}
			return attresp.BusinessTrip{}, err
		}

		if paidAt.Valid || strings.EqualFold(status, "PAID") {
			return attresp.BusinessTrip{}, errors.New("reimb_already_paid")
		}
		if !strings.EqualFold(status, "APPROVED") {
			return attresp.BusinessTrip{}, errors.New("reimb_not_approved")
		}
		if !approvedAmount.Valid || approvedAmount.Float64 <= 0 {
			return attresp.BusinessTrip{}, errors.New("reimb_invalid_amount")
		}

		amount := p.Amount
		if amount <= 0 {
			amount = approvedAmount.Float64
		}
		if amount != approvedAmount.Float64 {
			return attresp.BusinessTrip{}, errors.New("reimb_amount_mismatch")
		}

		p.Amount = amount
		payTo = "EMPLOYEE"
	}

	var lockedAdvanceStatus string
	if p.AdvanceID != nil {
		var (
			advStatus sql.NullString
			realStat  sql.NullString
			diffDir   sql.NullString
			diffAmt   sql.NullFloat64
		)
		if err := tx.QueryRowContext(ctx, `
			SELECT status, realization_status, difference_direction, difference_amount
			FROM sc_attendance.business_trip_advances
			WHERE id = $1
			FOR UPDATE
		`, *p.AdvanceID).Scan(&advStatus, &realStat, &diffDir, &diffAmt); err != nil {
			if err == sql.ErrNoRows {
				return attresp.BusinessTrip{}, errors.New("not_found")
			}
			return attresp.BusinessTrip{}, err
		}
		lockedAdvanceStatus = strings.ToUpper(strings.TrimSpace(advStatus.String))

		switch kind {
		case "ADVANCE":
			if lockedAdvanceStatus != "APPROVED" {
				return attresp.BusinessTrip{}, errors.New("invalid_status")
			}
		case "SETTLEMENT_RETURN":
			if lockedAdvanceStatus != "DISBURSED" {
				return attresp.BusinessTrip{}, errors.New("invalid_status")
			}
			if !realStat.Valid || !strings.EqualFold(realStat.String, "VERIFIED") {
				return attresp.BusinessTrip{}, errors.New("realization_not_verified")
			}
			if !diffAmt.Valid || diffAmt.Float64 <= 0 {
				return attresp.BusinessTrip{}, errors.New("invalid_amount")
			}
			if diffDir.Valid && strings.EqualFold(diffDir.String, "EXCESS") && payTo != "COMPANY" {
				return attresp.BusinessTrip{}, errors.New("invalid_pay_to_member")
			}
			if diffDir.Valid && strings.EqualFold(diffDir.String, "SHORT") && payTo != "EMPLOYEE" {
				return attresp.BusinessTrip{}, errors.New("invalid_pay_to_member")
			}
		case "REIMBURSEMENT":
			if lockedAdvanceStatus == "SETTLED" {
				return attresp.BusinessTrip{}, errors.New("invalid_status")
			}
		}
	}

	paymentID := uuid.New()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.business_trip_finance_payments (
			id, request_id, advance_id, expense_id,
			kind, pay_to, amount, currency_code,
			payment_method, payment_date, payment_ref,
			note, created_by, created_at
		)
		VALUES (
			$1,$2,$3,$4,
			$5,$6,$7,$8,
			$9,$10,$11,
			$12,$13,NOW()
		)
	`, paymentID,
		reqID,
		p.AdvanceID,
		p.ExpenseID,
		kind,
		payTo,
		p.Amount,
		cc,
		method,
		payDate,
		strings.TrimSpace(p.PaymentRef),
		strings.TrimSpace(p.Note),
		actorID,
	)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	for _, a := range p.Attachments {
		if strings.TrimSpace(a.URL) == "" {
			continue
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.business_trip_finance_payment_attachments (
				id, payment_id, url, filename, note, created_at
			)
			VALUES (
				gen_random_uuid(), $1, $2, $3, NULL, NOW()
			)
		`, paymentID, strings.TrimSpace(a.URL), strings.TrimSpace(a.Filename))
		if err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	if p.ExpenseID != nil {
		_, err = tx.ExecContext(ctx, `
			UPDATE sc_attendance.business_trip_expenses
			SET status = 'PAID',
			    paid_at = NOW(),
			    paid_by = $2,
			    payment_method = $3,
			    payment_ref = $4,
			    updated_at = NOW()
			WHERE id = $1
		`, *p.ExpenseID, actorID, method, strings.TrimSpace(p.PaymentRef))
		if err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	if p.AdvanceID != nil {
		var newStatus string
		switch kind {
		case "ADVANCE":
			newStatus = "DISBURSED"
		case "REIMBURSEMENT", "SETTLEMENT_RETURN":
			newStatus = "SETTLED"
		}
		if newStatus != "" {
			advRes, err := tx.ExecContext(ctx, `
				UPDATE sc_attendance.business_trip_advances
				SET status = $2,
				    finance_verified_by = $3,
				    finance_verified_at = NOW(),
				    realization_status = CASE
				        WHEN $2 = 'DISBURSED' THEN 'PENDING'
				        ELSE realization_status
				    END,
				    updated_at = NOW()
				WHERE id = $1 AND status = $4
			`, *p.AdvanceID, newStatus, actorID, lockedAdvanceStatus)
			if err != nil {
				return attresp.BusinessTrip{}, err
			}
			if n, _ := advRes.RowsAffected(); n != 1 {
				return attresp.BusinessTrip{}, errors.New("invalid_status")
			}
		}
	}

	if reimbID != uuid.Nil {
		reimbRes, err := tx.ExecContext(ctx, `
			UPDATE sc_attendance.business_trip_reimbursements
			SET status     = 'PAID',
			    paid_at    = NOW(),
			    updated_at = NOW()
			WHERE id = $1 AND status = 'APPROVED' AND paid_at IS NULL
		`, reimbID)
		if err != nil {
			return attresp.BusinessTrip{}, err
		}
		if n, _ := reimbRes.RowsAffected(); n != 1 {
			return attresp.BusinessTrip{}, errors.New("reimb_already_paid")
		}
	}

	if err := tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}
	return m.GetOne(ctx, reqID)
}

// FinanceApproveReimbursement ...
func (m *BusinessTripFinanceModel) FinanceApproveReimbursement(
	ctx context.Context,
	reimbID, financeID uuid.UUID,
	p attpayload.BusinessTripReimbursementApproveParams,
) (attresp.BusinessTrip, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		reqID  uuid.UUID
		kind   string
		status string
	)

	err = tx.QueryRowContext(ctx, `
        SELECT r.id, r.kind, br.status
        FROM sc_attendance.business_trip_reimbursements br
        JOIN sc_attendance.requests r ON r.id = br.request_id
        WHERE br.id = $1
        FOR UPDATE OF br
    `, reimbID).Scan(&reqID, &kind, &status)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}

	if kind != "BUSINESS_TRIP" {
		return attresp.BusinessTrip{}, errors.New("not_found")
	}
	if status != "PENDING" {
		return attresp.BusinessTrip{}, errors.New("invalid_status")
	}

	if len(p.Items) == 0 {
		return attresp.BusinessTrip{}, errors.New("no_items")
	}

	for _, it := range p.Items {
		if it.ApprovedAmount < 0 {
			return attresp.BusinessTrip{}, errors.New("invalid_amount")
		}

		res, err := tx.ExecContext(ctx, `
            UPDATE sc_attendance.business_trip_reimbursement_items
            SET approved_amount = $3,
                updated_at      = NOW()
            WHERE id               = $1
              AND reimbursement_id = $2
        `, it.ExpenseID, reimbID, it.ApprovedAmount)
		if err != nil {
			return attresp.BusinessTrip{}, err
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return attresp.BusinessTrip{}, errors.New("invalid_expense")
		}
	}

	reimbUpdRes, err := tx.ExecContext(ctx, `
        UPDATE sc_attendance.business_trip_reimbursements br
        SET approved_amount = (
                SELECT COALESCE(SUM(approved_amount), 0)
                FROM sc_attendance.business_trip_reimbursement_items
                WHERE reimbursement_id = br.id
            ),
            status              = 'APPROVED',
            approved_by         = $2,
            approved_at         = NOW(),
            updated_at          = NOW()
        WHERE br.id = $1 AND br.status = 'PENDING'
    `, reimbID, financeID)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if n, _ := reimbUpdRes.RowsAffected(); n != 1 {
		return attresp.BusinessTrip{}, errors.New("invalid_status")
	}

	if err := tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// FinancePayRealization ...
func (m *BusinessTripFinanceModel) FinancePayRealization(
	ctx context.Context,
	advanceID, actorID uuid.UUID,
	p attpayload.BusinessTripFinancePaymentCreateParams,
) (attresp.BusinessTrip, error) {
	var (
		reqID             uuid.UUID
		status            string
		realizationStatus string
		diffAmount        float64
		diffDir           string
		currency          sql.NullString
	)

	if err := db.GetDB().Db.QueryRowContext(ctx, `
		SELECT request_id, status, realization_status, difference_amount, difference_direction, currency_code
		FROM sc_attendance.business_trip_advances
		WHERE id = $1
		LIMIT 1
	`, advanceID).Scan(&reqID, &status, &realizationStatus, &diffAmount, &diffDir, &currency); err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}

	if status != "DISBURSED" {
		return attresp.BusinessTrip{}, errors.New("invalid_status")
	}
	if realizationStatus != "VERIFIED" {
		return attresp.BusinessTrip{}, errors.New("realization_not_verified")
	}
	if diffAmount <= 0 || diffDir == "EVEN" {
		return attresp.BusinessTrip{}, errors.New("no_difference")
	}

	kind := strings.ToUpper(strings.TrimSpace(p.Kind))
	payTo := strings.ToUpper(strings.TrimSpace(p.PayTo))

	switch diffDir {
	case "SHORT":
		if kind == "" {
			kind = "REIMBURSEMENT"
		}
		if payTo == "" {
			payTo = "EMPLOYEE"
		}
	case "EXCESS":
		if kind == "" {
			kind = "SETTLEMENT_RETURN"
		}
		if payTo == "" {
			payTo = "COMPANY"
		}
	default:
		return attresp.BusinessTrip{}, errors.New("no_difference")
	}

	amount := p.Amount
	if amount <= 0 {
		amount = diffAmount
	}
	if amount != diffAmount {
		return attresp.BusinessTrip{}, errors.New("amount_mismatch_with_difference")
	}

	cc := strings.TrimSpace(p.CurrencyCode)
	if cc == "" {
		if currency.Valid && strings.TrimSpace(currency.String) != "" {
			cc = strings.TrimSpace(currency.String)
		} else {
			cc = "IDR"
		}
	}

	p.RequestID = reqID
	p.ActorID = actorID
	p.Kind = kind
	p.PayTo = payTo
	p.Amount = amount
	p.CurrencyCode = cc
	p.AdvanceID = &advanceID

	return m.FinanceCreatePayment(ctx, reqID, actorID, p)
}

// ParseFinanceAmount ...
func ParseFinanceAmount(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, errors.New("empty_amount")
	}
	amount, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, err
	}
	if amount < 0 {
		return 0, errors.New("invalid_amount")
	}
	return amount, nil
}

// createTripAttendances ...
func (m *BusinessTripFinanceModel) createTripAttendances(
	ctx context.Context,
	tx *sql.Tx,
	reqID uuid.UUID,
) error {
	var needsCashAdvance sql.NullBool
	if err := tx.QueryRowContext(ctx, `
		SELECT d.needs_cash_advance
		FROM sc_attendance.business_trip_details d
		WHERE d.request_id = $1
		LIMIT 1
	`, reqID).Scan(&needsCashAdvance); err != nil {
		if err != sql.ErrNoRows {
			return err
		}
	}

	if needsCashAdvance.Valid && needsCashAdvance.Bool {
		var hasDisbursed bool
		if err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM sc_attendance.business_trip_advances
				WHERE request_id = $1
				  AND status = 'DISBURSED'
			)
		`, reqID).Scan(&hasDisbursed); err != nil {
			return err
		}
		if !hasDisbursed {
			return nil
		}
	}

	var startDate, endDate time.Time
	if err := tx.QueryRowContext(ctx, `
		SELECT start_date, end_date
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&startDate, &endDate); err != nil {
		return err
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT user_id
		FROM sc_attendance.request_members
		WHERE request_id = $1
	`, reqID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	var userIDs []uuid.UUID
	for rows.Next() {
		var uid uuid.UUID
		if err := rows.Scan(&uid); err != nil {
			return err
		}
		userIDs = append(userIDs, uid)
	}
	if len(userIDs) == 0 {
		return nil
	}

	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		for _, uid := range userIDs {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO sc_attendance.attendances (
					id, user_id, date, session_no, day_status, request_id, created_at, updated_at
				)
				VALUES (
					gen_random_uuid(), $1, $2, 1, 'ON_TRIP', $3, NOW(), NOW()
				)
				ON CONFLICT (user_id, date, session_no) DO NOTHING
			`, uid, d, reqID); err != nil {
				return err
			}
		}
	}

	return nil
}
