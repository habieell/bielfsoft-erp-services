package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

// BusinessTripFinanceModel ...
type BusinessTripFinanceModel struct {
	cache utils.Cache
}

// NewBusinessTripFinanceModel ...
func NewBusinessTripFinanceModel(cache utils.Cache) *BusinessTripFinanceModel {
	return &BusinessTripFinanceModel{cache: cache}
}

// GetFinancePending ...
func (m BusinessTripFinanceModel) GetFinancePending(
	ctx context.Context,
	q attpayload.BusinessTripFinanceRequestQuery,
) (items []attresp.BusinessTrip, meta utils.PageMeta, err error) {
	wheres := []string{
		"r.kind = 'BUSINESS_TRIP'",
		"r.is_canceled = FALSE",
		"d.needs_cash_advance = TRUE",
		"EXISTS (SELECT 1 FROM sc_attendance.business_trip_advances ta WHERE ta.request_id = r.id AND ta.status = 'PENDING')",
		"NOT EXISTS ( " +
			"SELECT 1 FROM sc_attendance.request_approvals ra " +
			"WHERE ra.request_id = r.id " +
			"  AND ra.approver_level IN ('SUPERVISOR','MANAGER','DIRECTOR','HR','OWNER') " +
			"  AND ra.status <> 'APPROVE'" +
			")",
	}

	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR r.note ILIKE $%d)",
			len(args)+1, len(args)+2, len(args)+3, len(args)+4),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}

	if s := strings.TrimSpace(q.Status); s != "" {
		add(fmt.Sprintf("r.status = $%d", len(args)+1), strings.ToUpper(s))
	}

	if q.FromDate != nil {
		add(fmt.Sprintf("r.start_date >= $%d", len(args)+1), *q.FromDate)
	}
	if q.ToDate != nil {
		add(fmt.Sprintf("r.end_date <= $%d", len(args)+1), *q.ToDate)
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
		JOIN sc_attendance.business_trip_details d ON d.request_id = r.id
	` + ws
	if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
		return nil, meta, err
	}

	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortBusinessTripCols, "r.created_at")

	sqlList := `
	SELECT
		` + businessTripSelectCols + `
	FROM sc_attendance.requests r
	JOIN sc_user.users u ON u.id = r.requester_id
	JOIN sc_attendance.business_trip_details d ON d.request_id = r.id
	` + ws + `
	ORDER BY ` + col + ` ` + dir + `
	LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}
	return items, meta, nil
}

// GetFinancePaymentQueue ...
func (m BusinessTripFinanceModel) GetFinancePaymentQueue(
	ctx context.Context,
	q attresp.BusinessTripFinancePaymentQueueQuery,
) (items []attresp.BusinessTrip, meta utils.PageMeta, err error) {
	wheres := []string{
		"r.kind = 'BUSINESS_TRIP'",
		"r.is_canceled = FALSE",
		"d.needs_cash_advance = TRUE",
		"EXISTS (" +
			"  SELECT 1 FROM sc_attendance.business_trip_advances ta " +
			"  WHERE ta.request_id = r.id " +
			"    AND ta.status = 'APPROVED'" +
			")",
	}

	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR r.note ILIKE $%d)",
			len(args)+1, len(args)+2, len(args)+3, len(args)+4),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}

	if q.FromDate != nil {
		add(fmt.Sprintf("r.start_date >= $%d", len(args)+1), *q.FromDate)
	}
	if q.ToDate != nil {
		add(fmt.Sprintf("r.end_date <= $%d", len(args)+1), *q.ToDate)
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
		JOIN sc_attendance.business_trip_details d ON d.request_id = r.id
	` + ws

	if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
		return nil, meta, err
	}

	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortBusinessTripCols, "r.created_at")

	sqlList := `
		SELECT
			` + businessTripSelectCols + `
		FROM sc_attendance.requests r
		JOIN sc_user.users u ON u.id = r.requester_id
		JOIN sc_attendance.business_trip_details d ON d.request_id = r.id
	` + ws + `
		ORDER BY ` + col + ` ` + dir + `
		LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}
	return items, meta, nil
}

// GetFinanceRealizationQueue ...
func (m BusinessTripFinanceModel) GetFinanceRealizationQueue(
	ctx context.Context,
	q attpayload.BusinessTripFinanceRequestQuery,
) (items []attresp.BusinessTrip, meta utils.PageMeta, err error) {
	wheres := []string{
		"r.kind = 'BUSINESS_TRIP'",
		"r.is_canceled = FALSE",
		"d.needs_cash_advance = TRUE",
		"EXISTS (" +
			"  SELECT 1 FROM sc_attendance.business_trip_advances ta " +
			"  WHERE ta.request_id = r.id " +
			"    AND ta.status IN ('DISBURSED','SETTLED') " +
			"    AND ta.realization_status = 'PENDING'" +
			")",
	}

	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR r.note ILIKE $%d)",
			len(args)+1, len(args)+2, len(args)+3, len(args)+4),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}

	if q.FromDate != nil {
		add(fmt.Sprintf("r.start_date >= $%d", len(args)+1), *q.FromDate)
	}
	if q.ToDate != nil {
		add(fmt.Sprintf("r.end_date <= $%d", len(args)+1), *q.ToDate)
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
		JOIN sc_attendance.business_trip_details d ON d.request_id = r.id
	` + ws

	if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
		return nil, meta, err
	}

	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortBusinessTripCols, "r.created_at")

	sqlList := `
		WITH bt AS (
			SELECT r.id
			FROM sc_attendance.requests r
			JOIN sc_user.users u ON u.id = r.requester_id
			JOIN sc_attendance.business_trip_details d ON d.request_id = r.id
		` + ws + `
			ORDER BY ` + col + ` ` + dir + `
			LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset) + `
		)
		SELECT
			` + businessTripSelectCols + `
		FROM sc_attendance.requests r
		JOIN bt ON bt.id = r.id
		JOIN sc_user.users u ON u.id = r.requester_id
		JOIN sc_attendance.business_trip_details d ON d.request_id = r.id
		ORDER BY ` + col + ` ` + dir

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}
	return items, meta, nil
}

// GetFinanceRealizationPaymentQueue ...
func (m BusinessTripFinanceModel) GetFinanceRealizationPaymentQueue(
	ctx context.Context,
	q attresp.BusinessTripFinancePaymentQueueQuery,
) (items []attresp.BusinessTrip, meta utils.PageMeta, err error) {
	wheres := []string{
		"r.kind = 'BUSINESS_TRIP'",
		"r.is_canceled = FALSE",
		"d.needs_cash_advance = TRUE",
		"EXISTS (" +
			"  SELECT 1 FROM sc_attendance.business_trip_advances ta " +
			"  WHERE ta.request_id = r.id " +
			"    AND ta.status = 'DISBURSED' " +
			"    AND ta.realization_status = 'VERIFIED' " +
			"    AND ta.difference_amount > 0" +
			")",
	}

	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR r.note ILIKE $%d)",
			len(args)+1, len(args)+2, len(args)+3, len(args)+4),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}

	if q.FromDate != nil {
		add(fmt.Sprintf("r.start_date >= $%d", len(args)+1), *q.FromDate)
	}
	if q.ToDate != nil {
		add(fmt.Sprintf("r.end_date <= $%d", len(args)+1), *q.ToDate)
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
		JOIN sc_attendance.business_trip_details d ON d.request_id = r.id
	` + ws

	if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
		return nil, meta, err
	}

	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortBusinessTripCols, "r.created_at")

	sqlList := `
		SELECT
			` + businessTripSelectCols + `
		FROM sc_attendance.requests r
		JOIN sc_user.users u ON u.id = r.requester_id
		JOIN sc_attendance.business_trip_details d ON d.request_id = r.id
	` + ws + `
		ORDER BY ` + col + ` ` + dir + `
		LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}
	return items, meta, nil
}

// GetFinanceReimbursementQueue ...
func (m BusinessTripFinanceModel) GetFinanceReimbursementQueue(
	ctx context.Context,
	q attpayload.BusinessTripFinanceRequestQuery,
) (items []attresp.BusinessTrip, meta utils.PageMeta, err error) {
	status := strings.TrimSpace(q.Status)
	if status == "" {
		status = "PENDING"
	}

	wheres := []string{
		"r.kind = 'BUSINESS_TRIP'",
		"r.is_canceled = FALSE",
	}

	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	add(fmt.Sprintf("br.status = $%d", len(args)+1), strings.ToUpper(status))

	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR r.note ILIKE $%d)",
			len(args)+1, len(args)+2, len(args)+3, len(args)+4),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}

	if q.FromDate != nil {
		add(fmt.Sprintf("r.start_date >= $%d", len(args)+1), *q.FromDate)
	}
	if q.ToDate != nil {
		add(fmt.Sprintf("r.end_date <= $%d", len(args)+1), *q.ToDate)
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
		JOIN sc_attendance.business_trip_reimbursements br ON br.request_id = r.id
	` + ws

	if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
		return nil, meta, err
	}

	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortBusinessTripCols, "r.created_at")

	sqlList := `
		SELECT
			` + businessTripSelectCols + `
		FROM sc_attendance.requests r
		JOIN sc_user.users u ON u.id = r.requester_id
		JOIN sc_attendance.business_trip_reimbursements br ON br.request_id = r.id
	` + ws + `
		ORDER BY ` + col + ` ` + dir + `
		LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	if err = m.attachReimbursements(ctx, items); err != nil {
		return nil, meta, err
	}

	return items, meta, nil
}

// GetFinanceReimbursementPaymentQueue ...
func (m BusinessTripFinanceModel) GetFinanceReimbursementPaymentQueue(
	ctx context.Context,
	q attresp.BusinessTripFinancePaymentQueueQuery,
) (items []attresp.BusinessTrip, meta utils.PageMeta, err error) {
	wheres := []string{
		"r.kind = 'BUSINESS_TRIP'",
		"r.is_canceled = FALSE",
		"br.status = 'APPROVED'",
		"br.paid_at IS NULL",
	}

	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR r.note ILIKE $%d)",
			len(args)+1, len(args)+2, len(args)+3, len(args)+4),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}

	if q.FromDate != nil {
		add(fmt.Sprintf("r.start_date >= $%d", len(args)+1), *q.FromDate)
	}
	if q.ToDate != nil {
		add(fmt.Sprintf("r.end_date <= $%d", len(args)+1), *q.ToDate)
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
		JOIN sc_attendance.business_trip_reimbursements br ON br.request_id = r.id
	` + ws

	if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
		return nil, meta, err
	}

	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortBusinessTripCols, "r.created_at")

	sqlList := `
		SELECT
			` + businessTripSelectCols + `
		FROM sc_attendance.requests r
		JOIN sc_user.users u ON u.id = r.requester_id
		JOIN sc_attendance.business_trip_reimbursements br ON br.request_id = r.id
	` + ws + `
		ORDER BY ` + col + ` ` + dir + `
		LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	if err = m.attachReimbursements(ctx, items); err != nil {
		return nil, meta, err
	}

	return items, meta, nil
}

// GetAll ...
func (m BusinessTripFinanceModel) GetAll(
	ctx context.Context,
	q attresp.BusinessTripFinanceQuery,
) (items []attresp.BusinessTrip, meta utils.PageMeta, err error) {
	wheres := []string{
		"r.kind = 'BUSINESS_TRIP'",
	}

	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR r.note ILIKE $%d)",
			len(args)+1, len(args)+2, len(args)+3, len(args)+4),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}

	if s := strings.TrimSpace(q.Status); s != "" {
		add(fmt.Sprintf("r.status = $%d", len(args)+1), strings.ToUpper(s))
	}

	if q.FromDate != nil {
		add(fmt.Sprintf("r.start_date >= $%d", len(args)+1), *q.FromDate)
	}
	if q.ToDate != nil {
		add(fmt.Sprintf("r.end_date <= $%d", len(args)+1), *q.ToDate)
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

	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortBusinessTripCols, "r.created_at")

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

// GetFinanceHistory ...
func (m BusinessTripFinanceModel) GetFinanceHistory(
	ctx context.Context,
	q attpayload.BusinessTripFinanceRequestQuery,
) (items []attresp.BusinessTrip, meta utils.PageMeta, err error) {
	wheres := []string{
		"r.kind = 'BUSINESS_TRIP'",
		"r.is_canceled = FALSE",
		"(" +
			"EXISTS (SELECT 1 FROM sc_attendance.business_trip_advances ta WHERE ta.request_id = r.id AND ta.status <> 'PENDING')" +
			" OR EXISTS (SELECT 1 FROM sc_attendance.business_trip_reimbursements br WHERE br.request_id = r.id AND br.status <> 'PENDING')" +
			" OR EXISTS (SELECT 1 FROM sc_attendance.business_trip_finance_payments fp WHERE fp.request_id = r.id)" +
			")",
	}

	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(
			fmt.Sprintf(
				"(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR r.note ILIKE $%d)",
				len(args)+1, len(args)+2, len(args)+3, len(args)+4,
			),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}

	if s := strings.TrimSpace(q.Status); s != "" {
		add(fmt.Sprintf("r.status = $%d", len(args)+1), strings.ToUpper(s))
	}

	if q.FromDate != nil {
		add(fmt.Sprintf("r.start_date >= $%d", len(args)+1), *q.FromDate)
	}
	if q.ToDate != nil {
		add(fmt.Sprintf("r.end_date <= $%d", len(args)+1), *q.ToDate)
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

	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortBusinessTripCols, "r.created_at")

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

	if err = m.attachReimbursements(ctx, items); err != nil {
		return nil, meta, err
	}

	return items, meta, nil
}

// GetOne ...
func (m BusinessTripFinanceModel) GetOne(ctx context.Context, id uuid.UUID) (attresp.BusinessTrip, error) {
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

	if err := m.attachReimbursements(ctx, list); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return list[0], nil
}

// attachReimbursements ...
func (m BusinessTripFinanceModel) attachReimbursements(
	ctx context.Context,
	items []attresp.BusinessTrip,
) error {
	if len(items) == 0 {
		return nil
	}

	d := db.GetDB()

	for i := range items {
		if items[i].TripReimbursement != nil {
			if items[i].TripReimbursement.ID != uuid.Nil &&
				items[i].TripReimbursement.RequestID != uuid.Nil &&
				items[i].TripReimbursement.RequestedBy != uuid.Nil &&
				!items[i].TripReimbursement.CreatedAt.IsZero() {
				continue
			}
		}

		var (
			reimbID       uuid.UUID
			requestID     uuid.UUID
			requestedBy   uuid.UUID
			totalAmount   float64
			approvedTotal sql.NullFloat64
			currencyCode  string
			payTo         sql.NullString
			status        sql.NullString
			note          sql.NullString
			createdAt     time.Time
			updatedAt     time.Time
		)

		err := d.Db.QueryRowContext(ctx, `
			SELECT
				id,
				request_id,
				requested_by,
				total_amount,
				approved_amount,
				currency_code,
				pay_to,
				status,
				note,
				created_at,
				updated_at
			FROM sc_attendance.business_trip_reimbursements
			WHERE request_id = $1
			ORDER BY created_at DESC
			LIMIT 1
		`, items[i].ID).Scan(
			&reimbID,
			&requestID,
			&requestedBy,
			&totalAmount,
			&approvedTotal,
			&currencyCode,
			&payTo,
			&status,
			&note,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			if err == sql.ErrNoRows {
				items[i].TripReimbursement = nil
				continue
			}
			return err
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
			return err
		}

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

			if err := rows.Scan(
				&itemID,
				&label,
				&amount,
				&approvedAmt,
				&itemCreated,
				&itemUpdated,
			); err != nil {
				_ = rows.Close()
				return err
			}

			var approvedPtr *float64
			if approvedAmt.Valid {
				v := approvedAmt.Float64
				approvedPtr = &v
			}

			st := "PENDING"
			if status.Valid && strings.TrimSpace(status.String) != "" {
				st = strings.TrimSpace(status.String)
			}

			reimbItems = append(reimbItems, attresp.BusinessTripReimbursementItem{
				ExpenseID:      itemID,
				Amount:         amount,
				ApprovedAmount: approvedPtr,
				CurrencyCode:   currencyCode,
				Note:           label,
				ReceiptURL:     "",
				Status:         st,
				CreatedAt:      itemCreated,
				UpdatedAt:      itemUpdated,
			})
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		_ = rows.Close()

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
			return err
		}

		attachments := make([]attresp.BusinessTripReimbursementAttachment, 0)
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
				_ = attRows.Close()
				return err
			}

			var notePtr *string
			if noteStr.Valid {
				s := strings.TrimSpace(noteStr.String)
				if s != "" {
					notePtr = &s
				}
			}

			attachments = append(attachments, attresp.BusinessTripReimbursementAttachment{
				ID:              attID,
				ReimbursementID: rid,
				URL:             url,
				Filename:        filename,
				Note:            notePtr,
				CreatedAt:       attCreated,
			})
		}
		if err := attRows.Err(); err != nil {
			_ = attRows.Close()
			return err
		}
		_ = attRows.Close()

		var approvedPtr *float64
		if approvedTotal.Valid {
			v := approvedTotal.Float64
			approvedPtr = &v
		}

		payToStr := ""
		if payTo.Valid {
			payToStr = strings.TrimSpace(payTo.String)
		}

		statusStr := "PENDING"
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

		items[i].TripReimbursement = &attresp.BusinessTripReimbursement{
			ID:             reimbID,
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
		}
	}

	return nil
}
