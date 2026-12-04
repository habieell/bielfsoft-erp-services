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

type OfficeModel struct{ Cache utils.Cache }

func NewOfficeModel(cache utils.Cache) *OfficeModel { return &OfficeModel{Cache: cache} }

// cache prefixes
const (
	OfficePrefixDetail = "office"
	OfficePrefixList   = "offices"
)

// short cols
var sortOfficeCols = map[string]string{
	"name":        "o.name",
	"office_type": "o.office_type",
	"created_at":  "o.created_at",
	"updated_at":  "o.updated_at",
}

// GetOne ...
func (m OfficeModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Office, error) {
	// get prefix
	key := utils.DetailKey(OfficePrefixDetail, id)

	// get struct response
	var one responses.Office
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok {
		return one, nil
	}

	// query
	query := `
		SELECT 
			o.*,
			json_build_object('id', c.id, 'name', c.name) AS company,
			CASE WHEN hu_hr.id IS NULL THEN NULL
			     ELSE json_build_object('id', hu_hr.id, 'first_name', hu_hr.first_name, 'last_name', hu_hr.last_name)
			END AS hr,
			CASE WHEN hu_finance.id IS NULL THEN NULL
			     ELSE json_build_object('id', hu_finance.id, 'first_name', hu_finance.first_name, 'last_name', hu_finance.last_name)
			END AS finance,
			CASE WHEN oa.id IS NULL THEN NULL
			     ELSE json_build_object('id', oa.id, 'street', oa.street, 'rt', oa.rt, 'rw', oa.rw, 'village', oa.village, 'sub_district', oa.sub_district, 'city', oa.city, 'province', oa.province, 'country', oa.country, 'postal_code', oa.postal_code, 'updated_at', oa.updated_at, 'created_at', oa.created_at)
			END AS address
		FROM sc_company.offices o
		LEFT JOIN sc_company.companies c ON c.id = o.company_id
		LEFT JOIN sc_user.users hu_hr ON hu_hr.id = o.hr_id
		LEFT JOIN sc_user.users hu_finance ON hu_finance.id = o.finance_id
		LEFT JOIN sc_company.office_addresses oa ON oa.office_id = o.id
		WHERE o.id=$1
		LIMIT 1`
	var list []responses.Office
	if _, err := db.GetDB().Select(&list, query, id); err != nil {
		return responses.Office{}, err
	}
	if len(list) == 0 {
		return responses.Office{}, sql.ErrNoRows
	}

	// set cache
	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	// return
	return list[0], nil
}

// GetAll ...
func (m OfficeModel) GetAll(ctx context.Context, q responses.OfficeQuery) (items []responses.Office, meta utils.PageMeta, err error) {
	// params
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	// filter
	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("o.name ILIKE $%d", len(args)+1), "%"+s+"%")
	}
	if q.CompanyID != nil {
		add(fmt.Sprintf("o.company_id = $%d", len(args)+1), *q.CompanyID)
	}
	if t := strings.TrimSpace(q.OfficeType); t != "" {
		add(fmt.Sprintf("o.office_type = $%d::sc_company.office_type", len(args)+1), t)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	// cache keys
	companyIDPart := ""
	if q.CompanyID != nil {
		companyIDPart = q.CompanyID.String()
	}
	listKeyParts := []string{
		strings.TrimSpace(q.Search),
		companyIDPart,
		strings.ToLower(strings.TrimSpace(q.OfficeType)),
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	}
	kList := utils.ListKey(OfficePrefixList, listKeyParts...)
	kCount := utils.CountListKey(OfficePrefixList, listKeyParts...)

	// count (cached)
	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_company.offices o" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortOfficeCols, "o.created_at")

	// list (cached)
	var cached struct {
		Items []responses.Office
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	// query
	query := `
	SELECT 
		o.*,
		json_build_object('id', c.id, 'name', c.name) AS company,
		CASE WHEN hu_hr.id IS NULL THEN NULL
		     ELSE json_build_object('id', hu_hr.id, 'first_name', hu_hr.first_name, 'last_name', hu_hr.last_name)
		END AS hr,
		CASE WHEN hu_finance.id IS NULL THEN NULL
		     ELSE json_build_object('id', hu_finance.id, 'first_name', hu_finance.first_name, 'last_name', hu_finance.last_name)
		END AS finance,
		CASE WHEN oa.id IS NULL THEN NULL
		     ELSE json_build_object('id', oa.id, 'street', oa.street, 'rt', oa.rt, 'rw', oa.rw, 'village', oa.village, 'sub_district', oa.sub_district, 'city', oa.city, 'province', oa.province, 'country', oa.country, 'postal_code', oa.postal_code, 'updated_at', oa.updated_at, 'created_at', oa.created_at)
		END AS address
	FROM sc_company.offices o 
	LEFT JOIN sc_company.companies c ON c.id = o.company_id 
	LEFT JOIN sc_user.users hu_hr ON hu_hr.id = o.hr_id
	LEFT JOIN sc_user.users hu_finance ON hu_finance.id = o.finance_id
	LEFT JOIN sc_company.office_addresses oa ON oa.office_id = o.id
	` + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)
	if _, err = db.GetDB().Select(&items, query, args...); err != nil {
		return nil, meta, err
	}

	// set query
	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Office
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	// return
	return items, meta, nil
}
