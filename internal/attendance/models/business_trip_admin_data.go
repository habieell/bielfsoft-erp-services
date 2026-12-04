package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

// BusinessTripAdminModel ...
type BusinessTripAdminModel struct{}

// NewBusinessTripAdminModel ...
func NewBusinessTripAdminModel() *BusinessTripAdminModel {
	return &BusinessTripAdminModel{}
}

// GetAll ...
func (m BusinessTripAdminModel) GetAll(ctx context.Context, qy attresp.BusinessTripQuery) (items []attresp.BusinessTrip, meta utils.PageMeta, err error) {
	wheres := []string{"r.kind = 'BUSINESS_TRIP'"}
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
		return nil, meta, err
	}

	if qy.Page <= 0 {
		qy.Page = 1
	}
	if qy.PerPage <= 0 {
		qy.PerPage = 10
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page:    qy.Page,
		PerPage: qy.PerPage,
		Sort:    qy.Sort,
		Order:   qy.Order,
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

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	return items, meta, nil
}

// GetOne ...
func (m BusinessTripAdminModel) GetOne(ctx context.Context, id uuid.UUID) (attresp.BusinessTrip, error) {
	q := `
		SELECT
			` + businessTripSelectCols + `
		FROM sc_attendance.requests r
		JOIN sc_user.users u ON u.id = r.requester_id
		WHERE r.id = $1
		  AND r.kind = 'BUSINESS_TRIP'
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
