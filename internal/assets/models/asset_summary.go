package models

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"example.com/jkerp/erp/backend/db"
	assetresp "example.com/jkerp/erp/backend/internal/assets/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AssetSummaryModel ...
type AssetSummaryModel struct{ Cache utils.Cache }

// NewAssetSummaryModel ...
func NewAssetSummaryModel(cache utils.Cache) *AssetSummaryModel {
	return &AssetSummaryModel{Cache: cache}
}

const (
	assetCompanySummaryPrefixList = "asset_company_summary"
	assetOfficeSummaryPrefixList  = "asset_office_summary"
)

var sortAssetCompanySummaryCols = map[string]string{
	"name":           "c.name",
	"category_count": "category_count",
	"asset_count":    "asset_count",
}

var sortAssetOfficeSummaryCols = map[string]string{
	"name":           "o.name",
	"category_count": "category_count",
	"asset_count":    "asset_count",
}

// GetCompanySummary ...
func (m AssetSummaryModel) GetCompanySummary(ctx context.Context, q assetresp.AssetCompanySummaryQuery) (items []assetresp.AssetCompanySummary, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}

	if s := strings.TrimSpace(q.Search); s != "" {
		wheres = append(wheres, fmt.Sprintf("c.name ILIKE $%d", len(args)+1))
		args = append(args, "%"+s+"%")
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	noPagination := q.Page <= 0 && q.PerPage <= 0

	kList := utils.ListKey(
		assetCompanySummaryPrefixList,
		strings.TrimSpace(q.Search),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
		strconv.Itoa(q.Page),
		strconv.Itoa(q.PerPage),
	)
	kCount := utils.CountListKey(assetCompanySummaryPrefixList, strings.TrimSpace(q.Search))

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `SELECT COUNT(1) FROM sc_company.companies c` + ws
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
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortAssetCompanySummaryCols, "c.name")

	var cached struct {
		Items []assetresp.AssetCompanySummary
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
  c.id,
  c.name,
  COALESCE(cat.category_count, 0) AS category_count,
  COALESCE(ast.asset_count, 0) AS asset_count
FROM sc_company.companies c
LEFT JOIN (
  SELECT company_id, COUNT(*) AS category_count
  FROM sc_assets.asset_categories
  GROUP BY company_id
) cat ON cat.company_id = c.id
LEFT JOIN (
  SELECT cat.company_id, COUNT(a.id) AS asset_count
  FROM sc_assets.assets a
  JOIN sc_assets.asset_categories cat ON cat.id = a.category_id
  GROUP BY cat.company_id
) ast ON ast.company_id = c.id
` + ws + `
ORDER BY ` + col + ` ` + dir

	if !noPagination {
		sqlList += ` LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)
	}

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []assetresp.AssetCompanySummary
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}

// GetOfficeSummary ...
func (m AssetSummaryModel) GetOfficeSummary(ctx context.Context, q assetresp.AssetOfficeSummaryQuery) (items []assetresp.AssetOfficeSummary, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if q.CompanyID != nil {
		add(fmt.Sprintf("o.company_id = $%d", len(args)+1), *q.CompanyID)
	}
	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("o.name ILIKE $%d", len(args)+1), "%"+s+"%")
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	noPagination := q.Page <= 0 && q.PerPage <= 0

	kList := utils.ListKey(
		assetOfficeSummaryPrefixList,
		utils.UUIDOrNil(q.CompanyID),
		strings.TrimSpace(q.Search),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
		strconv.Itoa(q.Page),
		strconv.Itoa(q.PerPage),
	)
	kCount := utils.CountListKey(assetOfficeSummaryPrefixList, utils.UUIDOrNil(q.CompanyID), strings.TrimSpace(q.Search))

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `SELECT COUNT(1) FROM sc_company.offices o` + ws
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
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortAssetOfficeSummaryCols, "o.name")

	var cached struct {
		Items []assetresp.AssetOfficeSummary
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
  o.id,
  o.company_id,
  o.name,
  COALESCE(cat.category_count, 0) AS category_count,
  COALESCE(ast.asset_count, 0) AS asset_count
FROM sc_company.offices o
LEFT JOIN (
  SELECT office_id, COUNT(*) AS category_count
  FROM sc_assets.asset_categories
  GROUP BY office_id
) cat ON cat.office_id = o.id
LEFT JOIN (
  SELECT cat.office_id, COUNT(a.id) AS asset_count
  FROM sc_assets.assets a
  JOIN sc_assets.asset_categories cat ON cat.id = a.category_id
  GROUP BY cat.office_id
) ast ON ast.office_id = o.id
` + ws + `
ORDER BY ` + col + ` ` + dir

	if !noPagination {
		sqlList += ` LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)
	}

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []assetresp.AssetOfficeSummary
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
