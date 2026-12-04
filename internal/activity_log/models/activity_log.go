package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/activity_log/responses"
	"example.com/jkerp/erp/backend/utils"
)

// ActivityLogModel ...
type ActivityLogModel struct{}

// NewActivityLogModel ...
func NewActivityLogModel() *ActivityLogModel {
	return &ActivityLogModel{}
}

var sortActivityLogCols = map[string]string{
	"created_at": "l.created_at",
	"user_id":    "l.user_id",
	"category":   "l.category",
	"action":     "l.action",
}

var baseActivityLogSelect = `
SELECT
	l.id,
	l.user_id,
	l.company_id,
	l.office_id,
	l.department_id,
	l.position_id,
	l.action,
	l.category,
	l.http_method,
	l.route_path,
	l.entity_schema,
	l.entity_table,
	l.entity_id,
	l.entity_code,
	l.description,
	l.detail,
	l.ip_address,
	l.user_agent,
	l.created_at,
	u.first_name AS user_first_name,
	u.last_name AS user_last_name,
	u.nickname AS user_nickname,
	c.id AS company_eff_id,
	c.name AS company_name,
	o.id AS office_eff_id,
	o.name AS office_name,
	d.id AS department_eff_id,
	d.name AS department_name,
	p.id AS position_eff_id,
	p.name AS position_name
FROM sc_log.activity_logs l
LEFT JOIN sc_user.users u ON u.id = l.user_id
LEFT JOIN sc_company.companies c ON c.id = l.company_id
LEFT JOIN sc_company.offices o ON o.id = l.office_id
LEFT JOIN sc_company.departments d ON d.id = l.department_id
LEFT JOIN sc_company.positions p ON p.id = l.position_id
`

// GetOne ...
func (m ActivityLogModel) GetOne(ctx context.Context, id uuid.UUID) (responses.ActivityLog, error) {
	query := baseActivityLogSelect + " WHERE l.id = $1 LIMIT 1"
	var list []responses.ActivityLog
	if _, err := db.GetDB().Select(&list, query, id); err != nil {
		return responses.ActivityLog{}, err
	}
	if len(list) == 0 {
		return responses.ActivityLog{}, sql.ErrNoRows
	}
	return list[0], nil
}

// GetAll ...
func (m ActivityLogModel) GetAll(ctx context.Context, q responses.ActivityLogQuery) (items []responses.ActivityLog, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}

	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if q.ID != nil {
		add(fmt.Sprintf("l.id = $%d", len(args)+1), *q.ID)
	}
	if q.UserID != nil {
		add(fmt.Sprintf("l.user_id = $%d", len(args)+1), *q.UserID)
	}
	if q.CompanyID != nil {
		add(fmt.Sprintf("l.company_id = $%d", len(args)+1), *q.CompanyID)
	}
	if q.OfficeID != nil {
		add(fmt.Sprintf("l.office_id = $%d", len(args)+1), *q.OfficeID)
	}
	if q.DepartmentID != nil {
		add(fmt.Sprintf("l.department_id = $%d", len(args)+1), *q.DepartmentID)
	}
	if q.PositionID != nil {
		add(fmt.Sprintf("l.position_id = $%d", len(args)+1), *q.PositionID)
	}
	if s := strings.TrimSpace(q.Category); s != "" {
		add(fmt.Sprintf("l.category = $%d::sc_log.log_category", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(q.Action); s != "" {
		add(fmt.Sprintf("l.action = $%d::sc_log.log_action", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(q.Search); s != "" {
		p := "%" + s + "%"
		add(
			fmt.Sprintf("(l.description ILIKE $%d OR l.route_path ILIKE $%d OR COALESCE(l.entity_code,'') ILIKE $%d)", len(args)+1, len(args)+2, len(args)+3),
			p, p, p,
		)
	}
	if q.StartAt != nil {
		add(fmt.Sprintf("l.created_at >= $%d", len(args)+1), *q.StartAt)
	}
	if q.EndAt != nil {
		add(fmt.Sprintf("l.created_at <= $%d", len(args)+1), *q.EndAt)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	var total int64
	sqlCount := "SELECT COUNT(1) FROM sc_log.activity_logs l" + ws
	if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
		return nil, meta, err
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortActivityLogCols, "l.created_at")

	query := baseActivityLogSelect + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)
	if _, err = db.GetDB().Select(&items, query, args...); err != nil {
		return nil, meta, err
	}

	return items, meta, nil
}
