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

type WorkScheduleModel struct{ Cache utils.Cache }

func NewWorkScheduleModel(cache utils.Cache) *WorkScheduleModel {
	return &WorkScheduleModel{Cache: cache}
}

// cache prefixes
const (
	WorkSchedulePrefixDetail = "work-schedule"
	WorkSchedulePrefixList   = "work-schedules"
)

// short cols
var sortWorkScheduleCols = map[string]string{
	"name":       "w.name",
	"created_at": "w.created_at",
	"updated_at": "w.updated_at",
}

// GetOne ...
func (m WorkScheduleModel) GetOne(ctx context.Context, id uuid.UUID) (responses.WorkSchedule, error) {
	// get prefix
	key := utils.DetailKey(WorkSchedulePrefixDetail, id)

	// get struct response
	var one responses.WorkSchedule
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	// query
	q := `
	SELECT
		w.id,
		w.name,
		(
			SELECT json_agg(
				json_build_object(
					'id', d.id,
					'weekday', d.weekday::text,
					'start_time', CASE WHEN d.start_time IS NULL THEN NULL ELSE to_char(d.start_time, 'HH24:MI') END,
					'end_time',   CASE WHEN d.end_time   IS NULL THEN NULL ELSE to_char(d.end_time,   'HH24:MI') END,
					'max_late_minutes', d.max_late_minutes,
					'extend_minutes', d.extend_minutes,
					'late_deduction_percent', d.late_deduction_percent,
					'absence_deduction_percent', d.absence_deduction_percent,
					'early_leave_deduction_percent', d.early_leave_deduction_percent
					)
				ORDER BY d.weekday
			)
			FROM sc_company.work_schedules_days d
			WHERE d.work_schedules_id = w.id
		) AS days,
		w.updated_at,
		w.created_at
	FROM sc_company.work_schedules w
	WHERE w.id = $1
	LIMIT 1`
	var list []responses.WorkSchedule
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.WorkSchedule{}, err
	}
	if len(list) == 0 {
		return responses.WorkSchedule{}, sql.ErrNoRows
	}

	// set cache
	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	// return
	return list[0], nil
}

// GetAll ...
func (m WorkScheduleModel) GetAll(ctx context.Context, q responses.WorkScheduleQuery) (items []responses.WorkSchedule, meta utils.PageMeta, err error) {
	// params
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	// filter
	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(w.name ILIKE $%d)", len(args)+1), "%"+s+"%")
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	// cache keys
	kList := utils.ListKey(WorkSchedulePrefixList, strings.TrimSpace(q.Search), fmt.Sprintf("%d", q.Page), fmt.Sprintf("%d", q.PerPage), strings.ToLower(strings.TrimSpace(q.Sort)), strings.ToLower(strings.TrimSpace(q.Order)))
	kCount := utils.CountListKey(WorkSchedulePrefixList, strings.TrimSpace(q.Search))

	// count (cached)
	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_company.work_schedules w" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortWorkScheduleCols, "w.created_at")

	// list (cached)
	var cached struct {
		Items []responses.WorkSchedule
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	// query
	sqlList := `
	SELECT
		w.id,
		w.name,
		(
			SELECT json_agg(
				json_build_object(
					'id', d.id,
					'weekday', d.weekday::text,
					'start_time', CASE WHEN d.start_time IS NULL THEN NULL ELSE to_char(d.start_time, 'HH24:MI') END,
					'end_time',   CASE WHEN d.end_time   IS NULL THEN NULL ELSE to_char(d.end_time,   'HH24:MI') END,
					'max_late_minutes', d.max_late_minutes,
					'extend_minutes', d.extend_minutes,
					'late_deduction_percent', d.late_deduction_percent,
					'absence_deduction_percent', d.absence_deduction_percent,
					'early_leave_deduction_percent', d.early_leave_deduction_percent
				)
				ORDER BY d.weekday
			)
			FROM sc_company.work_schedules_days d
			WHERE d.work_schedules_id = w.id
		) AS days,
		w.updated_at,
		w.created_at
	FROM sc_company.work_schedules w` + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)
	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	// set query
	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.WorkSchedule
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	// return
	return items, meta, nil
}
