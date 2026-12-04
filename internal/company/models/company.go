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

type CompanyModel struct{ Cache utils.Cache }

func NewCompanyModel(cache utils.Cache) *CompanyModel { return &CompanyModel{Cache: cache} }

// cache prefixes
const (
	CompanyPrefixDetail = "company"
	CompanyPrefixList   = "companies"
)

// short cols
var sortCompanyCols = map[string]string{
	"name":       "c.name",
	"industry":   "c.industry",
	"created_at": "c.created_at",
	"updated_at": "c.updated_at",
}

// GetOne ...
func (m CompanyModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Company, error) {
	key := utils.DetailKey(CompanyPrefixDetail, id)

	var one responses.Company
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok {
		return one, nil
	}

	query := `
		SELECT
			c.*,
			(
				SELECT row_to_json(u2.*)
				FROM (
					SELECT
						id,
						(first_name || ' ' || last_name) AS name
					FROM sc_user.users
					WHERE id = c.owner_id
					LIMIT 1
				) u2
			) AS owner
		FROM sc_company.companies c
		WHERE c.id = $1
		LIMIT 1
	`
	var list []responses.Company
	if _, err := db.GetDB().Select(&list, query, id); err != nil {
		return responses.Company{}, err
	}
	if len(list) == 0 {
		return responses.Company{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	return list[0], nil
}

// GetAll ...
func (m CompanyModel) GetAll(ctx context.Context, q responses.CompanyQuery) (items []responses.Company, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(
			fmt.Sprintf("(c.name ILIKE $%d OR c.industry ILIKE $%d)", len(args)+1, len(args)+2),
			"%"+s+"%",
			"%"+s+"%",
		)
	}
	if s := strings.TrimSpace(q.Status); s != "" {
		add(
			fmt.Sprintf("c.status = $%d::sc_company.company_status", len(args)+1),
			strings.ToLower(s),
		)
	}
	if s := strings.TrimSpace(q.Industry); s != "" {
		add(fmt.Sprintf("c.industry = $%d", len(args)+1), s)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	listKeyParts := []string{
		strings.TrimSpace(q.Search),
		strings.ToLower(strings.TrimSpace(q.Status)),
		strings.TrimSpace(q.Industry),
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	}
	kList := utils.ListKey(CompanyPrefixList, listKeyParts...)
	kCount := utils.CountListKey(CompanyPrefixList, listKeyParts...)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_company.companies c" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortCompanyCols, "c.created_at")

	var cached struct {
		Items []responses.Company
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	query := `
		SELECT
			c.*,
			(
				SELECT row_to_json(u2.*)
				FROM (
					SELECT
						id,
						(first_name || ' ' || last_name) AS name
					FROM sc_user.users
					WHERE id = c.owner_id
					LIMIT 1
				) u2
			) AS owner
		FROM sc_company.companies c
	` + ws + `
		ORDER BY ` + col + ` ` + dir + `
		LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, query, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Company
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
