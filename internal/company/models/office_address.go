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

type OfficeAddressModel struct{ Cache utils.Cache }

func NewOfficeAddressModel(cache utils.Cache) *OfficeAddressModel {
	return &OfficeAddressModel{Cache: cache}
}

// cache prefixes
const (
	officeAddressPrefixDetail = "office-address"
	officeAddressPrefixList   = "office-addresses"
)

// short cols
var sortOfficeAddrCols = map[string]string{
	"city":        "a.city",
	"province":    "a.province",
	"postal_code": "a.postal_code",
	"created_at":  "a.created_at",
	"updated_at":  "a.updated_at",
}

// GetOne ...
func (m OfficeAddressModel) GetOne(ctx context.Context, id uuid.UUID) (responses.OfficeAddress, error) {
	// cache key
	key := utils.DetailKey(officeAddressPrefixDetail, id)

	// get from cache
	var one responses.OfficeAddress
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.OfficeID != uuid.Nil {
		return one, nil
	}

	// query
	q := `
SELECT
	a.id,
	a.office_id,
	a.street,
	a.rt,
	a.rw,
	a.village,
	a.sub_district,
	a.city,
	a.province,
	a.country,
	a.postal_code,
	a.updated_at,
	a.created_at,
	json_build_object('id', o.id, 'name', o.name) AS office
FROM sc_company.office_addresses a
LEFT JOIN sc_company.offices o ON o.id = a.office_id
WHERE a.id = $1
LIMIT 1`
	var list []responses.OfficeAddress
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.OfficeAddress{}, err
	}
	if len(list) == 0 {
		return responses.OfficeAddress{}, sql.ErrNoRows
	}

	// set cache
	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	return list[0], nil
}

// GetAll ...
func (m OfficeAddressModel) GetAll(ctx context.Context, q responses.OfficeAddressQuery) (items []responses.OfficeAddress, meta utils.PageMeta, err error) {
	// params
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	// filter
	if s := strings.TrimSpace(q.Search); s != "" {
		add(
			fmt.Sprintf("(a.street ILIKE $%d OR a.city ILIKE $%d OR a.province ILIKE $%d OR a.postal_code ILIKE $%d)", len(args)+1, len(args)+2, len(args)+3, len(args)+4),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if q.OfficeID != nil {
		add(fmt.Sprintf("a.office_id = $%d", len(args)+1), *q.OfficeID)
	}
	if s := strings.TrimSpace(q.City); s != "" {
		add(fmt.Sprintf("a.city ILIKE $%d", len(args)+1), "%"+s+"%")
	}
	if s := strings.TrimSpace(q.Province); s != "" {
		add(fmt.Sprintf("a.province ILIKE $%d", len(args)+1), "%"+s+"%")
	}
	if s := strings.TrimSpace(q.PostalCode); s != "" {
		add(fmt.Sprintf("a.postal_code ILIKE $%d", len(args)+1), "%"+s+"%")
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	// cache keys
	officeIDPart := ""
	if q.OfficeID != nil {
		officeIDPart = q.OfficeID.String()
	}
	kList := utils.ListKey(
		officeAddressPrefixList,
		strings.TrimSpace(q.Search),
		officeIDPart,
		strings.TrimSpace(q.City),
		strings.TrimSpace(q.Province),
		strings.TrimSpace(q.PostalCode),
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	)
	kCount := utils.CountListKey(
		officeAddressPrefixList,
		strings.TrimSpace(q.Search),
		officeIDPart,
		strings.TrimSpace(q.City),
		strings.TrimSpace(q.Province),
		strings.TrimSpace(q.PostalCode),
	)

	// count (cached)
	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_company.office_addresses a LEFT JOIN sc_company.offices o ON o.id = a.office_id" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortOfficeAddrCols, "a.created_at")

	// list (cached)
	var cached struct {
		Items []responses.OfficeAddress
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	// query
	sqlList := `
SELECT
	a.id,
	a.office_id,
	a.street,
	a.rt,
	a.rw,
	a.village,
	a.sub_district,
	a.city,
	a.province,
	a.country,
	a.postal_code,
	a.updated_at,
	a.created_at,
	json_build_object('id', o.id, 'name', o.name) AS office
FROM sc_company.office_addresses a
LEFT JOIN sc_company.offices o ON o.id = a.office_id` + ws +
		" ORDER BY " + col + " " + dir +
		" LIMIT " + fmt.Sprint(limit) +
		" OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	// set cache
	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.OfficeAddress
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}

// OfficeExists checks whether an office exists (for FK office_id validation)
func (m OfficeAddressModel) OfficeExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var ok bool
	q := `SELECT EXISTS (SELECT 1 FROM sc_company.offices WHERE id=$1)`
	if err := db.GetDB().Db.QueryRowContext(ctx, q, id).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}
