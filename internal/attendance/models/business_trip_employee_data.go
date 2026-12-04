package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

// BusinessTripEmployeeModel ...
type BusinessTripEmployeeModel struct {
	cache utils.Cache
}

// NewBusinessTripEmployeeModel ...
func NewBusinessTripEmployeeModel(cache utils.Cache) *BusinessTripEmployeeModel {
	return &BusinessTripEmployeeModel{cache: cache}
}

// GetAll ...
func (m BusinessTripEmployeeModel) GetAll(ctx context.Context, qy attresp.BusinessTripEmployeeQuery) (items []attresp.BusinessTrip, meta utils.PageMeta, err error) {
	items = make([]attresp.BusinessTrip, 0)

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
		return items, meta, err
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
	JOIN sc_user.users u ON u.id = r.requester_id
	` + ws + `
	ORDER BY ` + col + ` ` + dir + `
	LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	var got []attresp.BusinessTrip
	if _, err = db.GetDB().Select(&got, sqlList, args...); err != nil {
		return items, meta, err
	}
	if got != nil {
		items = got
	}

	return items, meta, nil
}

// GetOne ...
func (m BusinessTripEmployeeModel) GetOne(ctx context.Context, id uuid.UUID) (attresp.BusinessTrip, error) {
	q := `
	SELECT
		` + businessTripSelectCols + `
	FROM sc_attendance.requests r
	WHERE r.id = $1 AND r.kind = 'BUSINESS_TRIP'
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

// GetExpensesByRequest ...
func (m BusinessTripEmployeeModel) GetExpensesByRequest(ctx context.Context, reqID, userID uuid.UUID) ([]attresp.BusinessTripExpense, error) {
	d := db.GetDB()

	var (
		requesterID uuid.UUID
		kind        string
	)

	err := d.Db.QueryRowContext(ctx, `
		SELECT requester_id, kind
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&requesterID, &kind)
	if err != nil {
		if err == sql.ErrNoRows {
			return []attresp.BusinessTripExpense{}, sql.ErrNoRows
		}
		return nil, err
	}
	if kind != "BUSINESS_TRIP" || requesterID != userID {
		return []attresp.BusinessTripExpense{}, sql.ErrNoRows
	}

	items := make([]attresp.BusinessTripExpense, 0)
	var got []attresp.BusinessTripExpense
	_, err = d.Select(&got, `
		SELECT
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
		FROM sc_attendance.business_trip_expenses
		WHERE request_id = $1
		ORDER BY created_at
	`, reqID)
	if err != nil {
		return nil, err
	}
	if got != nil {
		items = got
	}

	return items, nil
}

// GetReimbursementsByRequestWithTrip ...
func (m BusinessTripEmployeeModel) GetReimbursementsByRequestWithTrip(ctx context.Context, reqID, actorID uuid.UUID) ([]attresp.BusinessTripReimbursementWithTrip, error) {
	d := db.GetDB()

	var (
		requesterID uuid.UUID
		kind        string
	)

	err := d.Db.QueryRowContext(ctx, `
		SELECT requester_id, kind
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&requesterID, &kind)
	if err != nil {
		if err == sql.ErrNoRows {
			return []attresp.BusinessTripReimbursementWithTrip{}, sql.ErrNoRows
		}
		return nil, err
	}
	if kind != "BUSINESS_TRIP" || requesterID != actorID {
		return []attresp.BusinessTripReimbursementWithTrip{}, sql.ErrNoRows
	}

	trip, err := m.GetOne(ctx, reqID)
	if err != nil {
		if err == sql.ErrNoRows {
			return []attresp.BusinessTripReimbursementWithTrip{}, sql.ErrNoRows
		}
		return nil, err
	}

	rows, err := d.Db.QueryContext(ctx, `
		SELECT id
		FROM sc_attendance.business_trip_reimbursements
		WHERE request_id = $1
		ORDER BY created_at DESC
	`, reqID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]attresp.BusinessTripReimbursementWithTrip, 0)
	for rows.Next() {
		var reimbID uuid.UUID
		if err := rows.Scan(&reimbID); err != nil {
			return nil, err
		}

		reimb, err := m.getReimbursementByIDForActor(ctx, reimbID, actorID)
		if err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			return nil, err
		}

		items = append(items, attresp.BusinessTripReimbursementWithTrip{
			BusinessTripReimbursement: reimb,
			Trip:                      trip,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

// GetMyReimbursementsWithTrip ...
func (m BusinessTripEmployeeModel) GetMyReimbursementsWithTrip(ctx context.Context, actorID uuid.UUID, q attresp.BusinessTripReimbursementQuery) (items []attresp.BusinessTripReimbursementWithTrip, meta utils.PageMeta, err error) {
	d := db.GetDB()
	items = make([]attresp.BusinessTripReimbursementWithTrip, 0)

	var total int64
	if err = d.Db.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM sc_attendance.business_trip_reimbursements br
		WHERE br.requested_by = $1
	`, actorID).Scan(&total); err != nil {
		return items, meta, err
	}

	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PerPage <= 0 {
		q.PerPage = 10
	}

	sortCols := map[string]string{
		"created_at": "br.created_at",
		"updated_at": "br.updated_at",
		"total":      "br.total_amount",
		"status":     "br.status",
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})

	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortCols, "br.created_at")

	rows, err := d.Db.QueryContext(ctx, `
		SELECT br.id
		FROM sc_attendance.business_trip_reimbursements br
		WHERE br.requested_by = $1
		ORDER BY `+col+` `+dir+`
		LIMIT `+fmt.Sprint(limit)+` OFFSET `+fmt.Sprint(offset), actorID)
	if err != nil {
		return items, meta, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var reimbID uuid.UUID
		if err := rows.Scan(&reimbID); err != nil {
			return items, meta, err
		}

		item, err := m.getReimbursementWithTripByIDForActor(ctx, reimbID, actorID)
		if err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			return items, meta, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return items, meta, err
	}

	return items, meta, nil
}

// GetReimbursementWithTripByID ...
func (m BusinessTripEmployeeModel) GetReimbursementWithTripByID(ctx context.Context, reimbID, actorID uuid.UUID) (attresp.BusinessTripReimbursementWithTrip, error) {
	return m.getReimbursementWithTripByIDForActor(ctx, reimbID, actorID)
}

// getReimbursementWithTripByIDForActor ...
func (m BusinessTripEmployeeModel) getReimbursementWithTripByIDForActor(ctx context.Context, reimbID, actorID uuid.UUID) (attresp.BusinessTripReimbursementWithTrip, error) {
	reimb, err := m.getReimbursementByIDForActor(ctx, reimbID, actorID)
	if err != nil {
		return attresp.BusinessTripReimbursementWithTrip{}, err
	}

	trip, err := m.GetTripByReimbursementID(ctx, reimbID, actorID)
	if err != nil {
		return attresp.BusinessTripReimbursementWithTrip{}, err
	}

	return attresp.BusinessTripReimbursementWithTrip{
		BusinessTripReimbursement: reimb,
		Trip:                      trip,
	}, nil
}

// GetReimbursementsByRequest ...
func (m BusinessTripEmployeeModel) GetReimbursementsByRequest(ctx context.Context, reqID, actorID uuid.UUID) ([]attresp.BusinessTripReimbursement, error) {
	d := db.GetDB()

	var (
		requesterID uuid.UUID
		kind        string
	)

	err := d.Db.QueryRowContext(ctx, `
		SELECT requester_id, kind
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&requesterID, &kind)
	if err != nil {
		if err == sql.ErrNoRows {
			return []attresp.BusinessTripReimbursement{}, sql.ErrNoRows
		}
		return nil, err
	}
	if kind != "BUSINESS_TRIP" || requesterID != actorID {
		return []attresp.BusinessTripReimbursement{}, sql.ErrNoRows
	}

	var reimbID uuid.UUID
	err = d.Db.QueryRowContext(ctx, `
		SELECT id
		FROM sc_attendance.business_trip_reimbursements
		WHERE request_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, reqID).Scan(&reimbID)
	if err != nil {
		if err == sql.ErrNoRows {
			return []attresp.BusinessTripReimbursement{}, nil
		}
		return nil, err
	}

	reimb, err := m.getReimbursementByIDForActor(ctx, reimbID, actorID)
	if err != nil {
		if err == sql.ErrNoRows {
			return []attresp.BusinessTripReimbursement{}, nil
		}
		return nil, err
	}

	return []attresp.BusinessTripReimbursement{reimb}, nil
}

// GetMyReimbursements ...
func (m BusinessTripEmployeeModel) GetMyReimbursements(ctx context.Context, actorID uuid.UUID, q attresp.BusinessTripReimbursementQuery) (items []attresp.BusinessTripReimbursement, meta utils.PageMeta, err error) {
	d := db.GetDB()
	items = make([]attresp.BusinessTripReimbursement, 0)

	var total int64
	if err = d.Db.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM sc_attendance.business_trip_reimbursements br
		WHERE br.requested_by = $1
	`, actorID).Scan(&total); err != nil {
		return items, meta, err
	}

	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PerPage <= 0 {
		q.PerPage = 10
	}

	sortCols := map[string]string{
		"created_at": "br.created_at",
		"updated_at": "br.updated_at",
		"total":      "br.total_amount",
		"status":     "br.status",
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})

	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortCols, "br.created_at")

	rows, err := d.Db.QueryContext(ctx, `
		SELECT br.id
		FROM sc_attendance.business_trip_reimbursements br
		WHERE br.requested_by = $1
		ORDER BY `+col+` `+dir+`
		LIMIT `+fmt.Sprint(limit)+` OFFSET `+fmt.Sprint(offset), actorID)
	if err != nil {
		return items, meta, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var reimbID uuid.UUID
		if err := rows.Scan(&reimbID); err != nil {
			return items, meta, err
		}

		reimb, err := m.getReimbursementByIDForActor(ctx, reimbID, actorID)
		if err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			return items, meta, err
		}

		items = append(items, reimb)
	}

	if err := rows.Err(); err != nil {
		return items, meta, err
	}

	return items, meta, nil
}

// GetReimbursementByID ...
func (m BusinessTripEmployeeModel) GetReimbursementByID(ctx context.Context, reimbID, actorID uuid.UUID) (attresp.BusinessTripReimbursement, error) {
	return m.getReimbursementByIDForActor(ctx, reimbID, actorID)
}

// GetTripByReimbursementID ...
func (m BusinessTripEmployeeModel) GetTripByReimbursementID(ctx context.Context, reimbID, actorID uuid.UUID) (attresp.BusinessTrip, error) {
	d := db.GetDB()

	q := `
		SELECT
			` + businessTripSelectCols + `
		FROM sc_attendance.business_trip_reimbursements br
		JOIN sc_attendance.requests r ON r.id = br.request_id
		WHERE br.id = $1
		  AND br.requested_by = $2
		  AND r.kind = 'BUSINESS_TRIP'
		LIMIT 1
	`

	var list []attresp.BusinessTrip
	if _, err := d.Select(&list, q, reimbID, actorID); err != nil {
		return attresp.BusinessTrip{}, err
	}
	if len(list) == 0 {
		return attresp.BusinessTrip{}, sql.ErrNoRows
	}

	return list[0], nil
}

// getReimbursementByIDForActor ...
func (m BusinessTripEmployeeModel) getReimbursementByIDForActor(ctx context.Context, reimbID, actorID uuid.UUID) (attresp.BusinessTripReimbursement, error) {
	d := db.GetDB()

	var (
		id            uuid.UUID
		requestID     uuid.UUID
		totalAmount   float64
		approvedTotal sql.NullFloat64
		currencyCode  string
		requestedBy   uuid.UUID

		payTo     sql.NullString
		status    sql.NullString
		note      sql.NullString
		createdAt time.Time
		updatedAt time.Time
	)

	err := d.Db.QueryRowContext(ctx, `
		SELECT
			id,
			request_id,
			total_amount,
			approved_amount,
			currency_code,
			requested_by,
			pay_to,
			status,
			note,
			created_at,
			updated_at
		FROM sc_attendance.business_trip_reimbursements
		WHERE id = $1
		LIMIT 1
	`, reimbID).Scan(
		&id,
		&requestID,
		&totalAmount,
		&approvedTotal,
		&currencyCode,
		&requestedBy,
		&payTo,
		&status,
		&note,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTripReimbursement{}, sql.ErrNoRows
		}
		return attresp.BusinessTripReimbursement{}, err
	}

	if requestedBy != actorID {
		return attresp.BusinessTripReimbursement{}, sql.ErrNoRows
	}

	rows, err := d.Db.QueryContext(ctx, `
		SELECT
			id,
			label,
			amount,
			approved_amount,
			created_at,
			updated_at
		FROM sc_attendance.business_trip_reimbursement_items
		WHERE reimbursement_id = $1
		ORDER BY created_at
	`, reimbID)
	if err != nil {
		return attresp.BusinessTripReimbursement{}, err
	}
	defer func() { _ = rows.Close() }()

	reimbItems := make([]attresp.BusinessTripReimbursementItem, 0)
	for rows.Next() {
		var (
			itemID      uuid.UUID
			label       string
			amount      float64
			approvedAmt sql.NullFloat64
			itemCreated time.Time
			itemUpdated time.Time
		)

		if err := rows.Scan(&itemID, &label, &amount, &approvedAmt, &itemCreated, &itemUpdated); err != nil {
			return attresp.BusinessTripReimbursement{}, err
		}

		var approvedPtr *float64
		if approvedAmt.Valid {
			v := approvedAmt.Float64
			approvedPtr = &v
		}

		reimbItems = append(reimbItems, attresp.BusinessTripReimbursementItem{
			ExpenseID:      itemID,
			Amount:         amount,
			ApprovedAmount: approvedPtr,
			CurrencyCode:   currencyCode,
			Note:           label,
			ReceiptURL:     "",
			Status:         "SUBMITTED",
			CreatedAt:      itemCreated,
			UpdatedAt:      itemUpdated,
		})
	}

	if err := rows.Err(); err != nil {
		return attresp.BusinessTripReimbursement{}, err
	}

	var approvedPtr *float64
	if approvedTotal.Valid {
		v := approvedTotal.Float64
		approvedPtr = &v
	}

	payToStr := ""
	if payTo.Valid {
		payToStr = strings.TrimSpace(payTo.String)
	}

	statusStr := "SUBMITTED"
	if status.Valid && strings.TrimSpace(status.String) != "" {
		statusStr = strings.TrimSpace(status.String)
	}

	var notePtr *string
	if note.Valid {
		s := strings.TrimSpace(note.String)
		if s != "" {
			notePtr = &s
		}
	}

	attachments := make([]attresp.BusinessTripReimbursementAttachment, 0)
	attRows, err := d.Db.QueryContext(ctx, `
		SELECT
			id,
			reimbursement_id,
			url,
			filename,
			note,
			created_at
		FROM sc_attendance.business_trip_reimbursement_attachments
		WHERE reimbursement_id = $1
		ORDER BY created_at
	`, reimbID)
	if err != nil {
		return attresp.BusinessTripReimbursement{}, err
	}
	defer func() { _ = attRows.Close() }()

	for attRows.Next() {
		var (
			attID      uuid.UUID
			rid        uuid.UUID
			url        string
			filename   string
			noteStr    sql.NullString
			attCreated time.Time
		)

		if err := attRows.Scan(&attID, &rid, &url, &filename, &noteStr, &attCreated); err != nil {
			return attresp.BusinessTripReimbursement{}, err
		}

		var notePtr2 *string
		if noteStr.Valid {
			s := strings.TrimSpace(noteStr.String)
			if s != "" {
				notePtr2 = &s
			}
		}

		attachments = append(attachments, attresp.BusinessTripReimbursementAttachment{
			ID:              attID,
			ReimbursementID: rid,
			URL:             url,
			Filename:        filename,
			Note:            notePtr2,
			CreatedAt:       attCreated,
		})
	}

	if err := attRows.Err(); err != nil {
		return attresp.BusinessTripReimbursement{}, err
	}

	return attresp.BusinessTripReimbursement{
		ID:             id,
		RequestID:      requestID,
		RequestedBy:    requestedBy,
		TotalAmount:    totalAmount,
		ApprovedAmount: approvedPtr,
		CurrencyCode:   currencyCode,
		PayTo:          payToStr,
		Status:         statusStr,
		Note:           notePtr,
		Items:          reimbItems,
		Attachments:    attachments,
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	}, nil
}
