package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/contract/responses"
	"example.com/jkerp/erp/backend/utils"
)

// ComponentTypeModel ...
type ComponentTypeModel struct{ Cache utils.Cache }

// NewComponentTypeModel ...
func NewComponentTypeModel(cache utils.Cache) *ComponentTypeModel {
	return &ComponentTypeModel{Cache: cache}
}

// cache prefixes
const (
	ComponentTypePrefixDetail = "component-type"
	ComponentTypePrefixList   = "component-types"
)

// short cols
var sortComponentTypeCols = map[string]string{
	"code":          "t.code",
	"name":          "t.name",
	"group_code":    "t.group_code",
	"display_group": "t.display_group",
	"display_order": "t.display_order",
	"created_at":    "t.created_at",
	"updated_at":    "t.updated_at",
	"is_active":     "t.is_active",
}

// GetOne ...
func (m ComponentTypeModel) GetOne(ctx context.Context, id uuid.UUID) (responses.ComponentType, error) {
	key := utils.DetailKey(ComponentTypePrefixDetail, id)

	var one responses.ComponentType
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
SELECT
	t.id,
	t.code,
	t.name,
	t.group_code,
	t.display_group,
	t.display_order,
	t.calc_basis,
	t.is_addition,
	t.taxable,
	t.is_active,
	t.default_amount,
	t.currency_code,
	t.note,
	t.updated_at,
	t.created_at
FROM sc_contract.contract_component_types t
WHERE t.id = $1
LIMIT 1`
	var list []responses.ComponentType
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.ComponentType{}, err
	}
	if len(list) == 0 {
		return responses.ComponentType{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	return list[0], nil
}

// GetAll ...
func (m ComponentTypeModel) GetAll(ctx context.Context, q responses.ComponentTypeQuery) (items []responses.ComponentType, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(
			fmt.Sprintf("(t.code ILIKE $%d OR t.name ILIKE $%d OR t.group_code ILIKE $%d OR t.display_group ILIKE $%d)",
				len(args)+1, len(args)+2, len(args)+3, len(args)+4),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if s := strings.TrimSpace(q.GroupCode); s != "" {
		add(fmt.Sprintf("t.group_code ILIKE $%d", len(args)+1), "%"+s+"%")
	}
	if s := strings.TrimSpace(q.DisplayGroup); s != "" {
		add(fmt.Sprintf("t.display_group ILIKE $%d", len(args)+1), "%"+s+"%")
	}
	if s := strings.TrimSpace(q.CalcBasis); s != "" {
		add(fmt.Sprintf("t.calc_basis = $%d::sc_contract.calc_basis", len(args)+1), strings.ToUpper(s))
	}
	if q.IsAddition != nil {
		add(fmt.Sprintf("t.is_addition = $%d", len(args)+1), *q.IsAddition)
	}
	if q.Taxable != nil {
		add(fmt.Sprintf("t.taxable = $%d", len(args)+1), *q.Taxable)
	}
	if q.IsActive != nil {
		add(fmt.Sprintf("t.is_active = $%d", len(args)+1), *q.IsActive)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	isAddPart := ""
	if q.IsAddition != nil {
		if *q.IsAddition {
			isAddPart = "true"
		} else {
			isAddPart = "false"
		}
	}
	taxablePart := ""
	if q.Taxable != nil {
		if *q.Taxable {
			taxablePart = "true"
		} else {
			taxablePart = "false"
		}
	}
	activePart := ""
	if q.IsActive != nil {
		if *q.IsActive {
			activePart = "true"
		} else {
			activePart = "false"
		}
	}

	kList := utils.ListKey(
		ComponentTypePrefixList,
		strings.TrimSpace(q.Search),
		strings.TrimSpace(q.GroupCode),
		strings.TrimSpace(q.DisplayGroup),
		strings.ToUpper(strings.TrimSpace(q.CalcBasis)),
		isAddPart,
		taxablePart,
		activePart,
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	)
	kCount := utils.CountListKey(
		ComponentTypePrefixList,
		strings.TrimSpace(q.Search),
		strings.TrimSpace(q.GroupCode),
		strings.TrimSpace(q.DisplayGroup),
		strings.ToUpper(strings.TrimSpace(q.CalcBasis)),
		isAddPart,
		taxablePart,
		activePart,
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_contract.contract_component_types t" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortComponentTypeCols, "t.created_at")

	var cached struct {
		Items []responses.ComponentType
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
	t.id,
	t.code,
	t.name,
	t.group_code,
	t.display_group,
	t.display_order,
	t.calc_basis,
	t.is_addition,
	t.taxable,
	t.is_active,
	t.default_amount,
	t.currency_code,
	t.note,
	t.updated_at,
	t.created_at
FROM sc_contract.contract_component_types t` + ws +
		" ORDER BY " + col + " " + dir +
		" LIMIT " + fmt.Sprint(limit) +
		" OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.ComponentType
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
