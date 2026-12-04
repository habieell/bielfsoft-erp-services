package models

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/assets/responses"
	"example.com/jkerp/erp/backend/utils"
)

// VehicleUsageModel ...
type VehicleUsageModel struct{ Cache utils.Cache }

// NewVehicleUsageModel ...
func NewVehicleUsageModel(cache utils.Cache) *VehicleUsageModel {
	return &VehicleUsageModel{Cache: cache}
}

const (
	vehicleUsagePrefixDetail = "vehicle-usage"
	vehicleUsagePrefixList   = "vehicle-usages"
)

var sortVehicleUsageCols = map[string]string{
	"start_time": "u.start_time",
	"end_time":   "u.end_time",
	"created_at": "u.created_at",
	"updated_at": "u.updated_at",
}

// GetOne ...
func (m VehicleUsageModel) GetOne(ctx context.Context, id uuid.UUID) (responses.VehicleUsage, error) {
	key := utils.DetailKey(vehicleUsagePrefixDetail, id)

	var one responses.VehicleUsage
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		now := time.Now()
		nowNaive := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), now.Nanosecond(), time.UTC)

		activeNow := !nowNaive.Before(one.StartTime) && (one.EndTime == nil || nowNaive.Before(*one.EndTime))
		one.Available = !activeNow

		return one, nil
	}

	q := `
SELECT
	u.id,
	u.vehicle_id,
	u.user_id,
	u.driver_id,
	u.business_trip_id,
	u.purpose,
	u.origin,
	u.destination,
	u.start_time,
	u.end_time,
	u.odometer_start,
	u.odometer_end,
	u.updated_at,
	u.created_at,
	json_build_object(
		'id', v.id,
		'kind', v.kind,
		'brand', v.brand,
		'model', v.model,
		'plate_number', v.plate_number
	) AS vehicle,
	CASE
		WHEN usr.id IS NULL THEN NULL
		ELSE json_build_object(
			'id', usr.id,
			'nip', usr.nip,
			'first_name', usr.first_name,
			'last_name', usr.last_name
		)
	END AS user_json,
	CASE
		WHEN drv.id IS NULL THEN NULL
		ELSE json_build_object(
			'id', drv.id,
			'nip', drv.nip,
			'first_name', drv.first_name,
			'last_name', drv.last_name
		)
	END AS driver_json,
	CASE
		WHEN r.id IS NULL THEN NULL
		ELSE json_build_object(
			'id', r.id,
			'note', r.note,
			'start_date', r.start_date,
			'end_date', r.end_date
		)
	END AS business_trip
FROM sc_assets.vehicle_usages u
JOIN sc_assets.vehicles v ON v.id = u.vehicle_id
LEFT JOIN sc_user.users usr ON usr.id = u.user_id
LEFT JOIN sc_user.users drv ON drv.id = u.driver_id
LEFT JOIN sc_attendance.requests r ON r.id = u.business_trip_id
WHERE u.id = $1
LIMIT 1`

	var list []responses.VehicleUsage
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.VehicleUsage{}, err
	}
	if len(list) == 0 {
		return responses.VehicleUsage{}, sql.ErrNoRows
	}

	now := time.Now()
	nowNaive := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), now.Nanosecond(), time.UTC)

	usage := list[0]
	activeNow := !nowNaive.Before(usage.StartTime) && (usage.EndTime == nil || nowNaive.Before(*usage.EndTime))
	usage.Available = !activeNow

	_ = m.Cache.SetJSON(ctx, key, usage, utils.WithJitter(120*time.Second, 20))

	return usage, nil
}

// GetAll ...
func (m VehicleUsageModel) GetAll(ctx context.Context, q responses.VehicleUsageQuery) (items []responses.VehicleUsage, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(
			fmt.Sprintf("(u.purpose ILIKE $%d OR u.origin ILIKE $%d OR u.destination ILIKE $%d OR v.plate_number ILIKE $%d OR v.brand ILIKE $%d OR v.model ILIKE $%d)",
				len(args)+1, len(args)+2, len(args)+3, len(args)+4, len(args)+5, len(args)+6),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if q.VehicleID != nil {
		add(fmt.Sprintf("u.vehicle_id = $%d", len(args)+1), *q.VehicleID)
	}
	if q.UserID != nil {
		add(fmt.Sprintf("u.user_id = $%d", len(args)+1), *q.UserID)
	}
	if q.BusinessTripID != nil {
		add(fmt.Sprintf("u.business_trip_id = $%d", len(args)+1), *q.BusinessTripID)
	}
	if q.CompanyID != nil {
		add(fmt.Sprintf("v.company_id = $%d", len(args)+1), *q.CompanyID)
	}
	if q.OfficeID != nil {
		add(fmt.Sprintf("v.office_id = $%d", len(args)+1), *q.OfficeID)
	}
	if q.FromStartTime != nil {
		add(fmt.Sprintf("u.start_time >= $%d", len(args)+1), *q.FromStartTime)
	}
	if q.ToStartTime != nil {
		add(fmt.Sprintf("u.start_time <= $%d", len(args)+1), *q.ToStartTime)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}

	vehicleIDPart := ""
	if q.VehicleID != nil {
		vehicleIDPart = q.VehicleID.String()
	}
	userIDPart := ""
	if q.UserID != nil {
		userIDPart = q.UserID.String()
	}
	btIDPart := ""
	if q.BusinessTripID != nil {
		btIDPart = q.BusinessTripID.String()
	}
	companyIDPart := ""
	if q.CompanyID != nil {
		companyIDPart = q.CompanyID.String()
	}
	officeIDPart := ""
	if q.OfficeID != nil {
		officeIDPart = q.OfficeID.String()
	}
	fromTimePart := ""
	if q.FromStartTime != nil {
		fromTimePart = q.FromStartTime.Format(time.RFC3339Nano)
	}
	toTimePart := ""
	if q.ToStartTime != nil {
		toTimePart = q.ToStartTime.Format(time.RFC3339Nano)
	}

	kList := utils.ListKey(
		vehicleUsagePrefixList,
		strings.TrimSpace(q.Search),
		vehicleIDPart,
		userIDPart,
		btIDPart,
		companyIDPart,
		officeIDPart,
		fromTimePart,
		toTimePart,
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	)
	kCount := utils.CountListKey(
		vehicleUsagePrefixList,
		strings.TrimSpace(q.Search),
		vehicleIDPart,
		userIDPart,
		btIDPart,
		companyIDPart,
		officeIDPart,
		fromTimePart,
		toTimePart,
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
SELECT COUNT(1)
FROM sc_assets.vehicle_usages u
JOIN sc_assets.vehicles v ON v.id = u.vehicle_id` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortVehicleUsageCols, "u.start_time")

	var cached struct {
		Items []responses.VehicleUsage
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		now := time.Now()
		nowNaive := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), now.Nanosecond(), time.UTC)

		for i := range cached.Items {
			activeNow := !nowNaive.Before(cached.Items[i].StartTime) && (cached.Items[i].EndTime == nil || nowNaive.Before(*cached.Items[i].EndTime))
			cached.Items[i].Available = !activeNow
		}

		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
	u.id,
	u.vehicle_id,
	u.user_id,
	u.driver_id,
	u.business_trip_id,
	u.purpose,
	u.origin,
	u.destination,
	u.start_time,
	u.end_time,
	u.odometer_start,
	u.odometer_end,
	u.updated_at,
	u.created_at,
	json_build_object(
		'id', v.id,
		'kind', v.kind,
		'brand', v.brand,
		'model', v.model,
		'plate_number', v.plate_number
	) AS vehicle,
	CASE
		WHEN usr.id IS NULL THEN NULL
		ELSE json_build_object(
			'id', usr.id,
			'nip', usr.nip,
			'first_name', usr.first_name,
			'last_name', usr.last_name
		)
	END AS user_json,
	CASE
		WHEN drv.id IS NULL THEN NULL
		ELSE json_build_object(
			'id', drv.id,
			'nip', drv.nip,
			'first_name', drv.first_name,
			'last_name', drv.last_name
		)
	END AS driver_json,
	CASE
		WHEN r.id IS NULL THEN NULL
		ELSE json_build_object(
			'id', r.id,
			'note', r.note,
			'start_date', r.start_date,
			'end_date', r.end_date
		)
	END AS business_trip
FROM sc_assets.vehicle_usages u
JOIN sc_assets.vehicles v ON v.id = u.vehicle_id
LEFT JOIN sc_user.users usr ON usr.id = u.user_id
LEFT JOIN sc_user.users drv ON drv.id = u.driver_id
LEFT JOIN sc_attendance.requests r ON r.id = u.business_trip_id` + ws +
		" ORDER BY " + col + " " + dir +
		" LIMIT " + fmt.Sprint(limit) +
		" OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	now := time.Now()
	nowNaive := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), now.Nanosecond(), time.UTC)

	for i := range items {
		activeNow := !nowNaive.Before(items[i].StartTime) && (items[i].EndTime == nil || nowNaive.Before(*items[i].EndTime))
		items[i].Available = !activeNow
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.VehicleUsage
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}

// GetAvailability ...
func (m VehicleUsageModel) GetAvailability(ctx context.Context, q responses.VehicleAvailabilityQuery) (items []responses.VehicleAvailability, meta utils.PageMeta, err error) {
	if q.Page <= 0 || q.PerPage <= 0 {
		q.Page = 0
		q.PerPage = 0
	}

	wheres := []string{"v.active = TRUE"}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if q.VehicleID != nil {
		add(fmt.Sprintf("v.id = $%d", len(args)+1), *q.VehicleID)
	}
	if q.CompanyID != nil {
		add(fmt.Sprintf("v.company_id = $%d", len(args)+1), *q.CompanyID)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	sqlCount := `
SELECT COUNT(1)
FROM sc_assets.vehicles v
JOIN sc_company.companies c ON c.id = v.company_id
LEFT JOIN sc_company.offices o ON o.id = v.office_id
` + ws

	var total int64
	if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
		return nil, meta, err
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage,
	})
	if total == 0 {
		return []responses.VehicleAvailability{}, meta, nil
	}

	argsVeh := make([]interface{}, len(args))
	copy(argsVeh, args)
	argsVeh = append(argsVeh, limit, offset)

	sqlVehicles := `
SELECT
	v.id AS vehicle_id,
	json_build_object(
		'id', v.id,
		'kind', v.kind,
		'brand', v.brand,
		'model', v.model,
		'plate_number', v.plate_number
	) AS vehicle,
	json_build_object(
		'id', c.id,
		'name', c.name
	) AS company,
	json_build_object(
		'id', o.id,
		'name', o.name
	) AS office
FROM sc_assets.vehicles v
JOIN sc_company.companies c ON c.id = v.company_id
LEFT JOIN sc_company.offices o ON o.id = v.office_id
` + ws +
		" ORDER BY c.name, o.name, v.brand, v.model, v.plate_number" +
		" LIMIT $" + fmt.Sprint(len(argsVeh)-1) +
		" OFFSET $" + fmt.Sprint(len(argsVeh))

	type vehRow struct {
		VehicleID uuid.UUID        `db:"vehicle_id"`
		Vehicle   *json.RawMessage `db:"vehicle"`
		Company   *json.RawMessage `db:"company"`
		Office    *json.RawMessage `db:"office"`
	}

	var vrows []vehRow
	if _, err = db.GetDB().Select(&vrows, sqlVehicles, argsVeh...); err != nil {
		return nil, meta, err
	}
	if len(vrows) == 0 {
		return []responses.VehicleAvailability{}, meta, nil
	}

	items = make([]responses.VehicleAvailability, 0, len(vrows))
	byVehicle := map[uuid.UUID]*responses.VehicleAvailability{}

	for _, r := range vrows {
		av := responses.VehicleAvailability{
			VehicleID:  r.VehicleID,
			Vehicle:    r.Vehicle,
			Company:    r.Company,
			Office:     r.Office,
			Available:  true,
			Usages:     []responses.VehicleAvailabilityUsage{},
			PeriodFrom: q.StartTime,
			PeriodTo:   q.EndTime,
		}
		items = append(items, av)
		byVehicle[r.VehicleID] = &items[len(items)-1]
	}

	ids := make([]uuid.UUID, 0, len(vrows))
	for _, r := range vrows {
		ids = append(ids, r.VehicleID)
	}

	placeholders := make([]string, 0, len(ids))
	argsUsage := []interface{}{}

	for i := range ids {
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
		argsUsage = append(argsUsage, ids[i])
	}

	sqlUsage := `
SELECT
	u.id AS usage_id,
	u.vehicle_id,
	u.purpose,
	u.start_time,
	u.end_time,
	CASE
		WHEN usr.id IS NULL THEN NULL
		ELSE json_build_object(
			'id', usr.id,
			'nip', usr.nip,
			'first_name', usr.first_name,
			'last_name', usr.last_name
		)
	END AS user_json,
	CASE
		WHEN drv.id IS NULL THEN NULL
		ELSE json_build_object(
			'id', drv.id,
			'nip', drv.nip,
			'first_name', drv.first_name,
			'last_name', drv.last_name
		)
	END AS driver_json,
	CASE
		WHEN r.id IS NULL THEN NULL
		ELSE json_build_object(
			'id', r.id,
			'note', r.note,
			'start_date', r.start_date,
			'end_date', r.end_date
		)
	END AS business_trip
FROM sc_assets.vehicle_usages u
LEFT JOIN sc_user.users usr ON usr.id = u.user_id
LEFT JOIN sc_user.users drv ON drv.id = u.driver_id
LEFT JOIN sc_attendance.requests r ON r.id = u.business_trip_id
WHERE u.vehicle_id IN (` + strings.Join(placeholders, ",") + `)
`

	if q.FilterByPeriod {
		sqlUsage += fmt.Sprintf("  AND u.start_time < $%d", len(argsUsage)+1)
		argsUsage = append(argsUsage, q.EndTime)

		sqlUsage += fmt.Sprintf("  AND (u.end_time IS NULL OR u.end_time > $%d)", len(argsUsage)+1)
		argsUsage = append(argsUsage, q.StartTime)

		sqlUsage += " ORDER BY u.start_time"
	} else {
		sqlUsage += " ORDER BY u.start_time DESC"
	}

	type usageRow struct {
		UsageID      *uuid.UUID       `db:"usage_id"`
		VehicleID    uuid.UUID        `db:"vehicle_id"`
		Purpose      *string          `db:"purpose"`
		StartTime    *time.Time       `db:"start_time"`
		EndTime      *time.Time       `db:"end_time"`
		User         *json.RawMessage `db:"user_json"`
		Driver       *json.RawMessage `db:"driver_json"`
		BusinessTrip *json.RawMessage `db:"business_trip"`
	}

	var urows []usageRow
	if _, err = db.GetDB().Select(&urows, sqlUsage, argsUsage...); err != nil {
		return nil, meta, err
	}

	now := time.Now()
	nowNaive := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), now.Nanosecond(), time.UTC)

	for _, r := range urows {
		va, ok := byVehicle[r.VehicleID]
		if !ok {
			continue
		}
		if r.UsageID == nil || r.StartTime == nil {
			continue
		}

		inUseNow := !nowNaive.Before(*r.StartTime) && (r.EndTime == nil || nowNaive.Before(*r.EndTime))

		slot := responses.VehicleAvailabilityUsage{
			ID:           r.UsageID,
			Purpose:      r.Purpose,
			StartTime:    r.StartTime,
			EndTime:      r.EndTime,
			InUseNow:     inUseNow,
			User:         r.User,
			Driver:       r.Driver,
			BusinessTrip: r.BusinessTrip,
		}
		va.Usages = append(va.Usages, slot)

		if q.FilterByPeriod {
			overlaps := r.StartTime.Before(q.EndTime) && (r.EndTime == nil || r.EndTime.After(q.StartTime))
			if overlaps {
				va.Available = false
			}
		} else {
			if inUseNow {
				va.Available = false
			}
		}
	}

	return items, meta, nil
}
