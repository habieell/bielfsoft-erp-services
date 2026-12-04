package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/assets/responses"
	"example.com/jkerp/erp/backend/utils"
)

// VehicleModel ...
type VehicleModel struct{ Cache utils.Cache }

// NewVehicleModel ...
func NewVehicleModel(cache utils.Cache) *VehicleModel {
	return &VehicleModel{Cache: cache}
}

const (
	vehiclePrefixDetail = "vehicle"
	vehiclePrefixList   = "vehicles"
)

var sortVehicleCols = map[string]string{
	"brand":            "v.brand",
	"plate_number":     "v.plate_number",
	"manufacture_year": "v.manufacture_year",
	"created_at":       "v.created_at",
	"updated_at":       "v.updated_at",
}

// nowNaiveUTC ...
func nowNaiveUTC() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), now.Nanosecond(), time.UTC)
}

// isVehicleInUseNow ...
func (m VehicleModel) isVehicleInUseNow(ctx context.Context, vehicleID uuid.UUID, nowNaive time.Time) (bool, error) {
	q := `
SELECT 1
FROM sc_assets.vehicle_usages u
WHERE u.vehicle_id = $1
  AND u.start_time <= $2
  AND (u.end_time IS NULL OR u.end_time > $2)
LIMIT 1`

	var x int
	err := db.GetDB().Db.QueryRowContext(ctx, q, vehicleID, nowNaive).Scan(&x)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// inUseMapNow ...
func (m VehicleModel) inUseMapNow(ctx context.Context, ids []uuid.UUID, nowNaive time.Time) (map[uuid.UUID]bool, error) {
	out := map[uuid.UUID]bool{}
	if len(ids) == 0 {
		return out, nil
	}

	args := []interface{}{nowNaive}
	ph := make([]string, 0, len(ids))
	for i := range ids {
		args = append(args, ids[i])
		ph = append(ph, fmt.Sprintf("$%d", i+2))
	}

	q := `
SELECT DISTINCT u.vehicle_id
FROM sc_assets.vehicle_usages u
WHERE u.start_time <= $1
  AND (u.end_time IS NULL OR u.end_time > $1)
  AND u.vehicle_id IN (` + strings.Join(ph, ",") + `)`

	rows, err := db.GetDB().Db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

// GetOne ...
func (m VehicleModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Vehicle, error) {
	key := utils.DetailKey(vehiclePrefixDetail, id)

	var one responses.Vehicle
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		n := nowNaiveUTC()
		inUse, err := m.isVehicleInUseNow(ctx, one.ID, n)
		if err != nil {
			return responses.Vehicle{}, err
		}
		one.Available = !inUse
		return one, nil
	}

	q := `
SELECT
	v.id,
	v.company_id,
	v.office_id,
	v.kind,
	v.brand,
	v.model,
	v.plate_number,
	v.manufacture_year,
	v.color,
	v.active,
	TRUE AS available,
	v.updated_at,
	v.created_at,
	json_build_object('id', c.id, 'name', c.name) AS company,
	json_build_object('id', o.id, 'name', o.name) AS office
FROM sc_assets.vehicles v
JOIN sc_company.companies c ON c.id = v.company_id
LEFT JOIN sc_company.offices o ON o.id = v.office_id
WHERE v.id = $1
LIMIT 1`

	var list []responses.Vehicle
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.Vehicle{}, err
	}
	if len(list) == 0 {
		return responses.Vehicle{}, sql.ErrNoRows
	}

	n := nowNaiveUTC()
	inUse, err := m.isVehicleInUseNow(ctx, list[0].ID, n)
	if err != nil {
		return responses.Vehicle{}, err
	}
	list[0].Available = !inUse

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	return list[0], nil
}

// GetAll ...
func (m VehicleModel) GetAll(ctx context.Context, q responses.VehicleQuery) (items []responses.Vehicle, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(
			fmt.Sprintf("(v.brand ILIKE $%d OR v.model ILIKE $%d OR v.plate_number ILIKE $%d)", len(args)+1, len(args)+2, len(args)+3),
			"%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if q.CompanyID != nil {
		add(fmt.Sprintf("v.company_id = $%d", len(args)+1), *q.CompanyID)
	}
	if q.OfficeID != nil {
		add(fmt.Sprintf("v.office_id = $%d", len(args)+1), *q.OfficeID)
	}
	if s := strings.TrimSpace(q.Kind); s != "" {
		add(fmt.Sprintf("v.kind = $%d", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(q.Brand); s != "" {
		add(fmt.Sprintf("v.brand ILIKE $%d", len(args)+1), "%"+s+"%")
	}
	if s := strings.TrimSpace(q.Plate); s != "" {
		add(fmt.Sprintf("v.plate_number ILIKE $%d", len(args)+1), "%"+s+"%")
	}
	if q.Active != nil {
		add(fmt.Sprintf("v.active = $%d", len(args)+1), *q.Active)
	}
	if q.FromYear != nil {
		add(fmt.Sprintf("v.manufacture_year >= $%d", len(args)+1), *q.FromYear)
	}
	if q.ToYear != nil {
		add(fmt.Sprintf("v.manufacture_year <= $%d", len(args)+1), *q.ToYear)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}

	companyIDPart := ""
	if q.CompanyID != nil {
		companyIDPart = q.CompanyID.String()
	}
	officeIDPart := ""
	if q.OfficeID != nil {
		officeIDPart = q.OfficeID.String()
	}
	activePart := ""
	if q.Active != nil {
		if *q.Active {
			activePart = "1"
		} else {
			activePart = "0"
		}
	}
	fromYearPart := ""
	if q.FromYear != nil {
		fromYearPart = fmt.Sprintf("%d", *q.FromYear)
	}
	toYearPart := ""
	if q.ToYear != nil {
		toYearPart = fmt.Sprintf("%d", *q.ToYear)
	}

	kList := utils.ListKey(
		vehiclePrefixList,
		strings.TrimSpace(q.Search),
		companyIDPart,
		officeIDPart,
		strings.TrimSpace(q.Kind),
		strings.TrimSpace(q.Brand),
		strings.TrimSpace(q.Plate),
		activePart,
		fromYearPart,
		toYearPart,
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	)
	kCount := utils.CountListKey(
		vehiclePrefixList,
		strings.TrimSpace(q.Search),
		companyIDPart,
		officeIDPart,
		strings.TrimSpace(q.Kind),
		strings.TrimSpace(q.Brand),
		strings.TrimSpace(q.Plate),
		activePart,
		fromYearPart,
		toYearPart,
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
SELECT COUNT(1)
FROM sc_assets.vehicles v
JOIN sc_company.companies c ON c.id = v.company_id
LEFT JOIN sc_company.offices o ON o.id = v.office_id` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortVehicleCols, "v.created_at")

	var cached struct {
		Items []responses.Vehicle
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		n := nowNaiveUTC()
		ids := make([]uuid.UUID, 0, len(cached.Items))
		for i := range cached.Items {
			ids = append(ids, cached.Items[i].ID)
		}
		inUse, err := m.inUseMapNow(ctx, ids, n)
		if err != nil {
			return nil, meta, err
		}
		for i := range cached.Items {
			cached.Items[i].Available = !inUse[cached.Items[i].ID]
		}
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
	v.id,
	v.company_id,
	v.office_id,
	v.kind,
	v.brand,
	v.model,
	v.plate_number,
	v.manufacture_year,
	v.color,
	v.active,
	TRUE AS available,
	v.updated_at,
	v.created_at,
	json_build_object('id', c.id, 'name', c.name) AS company,
	json_build_object('id', o.id, 'name', o.name) AS office
FROM sc_assets.vehicles v
JOIN sc_company.companies c ON c.id = v.company_id
LEFT JOIN sc_company.offices o ON o.id = v.office_id` + ws +
		" ORDER BY " + col + " " + dir +
		" LIMIT " + fmt.Sprint(limit) +
		" OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	n := nowNaiveUTC()
	ids := make([]uuid.UUID, 0, len(items))
	for i := range items {
		ids = append(ids, items[i].ID)
	}
	inUse, err := m.inUseMapNow(ctx, ids, n)
	if err != nil {
		return nil, meta, err
	}
	for i := range items {
		items[i].Available = !inUse[items[i].ID]
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Vehicle
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
