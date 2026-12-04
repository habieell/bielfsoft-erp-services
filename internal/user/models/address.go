package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/user/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AddressModel ...
type AddressModel struct{ Cache utils.Cache }

// NewAddressModel ...
func NewAddressModel(cache utils.Cache) *AddressModel { return &AddressModel{Cache: cache} }

// prefix
const (
	AddressPrefixDetail = "addr"
	AddressPrefixList   = "addrs"
)

// sort
var sortAddressCols = map[string]string{
	"city":         "a.city",
	"province":     "a.province",
	"postal_code":  "a.postal_code",
	"address_type": "a.address_type",
	"created_at":   "a.created_at",
	"updated_at":   "a.updated_at",
}

// GetOne ...
func (m AddressModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Address, error) {
	key := utils.DetailKey(AddressPrefixDetail, id)
	var one responses.Address
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
	SELECT
		a.id,
		a.user_id,
		a.address_type,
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
		json_build_object(
			'id', u.id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name',  u.last_name,
			'nickname', u.nickname
		) AS user
	FROM sc_user.addresses a
	JOIN sc_user.users u ON u.id = a.user_id
	WHERE a.id = $1
	LIMIT 1`
	var list []responses.Address
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.Address{}, err
	}
	if len(list) == 0 {
		return responses.Address{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m AddressModel) GetAll(ctx context.Context, q responses.AddressQuery) (items []responses.Address, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(
			fmt.Sprintf("(a.street ILIKE $%d OR a.city ILIKE $%d OR a.province ILIKE $%d OR a.postal_code ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR u.nip ILIKE $%d)",
				len(args)+1, len(args)+2, len(args)+3, len(args)+4, len(args)+5, len(args)+6, len(args)+7),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if q.UserID != nil {
		add(fmt.Sprintf("a.user_id = $%d", len(args)+1), *q.UserID)
	}
	if s := strings.TrimSpace(q.AddressType); s != "" {
		add(fmt.Sprintf("a.address_type = $%d::sc_user.address_type", len(args)+1), strings.ToUpper(s))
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

	kList := utils.ListKey(
		AddressPrefixList,
		strings.TrimSpace(q.Search),
		utils.UUIDOrNil(q.UserID),
		strings.ToUpper(strings.TrimSpace(q.AddressType)),
		strings.TrimSpace(q.City),
		strings.TrimSpace(q.Province),
		strings.TrimSpace(q.PostalCode),
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	)
	kCount := utils.CountListKey(
		AddressPrefixList,
		strings.TrimSpace(q.Search),
		utils.UUIDOrNil(q.UserID),
		strings.ToUpper(strings.TrimSpace(q.AddressType)),
		strings.TrimSpace(q.City),
		strings.TrimSpace(q.Province),
		strings.TrimSpace(q.PostalCode),
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
	SELECT COUNT(1)
	FROM sc_user.addresses a
	JOIN sc_user.users u ON u.id = a.user_id` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page:    q.Page,
		PerPage: q.PerPage,
		Sort:    q.Sort,
		Order:   q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortAddressCols, "a.created_at")

	var cached struct {
		Items []responses.Address
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
	SELECT
		a.id,
		a.user_id,
		a.address_type,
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
		json_build_object(
			'id', u.id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name',  u.last_name,
			'nickname', u.nickname
		) AS user
	FROM sc_user.addresses a
	JOIN sc_user.users u ON u.id = a.user_id
	` + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Address
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
