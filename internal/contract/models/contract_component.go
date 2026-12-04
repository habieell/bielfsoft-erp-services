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

// ContractComponentModel ...
type ContractComponentModel struct{ Cache utils.Cache }

// NewContractComponentModel ...
func NewContractComponentModel(cache utils.Cache) *ContractComponentModel {
	return &ContractComponentModel{Cache: cache}
}

// cache prefixes
const (
	ContractComponentPrefixDetail = "contract-component"
	ContractComponentPrefixList   = "contract-components"
)

// short cols
var sortContractComponentCols = map[string]string{
	"amount":     "cc.amount",
	"created_at": "cc.created_at",
	"updated_at": "cc.updated_at",
	"code":       "ct.code",
	"name":       "ct.name",
}

// GetOne ...
func (m ContractComponentModel) GetOne(ctx context.Context, id uuid.UUID) (responses.ContractComponent, error) {
	key := utils.DetailKey(ContractComponentPrefixDetail, id)

	var one responses.ContractComponent
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
SELECT
	cc.id,
	cc.contract_id,
	cc.component_type_id,
	cc.amount,
	cc.currency_code,
	cc.note,
	cc.updated_at,
	cc.created_at,
	json_build_object(
		'id',             ct.id,
		'code',           ct.code,
		'name',           ct.name,
		'group_code',     ct.group_code,
		'display_group',  ct.display_group,
		'display_order',  ct.display_order,
		'default_amount', ct.default_amount,
		'currency_code',  ct.currency_code,
		'calc_basis',     ct.calc_basis::text,
		'is_addition',    ct.is_addition,
		'taxable',        ct.taxable,
		'is_active',      ct.is_active,
		'note',           ct.note
	) AS component_type
FROM sc_contract.contract_components cc
JOIN sc_contract.contract_component_types ct ON ct.id = cc.component_type_id
WHERE cc.id = $1
LIMIT 1`
	var list []responses.ContractComponent
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.ContractComponent{}, err
	}
	if len(list) == 0 {
		return responses.ContractComponent{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	return list[0], nil
}

// GetAll ...
func (m ContractComponentModel) GetAll(ctx context.Context, q responses.ContractComponentQuery) (items []responses.ContractComponent, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(
			fmt.Sprintf("(ct.code ILIKE $%d OR ct.name ILIKE $%d OR cc.note ILIKE $%d)", len(args)+1, len(args)+2, len(args)+3),
			"%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if q.ContractID != nil {
		add(fmt.Sprintf("cc.contract_id = $%d", len(args)+1), *q.ContractID)
	}
	if q.ComponentTypeID != nil {
		add(fmt.Sprintf("cc.component_type_id = $%d", len(args)+1), *q.ComponentTypeID)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	contractPart, compTypePart := "", ""
	if q.ContractID != nil {
		contractPart = q.ContractID.String()
	}
	if q.ComponentTypeID != nil {
		compTypePart = q.ComponentTypeID.String()
	}

	kList := utils.ListKey(
		ContractComponentPrefixList,
		strings.TrimSpace(q.Search),
		contractPart,
		compTypePart,
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	)
	kCount := utils.CountListKey(
		ContractComponentPrefixList,
		strings.TrimSpace(q.Search),
		contractPart,
		compTypePart,
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
SELECT COUNT(1)
FROM sc_contract.contract_components cc
JOIN sc_contract.contract_component_types ct ON ct.id = cc.component_type_id` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(
		total,
		utils.PageParams{
			Page:    q.Page,
			PerPage: q.PerPage,
			Sort:    q.Sort,
			Order:   q.Order,
		},
	)
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortContractComponentCols, "cc.created_at")

	var cached struct {
		Items []responses.ContractComponent
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
	cc.id,
	cc.contract_id,
	cc.component_type_id,
	cc.amount,
	cc.currency_code,
	cc.note,
	cc.updated_at,
	cc.created_at,
	json_build_object(
		'id',             ct.id,
		'code',           ct.code,
		'name',           ct.name,
		'group_code',     ct.group_code,
		'display_group',  ct.display_group,
		'display_order',  ct.display_order,
		'default_amount', ct.default_amount,
		'currency_code',  ct.currency_code,
		'calc_basis',     ct.calc_basis::text,
		'is_addition',    ct.is_addition,
		'taxable',        ct.taxable,
		'is_active',      ct.is_active,
		'note',           ct.note
	) AS component_type
FROM sc_contract.contract_components cc
JOIN sc_contract.contract_component_types ct ON ct.id = cc.component_type_id
` + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.ContractComponent
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
