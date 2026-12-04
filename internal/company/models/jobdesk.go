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

type JobdeskModel struct{ Cache utils.Cache }

func NewJobdeskModel(cache utils.Cache) *JobdeskModel {
	return &JobdeskModel{Cache: cache}
}

// cache prefixes
const (
	JobdeskPrefixDetail = "jobdesk"
	JobdeskPrefixList   = "jobdesks"
)

var sortJobdeskCols = map[string]string{
	"task":       "j.task",
	"created_at": "j.created_at",
	"updated_at": "j.updated_at",
}

// GetOne ...
func (m JobdeskModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Jobdesk, error) {
	// get prefix
	key := utils.DetailKey(JobdeskPrefixDetail, id)

	// get struct response
	var one responses.Jobdesk
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil && one.PositionID != uuid.Nil {
		return one, nil
	}

	// query
	q := `
	SELECT
		j.id, j.position_id, j.task, j.updated_at, j.created_at,
		json_build_object('id', p.id, 'name', p.name) AS position
	FROM sc_company.jobdesk j
	LEFT JOIN sc_company.positions p ON p.id = j.position_id
	WHERE j.id = $1
	LIMIT 1`
	var list []responses.Jobdesk
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.Jobdesk{}, err
	}
	if len(list) == 0 {
		return responses.Jobdesk{}, sql.ErrNoRows
	}

	// set cache
	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	// return
	return list[0], nil
}

// GetAll ...
func (m JobdeskModel) GetAll(ctx context.Context, q responses.JobdeskQuery) (items []responses.Jobdesk, meta utils.PageMeta, err error) {
	// params
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	// filter
	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(j.task ILIKE $%d OR p.name ILIKE $%d)", len(args)+1, len(args)+2), "%"+s+"%", "%"+s+"%")
	}
	if q.PositionID != nil {
		add(fmt.Sprintf("j.position_id = $%d", len(args)+1), *q.PositionID)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	// cache keys
	posPart := ""
	if q.PositionID != nil {
		posPart = q.PositionID.String()
	}
	kList := utils.ListKey(JobdeskPrefixList, strings.TrimSpace(q.Search), posPart, fmt.Sprintf("%d", q.Page), fmt.Sprintf("%d", q.PerPage), strings.ToLower(strings.TrimSpace(q.Sort)), strings.ToLower(strings.TrimSpace(q.Order)))
	kCount := utils.CountListKey(JobdeskPrefixList, strings.TrimSpace(q.Search), posPart)

	// count (cached)
	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_company.jobdesk j LEFT JOIN sc_company.positions p ON p.id = j.position_id" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortJobdeskCols, "j.created_at")

	// list (cached)
	var cached struct {
		Items []responses.Jobdesk
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	// query
	sqlList := `
SELECT
	j.id, j.position_id, j.task, j.updated_at, j.created_at,
	json_build_object('id', p.id, 'name', p.name) AS position
FROM sc_company.jobdesk j
LEFT JOIN sc_company.positions p ON p.id = j.position_id` + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)
	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	// set query
	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Jobdesk
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	// return
	return items, meta, nil
}
