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

type RequestTypeModel struct{ Cache utils.Cache }

func NewRequestTypeModel(cache utils.Cache) *RequestTypeModel {
	return &RequestTypeModel{Cache: cache}
}

// cache prefixes
const (
	RequestTypePrefixDetail = "requesttype"
	RequestTypePrefixList   = "requesttypes"
)

var sortRequestTypeCols = map[string]string{
	"code":       "t.code",
	"name":       "t.name",
	"kind":       "t.kind",
	"created_at": "t.created_at",
	"updated_at": "t.updated_at",
}

// GetOne ...
func (m RequestTypeModel) GetOne(ctx context.Context, id uuid.UUID) (responses.RequestType, error) {
	key := utils.DetailKey(RequestTypePrefixDetail, id)
	var one responses.RequestType
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
SELECT t.id, t.kind, t.code, t.name, t.max_days, t.max_minutes, t.updated_at, t.created_at
FROM sc_attendance.request_types t
WHERE t.id=$1
LIMIT 1
`
	var list []responses.RequestType
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.RequestType{}, err
	}
	if len(list) == 0 {
		return responses.RequestType{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m RequestTypeModel) GetAll(ctx context.Context, q responses.RequestTypeQuery) (items []responses.RequestType, meta utils.PageMeta, err error) {
	// filters
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(t.code ILIKE $%d OR t.name ILIKE $%d)", len(args)+1, len(args)+2), "%"+s+"%", "%"+s+"%")
	}
	if k := strings.TrimSpace(q.Kind); k != "" {
		add(fmt.Sprintf("t.kind = $%d", len(args)+1), k)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	// cache keys
	kList := utils.ListKey(
		RequestTypePrefixList,
		strings.TrimSpace(q.Search),
		strings.TrimSpace(q.Kind),
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	)
	kCount := utils.CountListKey(RequestTypePrefixList, strings.TrimSpace(q.Search), strings.TrimSpace(q.Kind))

	// count
	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_attendance.request_types t" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortRequestTypeCols, "t.created_at")

	// stable ordering
	orderBy := col + " " + dir
	switch col {
	case "t.created_at", "t.updated_at":
		orderBy += ", t.id DESC"
	default:
		orderBy += ", t.created_at DESC, t.id DESC"
	}

	// list (cached)
	var cached struct {
		Items []responses.RequestType
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT t.id, t.kind, t.code, t.name, t.max_days, t.max_minutes, t.updated_at, t.created_at
FROM sc_attendance.request_types t
` + ws + `
ORDER BY ` + orderBy + `
LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.RequestType
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
