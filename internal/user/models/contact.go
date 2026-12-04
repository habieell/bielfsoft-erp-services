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

// ContactModel ...
type ContactModel struct{ Cache utils.Cache }

// NewContactModel ...
func NewContactModel(cache utils.Cache) *ContactModel { return &ContactModel{Cache: cache} }

// cache prefixes
const (
	ContactPrefixDetail = "contact"
	ContactPrefixList   = "contacts"
)

// short cols
var sortContactCols = map[string]string{
	"primary_mail":  "ct.primary_mail",
	"primary_phone": "ct.primary_phone",
	"created_at":    "ct.created_at",
	"updated_at":    "ct.updated_at",
}

// GetOne ...
func (m ContactModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Contact, error) {
	key := utils.DetailKey(ContactPrefixDetail, id)
	var one responses.Contact
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
	SELECT
		ct.id,
		ct.user_id,
		ct.primary_mail,
		ct.secondary_mail,
		ct.primary_phone,
		ct.secondary_phone,
		ct.home_phone,
		ct.emergency_contact_1,
		ct.emergency_contact_2,
		ct.emergency_contact_3,
		ct.updated_at,
		ct.created_at,
		json_build_object(
			'id', u.id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name',  u.last_name,
			'nickname', u.nickname
		) AS user
	FROM sc_user.contacts ct
	LEFT JOIN sc_user.users u ON u.id = ct.user_id
	WHERE ct.id = $1
	LIMIT 1`
	var list []responses.Contact
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.Contact{}, err
	}
	if len(list) == 0 {
		return responses.Contact{}, sql.ErrNoRows
	}
	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m ContactModel) GetAll(ctx context.Context, qy responses.ContactQuery) (items []responses.Contact, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(
			fmt.Sprintf("(COALESCE(ct.primary_mail,'') ILIKE $%d OR COALESCE(ct.secondary_mail,'') ILIKE $%d OR COALESCE(ct.primary_phone,'') ILIKE $%d OR COALESCE(ct.secondary_phone,'') ILIKE $%d OR COALESCE(ct.home_phone,'') ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR u.nip ILIKE $%d)",
				len(args)+1, len(args)+2, len(args)+3, len(args)+4, len(args)+5, len(args)+6, len(args)+7, len(args)+8),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if qy.UserID != nil {
		add(fmt.Sprintf("ct.user_id = $%d", len(args)+1), *qy.UserID)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	kList := utils.ListKey(
		ContactPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.UserID),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		fmt.Sprintf("%d", qy.Page),
		fmt.Sprintf("%d", qy.PerPage),
	)
	kCount := utils.CountListKey(
		ContactPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.UserID),
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
SELECT COUNT(1)
FROM sc_user.contacts ct
LEFT JOIN sc_user.users u ON u.id = ct.user_id` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(
		total,
		utils.PageParams{
			Page:    qy.Page,
			PerPage: qy.PerPage,
			Sort:    qy.Sort,
			Order:   qy.Order,
		},
	)
	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, sortContactCols, "ct.created_at")

	var cached struct {
		Items []responses.Contact
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
	ct.id,
	ct.user_id,
	ct.primary_mail,
	ct.secondary_mail,
	ct.primary_phone,
	ct.secondary_phone,
	ct.home_phone,
	ct.emergency_contact_1,
	ct.emergency_contact_2,
	ct.emergency_contact_3,
	ct.updated_at,
	ct.created_at,
	json_build_object(
		'id', u.id,
		'nip', u.nip,
		'first_name', u.first_name,
		'last_name',  u.last_name,
		'nickname', u.nickname
	) AS user
FROM sc_user.contacts ct
LEFT JOIN sc_user.users u ON u.id = ct.user_id` + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Contact
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
