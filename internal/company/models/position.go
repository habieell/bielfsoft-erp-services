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

type PositionModel struct{ Cache utils.Cache }

func NewPositionModel(cache utils.Cache) *PositionModel {
	return &PositionModel{Cache: cache}
}

// cache prefixes
const (
	PositionPrefixDetail = "position"
	PositionPrefixList   = "positions"
)

var sortPositionCols = map[string]string{
	"name":       "p.name",
	"created_at": "p.created_at",
	"updated_at": "p.updated_at",
}

// GetOne ...
func (m PositionModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Position, error) {
	// get prefix
	key := utils.DetailKey(PositionPrefixDetail, id)

	// get struct response
	var one responses.Position
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	// query
	q := `
	SELECT
		p.id,
		p.name,
		p.department_id,
		p.position_level_id,
		p.description,
		p.updated_at,
		p.created_at,
		json_build_object('id', d.id, 'name', d.name)   AS department,
		json_build_object('id', pl.id, 'name', pl.name) AS position_level,
		(
			SELECT json_agg(
				json_build_object('id', j.id, 'task', j.task)
				ORDER BY j.created_at
			)
			FROM sc_company.jobdesk j
			WHERE j.position_id = p.id
		) AS jobdesk
	FROM sc_company.positions p
	LEFT JOIN sc_company.departments d      ON d.id  = p.department_id
	LEFT JOIN sc_company.position_levels pl ON pl.id = p.position_level_id
	WHERE p.id = $1
	LIMIT 1`
	var list []responses.Position
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.Position{}, err
	}
	if len(list) == 0 {
		return responses.Position{}, sql.ErrNoRows
	}

	// set cache
	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	// return
	return list[0], nil
}

// GetAll ...
func (m PositionModel) GetAll(ctx context.Context, q responses.PositionQuery) (items []responses.Position, meta utils.PageMeta, err error) {
	// params
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	// filter
	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(p.name ILIKE $%d OR p.description ILIKE $%d)", len(args)+1, len(args)+2), "%"+s+"%", "%"+s+"%")
	}
	if q.DepartmentID != nil {
		add(fmt.Sprintf("p.department_id = $%d", len(args)+1), *q.DepartmentID)
	}
	if q.PositionLevelID != nil {
		add(fmt.Sprintf("p.position_level_id = $%d", len(args)+1), *q.PositionLevelID)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	// cache keys
	deptPart, lvlPart, wsPart := "", "", ""
	if q.DepartmentID != nil {
		deptPart = q.DepartmentID.String()
	}
	if q.PositionLevelID != nil {
		lvlPart = q.PositionLevelID.String()
	}

	kList := utils.ListKey(PositionPrefixList, strings.TrimSpace(q.Search), deptPart, lvlPart, wsPart, fmt.Sprintf("%d", q.Page), fmt.Sprintf("%d", q.PerPage), strings.ToLower(strings.TrimSpace(q.Sort)), strings.ToLower(strings.TrimSpace(q.Order)))
	kCount := utils.CountListKey(PositionPrefixList, strings.TrimSpace(q.Search), deptPart, lvlPart, wsPart)

	// count (cached)
	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_company.positions p" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortPositionCols, "p.created_at")

	// list (cached)
	var cached struct {
		Items []responses.Position
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	// query
	sqlList := `
	SELECT
		p.id,
		p.name,
		p.department_id,
		p.position_level_id,
		p.description,
		p.updated_at,
		p.created_at,
		json_build_object('id', d.id, 'name', d.name)   AS department,
		json_build_object('id', pl.id, 'name', pl.name) AS position_level,
		(
			SELECT json_agg(
				json_build_object('id', j.id, 'task', j.task)
				ORDER BY j.created_at
			)
			FROM sc_company.jobdesk j
			WHERE j.position_id = p.id
		) AS jobdesk
	FROM sc_company.positions p
	LEFT JOIN sc_company.departments d      ON d.id  = p.department_id
	LEFT JOIN sc_company.position_levels pl ON pl.id = p.position_level_id
	` + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)
	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	// set query
	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Position
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	// return
	return items, meta, nil
}
