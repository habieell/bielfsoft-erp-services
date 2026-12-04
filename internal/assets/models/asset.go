package models

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	assetpayload "example.com/jkerp/erp/backend/internal/assets/payloads"
	assetresp "example.com/jkerp/erp/backend/internal/assets/responses"
	"example.com/jkerp/erp/backend/utils"
)

type AssetModel struct{ Cache utils.Cache }

func NewAssetModel(cache utils.Cache) *AssetModel {
	return &AssetModel{Cache: cache}
}

const (
	assetPrefixDetail = "asset"
	assetPrefixList   = "assets"
)

var sortAssetCols = map[string]string{
	"asset_code":     "a.asset_code",
	"name":           "a.name",
	"tracking_mode":  "a.tracking_mode",
	"condition":      "a.condition",
	"quantity_total": "a.quantity_total",
	"created_at":     "a.created_at",
	"updated_at":     "a.updated_at",
}

func (m AssetModel) GetOne(ctx context.Context, id uuid.UUID) (assetresp.Asset, error) {
	key := utils.DetailKey(assetPrefixDetail, id)

	var one assetresp.Asset
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
SELECT
	a.id,
	a.category_id,
	json_build_object(
		'id', ac.id,
		'company_id', ac.company_id,
		'office_id', ac.office_id,
		'name', ac.name,
		'description', ac.description,
		'is_active', ac.is_active
	) AS category,
	json_build_object(
		'id', c.id,
		'name', c.name
	) AS company,
	json_build_object(
		'id', o.id,
		'name', o.name
	) AS office,
	a.tracking_mode,
	a.asset_code,
	a.serial_number,
	a.name,
	a.brand,
	a.model,
	a.description,
	a.condition,
	a.quantity_total,
	COALESCE(ast.quantity_assigned, 0) AS quantity_assigned,
	GREATEST(a.quantity_total - COALESCE(ast.quantity_assigned, 0), 0) AS quantity_available,
	COALESCE(ast.quantity_assigned, 0) < a.quantity_total AS available,
	a.purchase_date,
	a.purchase_price,
	a.currency_code,
	a.warranty_expiry,
	a.supplier_name,
	(
		SELECT COALESCE(json_agg(x ORDER BY x.assigned_date DESC, x.created_at DESC), '[]'::json)
		FROM (
			SELECT
				aa.id,
				aa.asset_id,
				aa.assignee_user_id,
				aa.assigned_place,
				aa.assigned_date,
				aa.expected_return_date,
				aa.returned_date,
				aa.quantity,
				aa.condition_on_assign,
				aa.condition_on_return,
				aa.status,
				aa.notes,
				aa.created_at,
				aa.updated_at,
				CASE
					WHEN aa.assignee_user_id IS NULL THEN NULL
					ELSE (
						SELECT row_to_json(u)
						FROM (
							SELECT
								us.id,
								us.auth_id,
								us.nip,
								us.first_name,
								us.last_name,
								us.nickname
							FROM sc_user.users us
							WHERE us.id = aa.assignee_user_id
							LIMIT 1
						) u
					)
				END AS assignee
			FROM sc_assets.asset_assignments aa
			WHERE aa.asset_id = a.id
			  AND aa.status = 'ACTIVE'
		) x
	) AS active_assignments,
	(
		SELECT COALESCE(json_agg(f ORDER BY f.created_at DESC, f.id DESC), '[]'::json)
		FROM (
			SELECT
				af.id,
				af.asset_id,
				af.file_type,
				af.file_name,
				af.file_url,
				af.description,
				af.created_at,
				af.updated_at
			FROM sc_assets.asset_files af
			WHERE af.asset_id = a.id
		) f
	) AS files,
	a.updated_at,
	a.created_at
FROM sc_assets.assets a
JOIN sc_assets.asset_categories ac ON ac.id = a.category_id
JOIN sc_company.companies c ON c.id = ac.company_id
JOIN sc_company.offices o ON o.id = ac.office_id
LEFT JOIN LATERAL (
	SELECT COALESCE(SUM(aa.quantity), 0) AS quantity_assigned
	FROM sc_assets.asset_assignments aa
	WHERE aa.asset_id = a.id
	  AND aa.status = 'ACTIVE'
) ast ON TRUE
WHERE a.id = $1
LIMIT 1
`

	var list []assetresp.Asset
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return assetresp.Asset{}, err
	}
	if len(list) == 0 {
		return assetresp.Asset{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120000000000, 20))
	return list[0], nil
}

func (m AssetModel) GetAll(ctx context.Context, qy assetresp.AssetQuery) (items []assetresp.Asset, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(
			fmt.Sprintf("(a.asset_code ILIKE $%d OR a.name ILIKE $%d OR COALESCE(a.serial_number,'') ILIKE $%d OR COALESCE(a.brand,'') ILIKE $%d OR COALESCE(a.model,'') ILIKE $%d)",
				len(args)+1, len(args)+2, len(args)+3, len(args)+4, len(args)+5),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if qy.CompanyID != nil {
		add(fmt.Sprintf("ac.company_id = $%d", len(args)+1), *qy.CompanyID)
	}
	if qy.OfficeID != nil {
		add(fmt.Sprintf("ac.office_id = $%d", len(args)+1), *qy.OfficeID)
	}
	if qy.CategoryID != nil {
		add(fmt.Sprintf("a.category_id = $%d", len(args)+1), *qy.CategoryID)
	}
	if s := strings.TrimSpace(qy.TrackingMode); s != "" {
		add(fmt.Sprintf("a.tracking_mode = $%d", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(qy.Condition); s != "" {
		add(fmt.Sprintf("a.condition = $%d", len(args)+1), strings.ToUpper(s))
	}
	if qy.Available != nil {
		if *qy.Available {
			add("COALESCE(ast.quantity_assigned, 0) < a.quantity_total")
		} else {
			add("COALESCE(ast.quantity_assigned, 0) >= a.quantity_total")
		}
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	kList := utils.ListKey(
		assetPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.CompanyID),
		utils.UUIDOrNil(qy.OfficeID),
		utils.UUIDOrNil(qy.CategoryID),
		strings.ToUpper(strings.TrimSpace(qy.TrackingMode)),
		strings.ToUpper(strings.TrimSpace(qy.Condition)),
		func() string {
			if qy.Available == nil {
				return ""
			}
			return strconv.FormatBool(*qy.Available)
		}(),
		strconv.Itoa(qy.Page),
		strconv.Itoa(qy.PerPage),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
	)
	kCount := utils.CountListKey(
		assetPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.CompanyID),
		utils.UUIDOrNil(qy.OfficeID),
		utils.UUIDOrNil(qy.CategoryID),
		strings.ToUpper(strings.TrimSpace(qy.TrackingMode)),
		strings.ToUpper(strings.TrimSpace(qy.Condition)),
		func() string {
			if qy.Available == nil {
				return ""
			}
			return strconv.FormatBool(*qy.Available)
		}(),
	)

	baseFrom := `
FROM sc_assets.assets a
JOIN sc_assets.asset_categories ac ON ac.id = a.category_id
JOIN sc_company.companies c ON c.id = ac.company_id
JOIN sc_company.offices o ON o.id = ac.office_id
LEFT JOIN LATERAL (
	SELECT COALESCE(SUM(aa.quantity), 0) AS quantity_assigned
	FROM sc_assets.asset_assignments aa
	WHERE aa.asset_id = a.id
	  AND aa.status = 'ACTIVE'
) ast ON TRUE
`

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) " + baseFrom + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45000000000, 10))
	}

	noPagination := qy.Page <= 0 && qy.PerPage <= 0

	page := qy.Page
	perPage := qy.PerPage
	if noPagination {
		page = 1
		if total > 0 {
			perPage = int(total)
		} else {
			perPage = 1
		}
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page:    page,
		PerPage: perPage,
		Sort:    qy.Sort,
		Order:   qy.Order,
	})

	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, sortAssetCols, "a.created_at")

	var cached struct {
		Items []assetresp.Asset
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	selectCols := `
a.id,
a.category_id,
json_build_object(
	'id', ac.id,
	'company_id', ac.company_id,
	'office_id', ac.office_id,
	'name', ac.name,
	'description', ac.description,
	'is_active', ac.is_active
) AS category,
json_build_object(
	'id', c.id,
	'name', c.name
) AS company,
json_build_object(
	'id', o.id,
	'name', o.name
) AS office,
a.tracking_mode,
a.asset_code,
a.serial_number,
a.name,
a.brand,
a.model,
a.description,
a.condition,
a.quantity_total,
COALESCE(ast.quantity_assigned, 0) AS quantity_assigned,
GREATEST(a.quantity_total - COALESCE(ast.quantity_assigned, 0), 0) AS quantity_available,
COALESCE(ast.quantity_assigned, 0) < a.quantity_total AS available,
a.purchase_date,
a.purchase_price,
a.currency_code,
a.warranty_expiry,
a.supplier_name,
(
	SELECT COALESCE(json_agg(x ORDER BY x.assigned_date DESC, x.created_at DESC), '[]'::json)
	FROM (
		SELECT
			aa.id,
			aa.asset_id,
			aa.assignee_user_id,
			aa.assigned_place,
			aa.assigned_date,
			aa.expected_return_date,
			aa.returned_date,
			aa.quantity,
			aa.condition_on_assign,
			aa.condition_on_return,
			aa.status,
			aa.notes,
			aa.created_at,
			aa.updated_at,
			CASE
				WHEN aa.assignee_user_id IS NULL THEN NULL
				ELSE (
					SELECT row_to_json(u)
					FROM (
						SELECT
							us.id,
							us.auth_id,
							us.nip,
							us.first_name,
							us.last_name,
							us.nickname
						FROM sc_user.users us
						WHERE us.id = aa.assignee_user_id
						LIMIT 1
					) u
				)
			END AS assignee
		FROM sc_assets.asset_assignments aa
		WHERE aa.asset_id = a.id
		  AND aa.status = 'ACTIVE'
	) x
) AS active_assignments,
(
	SELECT COALESCE(json_agg(f ORDER BY f.created_at DESC, f.id DESC), '[]'::json)
	FROM (
		SELECT
			af.id,
			af.asset_id,
			af.file_type,
			af.file_name,
			af.file_url,
			af.description,
			af.created_at,
			af.updated_at
		FROM sc_assets.asset_files af
		WHERE af.asset_id = a.id
	) f
) AS files,
a.updated_at,
a.created_at
`

	sqlList := "SELECT " + selectCols + baseFrom + ws + " ORDER BY " + col + " " + dir
	if !noPagination {
		sqlList += " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)
	}

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []assetresp.Asset
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30000000000, 10))

	return items, meta, nil
}

func (m AssetModel) Create(ctx context.Context, form assetpayload.CreateAssetForm) (uuid.UUID, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() { _ = utils.TxSafeRollback(tx) }()

	purchaseDate, err := utils.ParseDatePtr(form.PurchaseDate)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid_purchase_date")
	}

	warrantyExpiry, err := utils.ParseDatePtr(form.WarrantyExpiry)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid_warranty_expiry")
	}

	trackingMode := strings.ToUpper(strings.TrimSpace(form.TrackingMode))
	if trackingMode == "PER_UNIT" && form.QuantityTotal != 1 {
		return uuid.Nil, fmt.Errorf("per_unit_quantity_must_be_one")
	}

	var id uuid.UUID
	err = tx.QueryRowContext(ctx, `
		INSERT INTO sc_assets.assets (
			id,
			category_id,
			tracking_mode,
			asset_code,
			serial_number,
			name,
			brand,
			model,
			description,
			condition,
			quantity_total,
			purchase_date,
			purchase_price,
			currency_code,
			warranty_expiry,
			supplier_name,
			created_at,
			updated_at
		) VALUES (
			gen_random_uuid(),
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7,
			$8,
			$9,
			$10,
			$11,
			$12,
			$13,
			$14,
			$15,
			NOW(),
			NOW()
		)
		RETURNING id
	`,
		form.CategoryID,
		trackingMode,
		strings.TrimSpace(form.AssetCode),
		utils.StrPtrTrim(form.SerialNumber),
		strings.TrimSpace(form.Name),
		utils.StrPtrTrim(form.Brand),
		utils.StrPtrTrim(form.Model),
		utils.StrPtrTrim(form.Description),
		strings.ToUpper(strings.TrimSpace(form.Condition)),
		form.QuantityTotal,
		purchaseDate,
		form.PurchasePrice,
		utils.StrPtrUpper(form.CurrencyCode),
		warrantyExpiry,
		utils.StrPtrTrim(form.SupplierName),
	).Scan(&id)
	if err != nil {
		return uuid.Nil, err
	}

	if err := tx.Commit(); err != nil {
		return uuid.Nil, err
	}

	return id, nil
}

func (m AssetModel) Update(ctx context.Context, id uuid.UUID, form assetpayload.UpdateAssetForm) (int64, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = utils.TxSafeRollback(tx) }()

	var currentTrackingMode string
	var currentQty int
	err = tx.QueryRowContext(ctx, `
		SELECT tracking_mode, quantity_total
		FROM sc_assets.assets
		WHERE id = $1
		LIMIT 1
	`, id).Scan(&currentTrackingMode, &currentQty)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, sql.ErrNoRows
		}
		return 0, err
	}

	newTrackingMode := currentTrackingMode
	if form.TrackingMode != nil && strings.TrimSpace(*form.TrackingMode) != "" {
		newTrackingMode = strings.ToUpper(strings.TrimSpace(*form.TrackingMode))
	}

	newQty := currentQty
	if form.QuantityTotal != nil {
		newQty = *form.QuantityTotal
	}

	if newTrackingMode == "PER_UNIT" && newQty != 1 {
		return 0, fmt.Errorf("per_unit_quantity_must_be_one")
	}

	var assignedQty int
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(quantity), 0)
		FROM sc_assets.asset_assignments
		WHERE asset_id = $1
		  AND status = 'ACTIVE'
	`, id).Scan(&assignedQty); err != nil {
		return 0, err
	}
	if newQty < assignedQty {
		return 0, fmt.Errorf("quantity_total_less_than_assigned")
	}

	sets := []string{}
	args := []interface{}{}

	if form.CategoryID != nil {
		sets = append(sets, fmt.Sprintf("category_id = $%d", len(args)+1))
		args = append(args, *form.CategoryID)
	}
	if form.TrackingMode != nil {
		sets = append(sets, fmt.Sprintf("tracking_mode = $%d", len(args)+1))
		args = append(args, strings.ToUpper(strings.TrimSpace(*form.TrackingMode)))
	}
	if form.AssetCode != nil {
		sets = append(sets, fmt.Sprintf("asset_code = $%d", len(args)+1))
		args = append(args, strings.TrimSpace(*form.AssetCode))
	}
	if form.SerialNumber != nil {
		sets = append(sets, fmt.Sprintf("serial_number = $%d", len(args)+1))
		args = append(args, utils.StrPtrTrim(form.SerialNumber))
	}
	if form.Name != nil {
		sets = append(sets, fmt.Sprintf("name = $%d", len(args)+1))
		args = append(args, strings.TrimSpace(*form.Name))
	}
	if form.Brand != nil {
		sets = append(sets, fmt.Sprintf("brand = $%d", len(args)+1))
		args = append(args, utils.StrPtrTrim(form.Brand))
	}
	if form.Model != nil {
		sets = append(sets, fmt.Sprintf("model = $%d", len(args)+1))
		args = append(args, utils.StrPtrTrim(form.Model))
	}
	if form.Description != nil {
		sets = append(sets, fmt.Sprintf("description = $%d", len(args)+1))
		args = append(args, utils.StrPtrTrim(form.Description))
	}
	if form.Condition != nil {
		sets = append(sets, fmt.Sprintf("condition = $%d", len(args)+1))
		args = append(args, strings.ToUpper(strings.TrimSpace(*form.Condition)))
	}
	if form.QuantityTotal != nil {
		sets = append(sets, fmt.Sprintf("quantity_total = $%d", len(args)+1))
		args = append(args, *form.QuantityTotal)
	}
	if form.PurchaseDate != nil {
		purchaseDate, err := utils.ParseDatePtr(form.PurchaseDate)
		if err != nil {
			return 0, fmt.Errorf("invalid_purchase_date")
		}
		sets = append(sets, fmt.Sprintf("purchase_date = $%d", len(args)+1))
		args = append(args, purchaseDate)
	}
	if form.PurchasePrice != nil {
		sets = append(sets, fmt.Sprintf("purchase_price = $%d", len(args)+1))
		args = append(args, *form.PurchasePrice)
	}
	if form.CurrencyCode != nil {
		sets = append(sets, fmt.Sprintf("currency_code = $%d", len(args)+1))
		args = append(args, utils.StrPtrUpper(form.CurrencyCode))
	}
	if form.WarrantyExpiry != nil {
		warrantyExpiry, err := utils.ParseDatePtr(form.WarrantyExpiry)
		if err != nil {
			return 0, fmt.Errorf("invalid_warranty_expiry")
		}
		sets = append(sets, fmt.Sprintf("warranty_expiry = $%d", len(args)+1))
		args = append(args, warrantyExpiry)
	}
	if form.SupplierName != nil {
		sets = append(sets, fmt.Sprintf("supplier_name = $%d", len(args)+1))
		args = append(args, utils.StrPtrTrim(form.SupplierName))
	}

	if len(sets) == 0 {
		return 0, sql.ErrNoRows
	}

	sets = append(sets, "updated_at = NOW()")
	args = append(args, id)

	res, err := tx.ExecContext(ctx,
		`UPDATE sc_assets.assets SET `+strings.Join(sets, ", ")+` WHERE id = $`+fmt.Sprint(len(args)),
		args...,
	)
	if err != nil {
		return 0, err
	}

	aff, _ := res.RowsAffected()
	if aff == 0 {
		return 0, sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return aff, nil
}

func (m AssetModel) Delete(ctx context.Context, id uuid.UUID) (int64, error) {
	var activeCount int
	if err := db.GetDB().Db.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM sc_assets.asset_assignments
		WHERE asset_id = $1
		  AND status = 'ACTIVE'
	`, id).Scan(&activeCount); err != nil {
		return 0, err
	}
	if activeCount > 0 {
		return 0, fmt.Errorf("asset_still_assigned")
	}

	res, err := db.GetDB().Db.ExecContext(ctx, `
		DELETE FROM sc_assets.assets
		WHERE id = $1
	`, id)
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}
