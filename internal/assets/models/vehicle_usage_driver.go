package models

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/assets/responses"
	"example.com/jkerp/erp/backend/utils"
)

var sortVehicleUsageDriverCols = map[string]string{
	"first_name":  "u.first_name",
	"nip":         "u.nip",
	"created_at":  "u.created_at",
	"updated_at":  "u.updated_at",
	"employee_id": "u.id",
}

const (
	vehicleUsageDriverPrefixList = "vehicle-usage-drivers"
)

// GetDrivers ...
func (m VehicleUsageModel) GetDrivers(ctx context.Context, q responses.VehicleUsageDriverQuery) (items []responses.VehicleUsageDriverRow, meta utils.PageMeta, err error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PerPage <= 0 {
		q.PerPage = 10
	}

	if q.Sort == "" {
		q.Sort = "first_name"
	}
	if q.Order == "" {
		q.Order = "asc"
	}

	if q.EndSecond <= 0 {
		q.EndSecond = 86400
	}
	if q.StartSecond < 0 {
		q.StartSecond = 0
	}
	if q.EndSecond > 86400 {
		q.EndSecond = 86400
	}

	wheres := []string{
		"ct.status = 'ACTIVE'::sc_contract.contract_status",
		"ct.office_id = $1",
		"p.name ILIKE '%driver%'",
	}
	args := []interface{}{q.OfficeID}

	if s := strings.TrimSpace(q.Search); s != "" {
		args = append(args, s)
		i := len(args)
		wheres = append(wheres, fmt.Sprintf(`(
			u.nip ILIKE '%%' || $%d || '%%'
			OR u.first_name ILIKE '%%' || $%d || '%%'
			OR COALESCE(u.last_name, '') ILIKE '%%' || $%d || '%%'
			OR COALESCE(u.nickname, '') ILIKE '%%' || $%d || '%%'
		)`, i, i, i, i))
	}

	ws := " WHERE " + strings.Join(wheres, " AND ")

	timeKey := fmt.Sprintf("%d-%d", q.StartSecond, q.EndSecond)

	kCount := utils.CountListKey(
		vehicleUsageDriverPrefixList,
		q.OfficeID.String(),
		strings.TrimSpace(q.Search),
		timeKey,
		q.StartDate.Format("2006-01-02"),
		q.EndDate.Format("2006-01-02"),
	)
	kList := utils.ListKey(
		vehicleUsageDriverPrefixList,
		q.OfficeID.String(),
		strings.TrimSpace(q.Search),
		timeKey,
		q.StartDate.Format("2006-01-02"),
		q.EndDate.Format("2006-01-02"),
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
SELECT COUNT(1)
FROM (
  SELECT DISTINCT u.id
  FROM sc_contract.contracts ct
  JOIN sc_user.users u ON u.id = ct.user_id
  JOIN sc_company.positions p ON p.id = ct.position_id
` + ws + `
) x`
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortVehicleUsageDriverCols, "u.first_name")

	var cached struct {
		Items []responses.VehicleUsageDriverRow
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		items = cached.Items
		meta = cached.Meta
	} else {
		sqlList := `
SELECT DISTINCT
  u.id,
  u.nip,
  u.first_name,
  u.last_name,
  u.nickname,
  u.photo_url
FROM sc_contract.contracts ct
JOIN sc_user.users u ON u.id = ct.user_id
JOIN sc_company.positions p ON p.id = ct.position_id
` + ws + `
ORDER BY ` + col + ` ` + dir + `
LIMIT $` + fmt.Sprint(len(args)+1) + ` OFFSET $` + fmt.Sprint(len(args)+2)

		argsList := make([]interface{}, 0, len(args)+2)
		argsList = append(argsList, args...)
		argsList = append(argsList, limit, offset)

		rows, qerr := db.GetDB().Db.QueryContext(ctx, sqlList, argsList...)
		if qerr != nil {
			return nil, meta, qerr
		}
		defer func() { _ = rows.Close() }()

		items = []responses.VehicleUsageDriverRow{}
		for rows.Next() {
			var it responses.VehicleUsageDriverRow
			if err = rows.Scan(&it.ID, &it.NIP, &it.FirstName, &it.LastName, &it.Nickname, &it.PhotoURL); err != nil {
				return nil, meta, err
			}
			it.Availability = []responses.DriverAvailabilityDay{}
			items = append(items, it)
		}
		if err = rows.Err(); err != nil {
			return nil, meta, err
		}

		_ = m.Cache.SetJSON(ctx, kList, struct {
			Items []responses.VehicleUsageDriverRow
			Meta  utils.PageMeta
		}{items, meta}, utils.WithJitter(10*time.Second, 5))
	}

	if len(items) == 0 {
		return []responses.VehicleUsageDriverRow{}, meta, nil
	}

	driverIDs := make([]uuid.UUID, 0, len(items))
	driverIdx := map[uuid.UUID]int{}
	dayIdx := make(map[uuid.UUID]map[string]int, len(items))

	for i := range items {
		driverIDs = append(driverIDs, items[i].ID)
		driverIdx[items[i].ID] = i

		items[i].Availability = []responses.DriverAvailabilityDay{}
		dmap := map[string]int{}

		d := time.Date(q.StartDate.Year(), q.StartDate.Month(), q.StartDate.Day(), 0, 0, 0, 0, time.UTC)
		end := time.Date(q.EndDate.Year(), q.EndDate.Month(), q.EndDate.Day(), 0, 0, 0, 0, time.UTC)

		for !d.After(end) {
			ds := d.Format("2006-01-02")
			items[i].Availability = append(items[i].Availability, responses.DriverAvailabilityDay{
				Date:      ds,
				Available: true,
				Busy:      []responses.DriverBusySlot{},
			})
			dmap[ds] = len(items[i].Availability) - 1
			d = d.AddDate(0, 0, 1)
		}

		dayIdx[items[i].ID] = dmap
	}

	usageSQL := `
WITH days AS (
  SELECT generate_series($2::date, $3::date, interval '1 day')::date AS day
),
drivers AS (
  SELECT unnest($1::uuid[]) AS driver_id
),
matrix AS (
  SELECT
    drivers.driver_id,
    days.day,
    (days.day::timestamp AT TIME ZONE 'UTC') AS day_start,
    ((days.day::timestamp + interval '1 day') AT TIME ZONE 'UTC') AS day_end,
    ((days.day::timestamp + make_interval(secs => $4)) AT TIME ZONE 'UTC') AS win_start,
    ((days.day::timestamp + make_interval(secs => $5)) AT TIME ZONE 'UTC') AS win_end
  FROM drivers
  CROSS JOIN days
),
vu_norm AS (
  SELECT
    vu.*,
    CASE
      WHEN pg_typeof(vu.start_time) = 'timestamp without time zone'::regtype THEN (vu.start_time AT TIME ZONE 'UTC')
      ELSE vu.start_time
    END AS start_utc,
    CASE
      WHEN vu.end_time IS NULL THEN NULL
      WHEN pg_typeof(vu.end_time) = 'timestamp without time zone'::regtype THEN (vu.end_time AT TIME ZONE 'UTC')
      ELSE vu.end_time
    END AS end_utc
  FROM sc_assets.vehicle_usages vu
)
SELECT
  m.driver_id,
  m.day,
  vu.id AS usage_id,
  vu.vehicle_id,
  vu.purpose,
  vu.start_time AS usage_start,
  vu.end_time AS usage_end,
  (
    tstzrange(vu.start_utc, COALESCE(vu.end_utc, 'infinity'::timestamptz), '[)')
    &&
    tstzrange(m.win_start, m.win_end, '[)')
  ) AS is_conflict
FROM matrix m
JOIN vu_norm vu
  ON vu.driver_id = m.driver_id
WHERE vu.start_utc < m.day_end
  AND COALESCE(vu.end_utc, 'infinity'::timestamptz) > m.day_start
ORDER BY m.driver_id, m.day, vu.start_utc
`

	rows, qerr := db.GetDB().Db.QueryContext(
		ctx,
		usageSQL,
		pq.Array(driverIDs),
		q.StartDate.Format("2006-01-02"),
		q.EndDate.Format("2006-01-02"),
		q.StartSecond,
		q.EndSecond,
	)
	if qerr != nil {
		return nil, meta, qerr
	}
	defer func() { _ = rows.Close() }()

	now := time.Now()
	nowNaive := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), now.Nanosecond(), time.UTC)

	for rows.Next() {
		var did uuid.UUID
		var day time.Time
		var usageID uuid.UUID
		var vehicleID uuid.UUID
		var purpose *string
		var usageStart time.Time
		var usageEnd *time.Time
		var isConflict bool

		if err = rows.Scan(&did, &day, &usageID, &vehicleID, &purpose, &usageStart, &usageEnd, &isConflict); err != nil {
			return nil, meta, err
		}

		i, ok := driverIdx[did]
		if !ok {
			continue
		}

		ds := day.Format("2006-01-02")
		j, ok := dayIdx[did][ds]
		if !ok {
			continue
		}

		var endStr *string
		if usageEnd != nil {
			s := usageEnd.UTC().Format(time.RFC3339)
			endStr = &s
		}

		isDone := usageEnd != nil && !usageEnd.UTC().After(nowNaive)

		items[i].Availability[j].Busy = append(items[i].Availability[j].Busy, responses.DriverBusySlot{
			UsageID:   usageID,
			VehicleID: vehicleID,
			Purpose:   purpose,
			StartTime: usageStart.UTC().Format(time.RFC3339),
			EndTime:   endStr,
			IsDone:    isDone,
		})

		if isConflict {
			items[i].Availability[j].Available = false
		}
	}

	if err = rows.Err(); err != nil {
		return nil, meta, err
	}

	return items, meta, nil
}
