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
	"example.com/jkerp/erp/backend/internal/user/responses"
	"example.com/jkerp/erp/backend/utils"
)

// FamilyModel ...
type FamilyModel struct{ Cache utils.Cache }

// NewFamilyModel ...
func NewFamilyModel(cache utils.Cache) *FamilyModel { return &FamilyModel{Cache: cache} }

const (
	FamilyPrefixDetail = "family"
	FamilyPrefixList   = "families"
)

const familyRelationOrderExpr = `
CASE fm.relation
	WHEN 'SPOUSE' THEN 1
	WHEN 'CHILD' THEN 2
	WHEN 'PARENT' THEN 3
	WHEN 'SIBLING' THEN 4
	ELSE 99
END
`

const familyEffectiveDateExpr = `
CASE
	WHEN fm.relation = 'SPOUSE' THEN fm.marital_date
	ELSE fm.birth_date
END
`

var sortFamilyCols = map[string]string{
	"name":                 "fm.name",
	"birth_date":           "fm.birth_date",
	"marital_date":         "fm.marital_date",
	"gender":               "fm.gender",
	"phone":                "fm.phone",
	"last_education_level": "fm.last_education_level",
	"last_education_major": "fm.last_education_major",
	"occupation":           "fm.occupation",
	"position":             "fm.position",
	"created_at":           "fm.created_at",
	"updated_at":           "fm.updated_at",
}

// GetOne ...
func (m FamilyModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Family, error) {
	key := utils.DetailKey(FamilyPrefixDetail, id)

	var one responses.Family
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil && one.UserID != uuid.Nil {
		return one, nil
	}

	q := `
	WITH ranked AS (
		SELECT
			fm.*,
			ROW_NUMBER() OVER (
				PARTITION BY fm.user_id, fm.relation
				ORDER BY (` + strings.TrimSpace(familyEffectiveDateExpr) + `) ASC NULLS LAST, fm.id ASC
			) AS order_no
		FROM sc_user.families fm
	)
	SELECT
		fm.id,
		fm.user_id,
		fm.order_no,
		fm.relation,
		fm.name,
		fm.birth_date,
		fm.marital_date,
		fm.gender,
		fm.phone,
		fm.last_education_level,
		fm.last_education_major,
		fm.occupation,
		fm.position,
		fm.is_dependent,
		fm.updated_at,
		fm.created_at,
		json_build_object(
			'id', u.id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name',  u.last_name,
			'nickname', u.nickname
		) AS user
	FROM ranked fm
	LEFT JOIN sc_user.users u ON u.id = fm.user_id
	WHERE fm.id=$1
	LIMIT 1`

	var list []responses.Family
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.Family{}, err
	}
	if len(list) == 0 {
		return responses.Family{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m FamilyModel) GetAll(ctx context.Context, q responses.FamilyQuery) (items []responses.Family, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(fm.name ILIKE $%d OR fm.phone ILIKE $%d)", len(args)+1, len(args)+2), "%"+s+"%", "%"+s+"%")
	}
	if q.UserID != nil {
		add(fmt.Sprintf("fm.user_id = $%d", len(args)+1), *q.UserID)
	}
	if s := strings.TrimSpace(q.Relation); s != "" {
		add(fmt.Sprintf("fm.relation = $%d::sc_user.family_relation", len(args)+1), strings.ToUpper(s))
	}
	if q.IsDependent != nil {
		add(fmt.Sprintf("fm.is_dependent = $%d", len(args)+1), *q.IsDependent)
	}
	if q.BirthFrom != nil {
		add(fmt.Sprintf("fm.birth_date >= $%d::date", len(args)+1), *q.BirthFrom)
	}
	if q.BirthTo != nil {
		add(fmt.Sprintf("fm.birth_date <= $%d::date", len(args)+1), *q.BirthTo)
	}
	if s := strings.TrimSpace(q.Gender); s != "" {
		add(fmt.Sprintf("fm.gender = $%d", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(q.LastEducationLevel); s != "" {
		add(fmt.Sprintf("fm.last_education_level = $%d::sc_user.education_level", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(q.LastEducationMajor); s != "" {
		add(fmt.Sprintf("fm.last_education_major ILIKE $%d", len(args)+1), "%"+s+"%")
	}
	if s := strings.TrimSpace(q.Occupation); s != "" {
		add(fmt.Sprintf("fm.occupation ILIKE $%d", len(args)+1), "%"+s+"%")
	}
	if s := strings.TrimSpace(q.Position); s != "" {
		add(fmt.Sprintf("fm.position ILIKE $%d", len(args)+1), "%"+s+"%")
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	kList := utils.ListKey(
		FamilyPrefixList,
		strings.TrimSpace(q.Search),
		utils.UUIDOrNil(q.UserID),
		strings.ToUpper(strings.TrimSpace(q.Relation)),
		func() string {
			if q.IsDependent == nil {
				return ""
			}
			if *q.IsDependent {
				return "true"
			}
			return "false"
		}(),
		utils.StrOrNil(q.BirthFrom),
		utils.StrOrNil(q.BirthTo),
		strings.ToUpper(strings.TrimSpace(q.Gender)),
		strings.ToUpper(strings.TrimSpace(q.LastEducationLevel)),
		strings.TrimSpace(q.LastEducationMajor),
		strings.TrimSpace(q.Occupation),
		strings.TrimSpace(q.Position),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
		strconv.Itoa(q.Page),
		strconv.Itoa(q.PerPage),
	)

	kCount := utils.CountListKey(
		FamilyPrefixList,
		strings.TrimSpace(q.Search),
		utils.UUIDOrNil(q.UserID),
		strings.ToUpper(strings.TrimSpace(q.Relation)),
		func() string {
			if q.IsDependent == nil {
				return ""
			}
			if *q.IsDependent {
				return "true"
			}
			return "false"
		}(),
		utils.StrOrNil(q.BirthFrom),
		utils.StrOrNil(q.BirthTo),
		strings.ToUpper(strings.TrimSpace(q.Gender)),
		strings.ToUpper(strings.TrimSpace(q.LastEducationLevel)),
		strings.TrimSpace(q.LastEducationMajor),
		strings.TrimSpace(q.Occupation),
		strings.TrimSpace(q.Position),
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_user.families fm" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(
		total,
		utils.PageParams{Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order},
	)

	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortFamilyCols, "fm.created_at")

	var cached struct {
		Items []responses.Family
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	orderParts := []string{
		"(" + strings.TrimSpace(familyRelationOrderExpr) + ") ASC",
		"(" + strings.TrimSpace(familyEffectiveDateExpr) + ") ASC NULLS LAST",
		"fm.id ASC",
	}
	if strings.TrimSpace(col) != "" && strings.TrimSpace(col) != "fm.id" {
		orderParts = []string{
			"(" + strings.TrimSpace(familyRelationOrderExpr) + ") ASC",
			"(" + strings.TrimSpace(familyEffectiveDateExpr) + ") ASC NULLS LAST",
			col + " " + dir,
			"fm.id ASC",
		}
	}

	sqlList := `
	WITH ranked AS (
		SELECT
			fm.*,
			ROW_NUMBER() OVER (
				PARTITION BY fm.user_id, fm.relation
				ORDER BY (` + strings.TrimSpace(familyEffectiveDateExpr) + `) ASC NULLS LAST, fm.id ASC
			) AS order_no
		FROM sc_user.families fm
	)
	SELECT
		fm.id,
		fm.user_id,
		fm.order_no,
		fm.relation,
		fm.name,
		fm.birth_date,
		fm.marital_date,
		fm.gender,
		fm.phone,
		fm.last_education_level,
		fm.last_education_major,
		fm.occupation,
		fm.position,
		fm.is_dependent,
		fm.updated_at,
		fm.created_at,
		json_build_object(
			'id', u.id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name',  u.last_name,
			'nickname', u.nickname
		) AS user
	FROM ranked fm
	LEFT JOIN sc_user.users u ON u.id = fm.user_id
	` + ws +
		" ORDER BY " + strings.Join(orderParts, ", ") +
		" LIMIT " + fmt.Sprint(limit) +
		" OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Family
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
