package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AnnualLeaveBalanceModel ...
type AnnualLeaveBalanceModel struct {
	Cache utils.Cache
}

// NewAnnualLeaveBalanceModel ...
func NewAnnualLeaveBalanceModel(cache utils.Cache) *AnnualLeaveBalanceModel {
	return &AnnualLeaveBalanceModel{Cache: cache}
}

const (
	annualLeaveBalancePrefixDetail = "annual-leave-balance"
	annualLeaveBalancePrefixList   = "annual-leave-balances"
)

var sortAnnualLeaveBalanceCols = map[string]string{
	"year":           "alb.year",
	"valid_from":     "alb.valid_from",
	"valid_until":    "alb.valid_until",
	"quota_days":     "alb.quota_days",
	"remaining_days": "alb.remaining_days",
	"created_at":     "alb.created_at",
	"updated_at":     "alb.updated_at",
}

// GetOne ...
func (m AnnualLeaveBalanceModel) GetOne(ctx context.Context, id uuid.UUID) (responses.AnnualLeaveBalance, error) {
	key := utils.DetailKey(annualLeaveBalancePrefixDetail, id)

	var one responses.AnnualLeaveBalance
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	query := `
SELECT
	alb.id,
	alb.user_id,
	u.first_name,
	u.last_name,
	alb.year,
	alb.valid_from,
	alb.valid_until,
	alb.quota_days,
	alb.remaining_days,
	alb.note,
	alb.created_at,
	alb.updated_at
FROM sc_attendance.annual_leave_balances alb
JOIN sc_user.users u ON u.id = alb.user_id
WHERE alb.id = $1
LIMIT 1
`
	var list []responses.AnnualLeaveBalance
	if _, err := db.GetDB().Select(&list, query, id); err != nil {
		return responses.AnnualLeaveBalance{}, err
	}
	if len(list) == 0 {
		return responses.AnnualLeaveBalance{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	return list[0], nil
}

// GetAll ...
func (m AnnualLeaveBalanceModel) GetAll(ctx context.Context, q responses.AnnualLeaveBalanceQuery) (items []responses.AnnualLeaveBalance, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}

	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		idx := len(args) + 1
		param := "%" + s + "%"
		add(fmt.Sprintf("(u.nip ILIKE $%[1]d OR u.first_name ILIKE $%[1]d OR u.last_name ILIKE $%[1]d OR alb.note ILIKE $%[1]d)", idx), param)
	}

	if q.UserID != nil {
		idx := len(args) + 1
		add(fmt.Sprintf("alb.user_id = $%d", idx), *q.UserID)
	}

	if q.Year != nil {
		idx := len(args) + 1
		add(fmt.Sprintf("alb.year = $%d", idx), *q.Year)
	}

	if q.ActiveOn != nil {
		idx := len(args) + 1
		add(fmt.Sprintf("alb.valid_from <= $%d AND alb.valid_until >= $%d", idx, idx), *q.ActiveOn)
	}

	if q.HasRemaining != nil {
		if *q.HasRemaining {
			wheres = append(wheres, "alb.remaining_days > 0")
		} else {
			wheres = append(wheres, "alb.remaining_days <= 0")
		}
	}

	whereSQL := ""
	if len(wheres) > 0 {
		whereSQL = " WHERE " + strings.Join(wheres, " AND ")
	}

	userPart := ""
	if q.UserID != nil {
		userPart = q.UserID.String()
	}
	yearPart := ""
	if q.Year != nil {
		yearPart = fmt.Sprintf("%d", *q.Year)
	}
	activeOnPart := ""
	if q.ActiveOn != nil {
		activeOnPart = q.ActiveOn.Format("2006-01-02")
	}
	hasRemainingPart := ""
	if q.HasRemaining != nil {
		if *q.HasRemaining {
			hasRemainingPart = "true"
		} else {
			hasRemainingPart = "false"
		}
	}

	kList := utils.ListKey(
		annualLeaveBalancePrefixList,
		strings.TrimSpace(q.Search),
		userPart,
		yearPart,
		activeOnPart,
		hasRemainingPart,
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	)

	kCount := utils.CountListKey(
		annualLeaveBalancePrefixList,
		strings.TrimSpace(q.Search),
		userPart,
		yearPart,
		activeOnPart,
		hasRemainingPart,
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
SELECT COUNT(1)
FROM sc_attendance.annual_leave_balances alb
JOIN sc_user.users u ON u.id = alb.user_id
` + whereSQL

		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})

	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortAnnualLeaveBalanceCols, "alb.valid_from")

	var cached struct {
		Items []responses.AnnualLeaveBalance
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
	alb.id,
	alb.user_id,
	u.first_name,
	u.last_name,
	alb.year,
	alb.valid_from,
	alb.valid_until,
	alb.quota_days,
	alb.remaining_days,
	alb.note,
	alb.created_at,
	alb.updated_at
FROM sc_attendance.annual_leave_balances alb
JOIN sc_user.users u ON u.id = alb.user_id
` + whereSQL +
		" ORDER BY " + col + " " + dir +
		" LIMIT " + fmt.Sprint(limit) +
		" OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.AnnualLeaveBalance
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
