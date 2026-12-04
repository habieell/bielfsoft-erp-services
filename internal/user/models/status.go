package models

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/user/responses"
	"example.com/jkerp/erp/backend/utils"
)

// StatusModel ...
type StatusModel struct{ Cache utils.Cache }

// NewStatusModel ...
func NewStatusModel(cache utils.Cache) *StatusModel { return &StatusModel{Cache: cache} }

const (
	StatusPrefixDetail = "status"
	StatusPrefixList   = "statuses"
)

var sortStatusCols = map[string]string{
	"marital_status": "st.marital_status",
	"tax_status":     "st.tax_status",
	"created_at":     "st.created_at",
	"updated_at":     "st.updated_at",
}

// GetOne ...
func (m StatusModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Status, error) {
	key := utils.DetailKey(StatusPrefixDetail, id)

	var one responses.Status
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
	SELECT
		st.id,
		st.user_id,
		st.marital_status,
		st.tax_status::text AS tax_status,
		st.updated_at,
		st.created_at,
		json_build_object(
			'id', u.id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name',  u.last_name,
			'nickname', u.nickname
		) AS user
	FROM sc_user.statuses st
	LEFT JOIN sc_user.users u ON u.id = st.user_id
	WHERE st.id = $1
	LIMIT 1`

	var list []responses.Status
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.Status{}, err
	}
	if len(list) == 0 {
		return responses.Status{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m StatusModel) GetAll(ctx context.Context, q responses.StatusQuery) (items []responses.Status, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	if s := strings.TrimSpace(q.Search); s != "" {
		add(
			fmt.Sprintf(
				"(st.tax_status::text ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR u.nip ILIKE $%d)",
				len(args)+1, len(args)+2, len(args)+3, len(args)+4,
			),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if q.UserID != nil {
		add(fmt.Sprintf("st.user_id = $%d", len(args)+1), *q.UserID)
	}
	if s := strings.TrimSpace(q.MaritalStatus); s != "" {
		add(fmt.Sprintf("st.marital_status = $%d::sc_user.marital_status", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(q.TaxStatus); s != "" {
		add(fmt.Sprintf("st.tax_status = $%d::sc_user.tax_status", len(args)+1), strings.ToUpper(s))
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	kList := utils.ListKey(
		StatusPrefixList,
		strings.TrimSpace(q.Search),
		utils.UUIDOrNil(q.UserID),
		strings.ToUpper(strings.TrimSpace(q.MaritalStatus)),
		strings.ToUpper(strings.TrimSpace(q.TaxStatus)),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
		strconv.Itoa(q.Page),
		strconv.Itoa(q.PerPage),
	)

	kCount := utils.CountListKey(
		StatusPrefixList,
		strings.TrimSpace(q.Search),
		utils.UUIDOrNil(q.UserID),
		strings.ToUpper(strings.TrimSpace(q.MaritalStatus)),
		strings.ToUpper(strings.TrimSpace(q.TaxStatus)),
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
SELECT COUNT(1)
FROM sc_user.statuses st
JOIN sc_user.users u ON u.id = st.user_id` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page:    q.Page,
		PerPage: q.PerPage,
		Sort:    q.Sort,
		Order:   q.Order,
	})

	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortStatusCols, "st.created_at")

	var cached struct {
		Items []responses.Status
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
	st.id,
	st.user_id,
	st.marital_status,
	st.tax_status::text AS tax_status,
	st.updated_at,
	st.created_at,
	json_build_object(
		'id', u.id,
		'nip', u.nip,
		'first_name', u.first_name,
		'last_name',  u.last_name,
		'nickname', u.nickname
	) AS user
FROM sc_user.statuses st
JOIN sc_user.users u ON u.id = st.user_id
` + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Status
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
