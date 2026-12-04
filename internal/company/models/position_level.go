package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/company/responses"
	"example.com/jkerp/erp/backend/utils"
)

type PositionLevelModel struct{ Cache utils.Cache }

func NewPositionLevelModel(cache utils.Cache) *PositionLevelModel {
	return &PositionLevelModel{Cache: cache}
}

// cache prefixes
const (
	PositionLevelPrefixDetail = "positionlevel"
	PositionLevelPrefixList   = "positionlevels"
)

var sortPositionLevelCols = map[string]string{
	"name":       "p.name",
	"created_at": "p.created_at",
	"updated_at": "p.updated_at",
}

// GetOne ...
func (m PositionLevelModel) GetOne(ctx context.Context, id uuid.UUID) (responses.PositionLevel, error) {
	// get prefix
	key := utils.DetailKey(PositionLevelPrefixDetail, id)

	// get struct response
	var one responses.PositionLevel
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	// query
	q := "SELECT p.* FROM sc_company.position_levels p WHERE p.id=$1 LIMIT 1"
	var list []responses.PositionLevel
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.PositionLevel{}, err
	}
	if len(list) == 0 {
		return responses.PositionLevel{}, sql.ErrNoRows
	}

	// set cache
	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	// return
	return list[0], nil
}

// GetAll ...
func (m PositionLevelModel) GetAll(ctx context.Context, q responses.PositionLevelQuery) (items []responses.PositionLevel, meta utils.PageMeta, err error) {
	// params
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	// filter
	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(p.name ILIKE $%d OR p.description ILIKE $%d)", len(args)+1, len(args)+2), "%"+s+"%", "%"+s+"%")
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	// cache keys
	kList := utils.ListKey(PositionLevelPrefixList, strings.TrimSpace(q.Search), fmt.Sprintf("%d", q.Page), fmt.Sprintf("%d", q.PerPage), strings.ToLower(strings.TrimSpace(q.Sort)), strings.ToLower(strings.TrimSpace(q.Order)))
	kCount := utils.CountListKey(PositionLevelPrefixList, strings.TrimSpace(q.Search))

	// count (cached)
	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_company.position_levels p" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortPositionLevelCols, "p.created_at")

	// list (cached)
	var cached struct {
		Items []responses.PositionLevel
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	// query
	sqlList := "SELECT p.id, p.name, p.description, p.updated_at, p.created_at FROM sc_company.position_levels p" + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)
	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	// set query
	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.PositionLevel
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	// return
	return items, meta, nil
}
