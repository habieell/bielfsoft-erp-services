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

// AssetFileModel ...
type AssetFileModel struct{ Cache utils.Cache }

// NewAssetFileModel ...
func NewAssetFileModel(cache utils.Cache) *AssetFileModel {
	return &AssetFileModel{Cache: cache}
}

const (
	assetFilePrefixDetail = "asset_file"
	assetFilePrefixList   = "asset_files"
)

var sortAssetFileCols = map[string]string{
	"file_type":  "f.file_type",
	"file_name":  "f.file_name",
	"created_at": "f.created_at",
	"updated_at": "f.updated_at",
}

// GetOne ...
func (m AssetFileModel) GetOne(ctx context.Context, id uuid.UUID) (assetresp.AssetFile, error) {
	key := utils.DetailKey(assetFilePrefixDetail, id)

	var one assetresp.AssetFile
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
SELECT
  f.id,
  f.asset_id,
  f.file_type,
  f.file_name,
  f.file_url,
  f.description,
  f.updated_at,
  f.created_at,
  json_build_object('id', a.id, 'asset_code', a.asset_code, 'name', a.name) AS asset
FROM sc_assets.asset_files f
JOIN sc_assets.assets a ON a.id = f.asset_id
WHERE f.id = $1
LIMIT 1`

	var list []assetresp.AssetFile
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return assetresp.AssetFile{}, err
	}
	if len(list) == 0 {
		return assetresp.AssetFile{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m AssetFileModel) GetAll(ctx context.Context, q assetresp.AssetFileQuery) (items []assetresp.AssetFile, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(f.file_name ILIKE $%d OR COALESCE(f.description, '') ILIKE $%d)", len(args)+1, len(args)+2), "%"+s+"%", "%"+s+"%")
	}
	if q.AssetID != nil {
		add(fmt.Sprintf("f.asset_id = $%d", len(args)+1), *q.AssetID)
	}
	if s := strings.TrimSpace(q.FileType); s != "" {
		add(fmt.Sprintf("f.file_type = $%d", len(args)+1), strings.ToUpper(s))
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	noPagination := q.Page <= 0 && q.PerPage <= 0

	kList := utils.ListKey(
		assetFilePrefixList,
		strings.TrimSpace(q.Search),
		utils.UUIDOrNil(q.AssetID),
		strings.ToUpper(strings.TrimSpace(q.FileType)),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
		strconv.Itoa(q.Page),
		strconv.Itoa(q.PerPage),
	)
	kCount := utils.CountListKey(
		assetFilePrefixList,
		strings.TrimSpace(q.Search),
		utils.UUIDOrNil(q.AssetID),
		strings.ToUpper(strings.TrimSpace(q.FileType)),
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `SELECT COUNT(1) FROM sc_assets.asset_files f` + ws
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
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortAssetFileCols, "f.created_at")

	var cached struct {
		Items []assetresp.AssetFile
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
  f.id,
  f.asset_id,
  f.file_type,
  f.file_name,
  f.file_url,
  f.description,
  f.updated_at,
  f.created_at,
  json_build_object('id', a.id, 'asset_code', a.asset_code, 'name', a.name) AS asset
FROM sc_assets.asset_files f
JOIN sc_assets.assets a ON a.id = f.asset_id
` + ws + `
ORDER BY ` + col + ` ` + dir

	if !noPagination {
		sqlList += ` LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)
	}

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []assetresp.AssetFile
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
