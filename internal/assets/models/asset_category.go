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
	assetresp "example.com/jkerp/erp/backend/internal/assets/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AssetCategoryModel ...
type AssetCategoryModel struct{ Cache utils.Cache }

// NewAssetCategoryModel ...
func NewAssetCategoryModel(cache utils.Cache) *AssetCategoryModel {
	return &AssetCategoryModel{Cache: cache}
}

const (
	assetCategoryPrefixDetail = "asset_category"
	assetCategoryPrefixList   = "asset_categories"
)

var sortAssetCategoryCols = map[string]string{
	"name":       "c.name",
	"created_at": "c.created_at",
	"updated_at": "c.updated_at",
}

// GetOne ...
func (m AssetCategoryModel) GetOne(ctx context.Context, id uuid.UUID) (assetresp.AssetCategory, error) {
	key := utils.DetailKey(assetCategoryPrefixDetail, id)

	var one assetresp.AssetCategory
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
SELECT
  c.id,
  c.company_id,
  c.office_id,
  c.name,
  c.description,
  c.is_active,
  COALESCE(ac.asset_count, 0) AS asset_count,
  c.updated_at,
  c.created_at,
  json_build_object('id', co.id, 'name', co.name) AS company,
  json_build_object('id', o.id, 'name', o.name) AS office
FROM sc_assets.asset_categories c
JOIN sc_company.companies co ON co.id = c.company_id
JOIN sc_company.offices o ON o.id = c.office_id
LEFT JOIN (
  SELECT category_id, COUNT(*) AS asset_count
  FROM sc_assets.assets
  GROUP BY category_id
) ac ON ac.category_id = c.id
WHERE c.id = $1
LIMIT 1`

	var list []assetresp.AssetCategory
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return assetresp.AssetCategory{}, err
	}
	if len(list) == 0 {
		return assetresp.AssetCategory{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m AssetCategoryModel) GetAll(ctx context.Context, q assetresp.AssetCategoryQuery) (items []assetresp.AssetCategory, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(c.name ILIKE $%d OR COALESCE(c.description, '') ILIKE $%d)", len(args)+1, len(args)+2), "%"+s+"%", "%"+s+"%")
	}
	if q.CompanyID != nil {
		add(fmt.Sprintf("c.company_id = $%d", len(args)+1), *q.CompanyID)
	}
	if q.OfficeID != nil {
		add(fmt.Sprintf("c.office_id = $%d", len(args)+1), *q.OfficeID)
	}
	if q.IsActive != nil {
		add(fmt.Sprintf("c.is_active = $%d", len(args)+1), *q.IsActive)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	noPagination := q.Page <= 0 && q.PerPage <= 0

	kList := utils.ListKey(
		assetCategoryPrefixList,
		strings.TrimSpace(q.Search),
		utils.UUIDOrNil(q.CompanyID),
		utils.UUIDOrNil(q.OfficeID),
		func() string {
			if q.IsActive == nil {
				return ""
			}
			if *q.IsActive {
				return "1"
			}
			return "0"
		}(),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
		strconv.Itoa(q.Page),
		strconv.Itoa(q.PerPage),
	)
	kCount := utils.CountListKey(
		assetCategoryPrefixList,
		strings.TrimSpace(q.Search),
		utils.UUIDOrNil(q.CompanyID),
		utils.UUIDOrNil(q.OfficeID),
		func() string {
			if q.IsActive == nil {
				return ""
			}
			if *q.IsActive {
				return "1"
			}
			return "0"
		}(),
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `SELECT COUNT(1) FROM sc_assets.asset_categories c` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	page := q.Page
	perPage := q.PerPage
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
		Sort:    q.Sort,
		Order:   q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortAssetCategoryCols, "c.created_at")

	var cached struct {
		Items []assetresp.AssetCategory
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
  c.id,
  c.company_id,
  c.office_id,
  c.name,
  c.description,
  c.is_active,
  COALESCE(ac.asset_count, 0) AS asset_count,
  c.updated_at,
  c.created_at,
  json_build_object('id', co.id, 'name', co.name) AS company,
  json_build_object('id', o.id, 'name', o.name) AS office
FROM sc_assets.asset_categories c
JOIN sc_company.companies co ON co.id = c.company_id
JOIN sc_company.offices o ON o.id = c.office_id
LEFT JOIN (
  SELECT category_id, COUNT(*) AS asset_count
  FROM sc_assets.assets
  GROUP BY category_id
) ac ON ac.category_id = c.id
` + ws + `
ORDER BY ` + col + ` ` + dir

	if !noPagination {
		sqlList += ` LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)
	}

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []assetresp.AssetCategory
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
