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

// EducationModel ...
type EducationModel struct{ Cache utils.Cache }

// NewEducationModel ...
func NewEducationModel(cache utils.Cache) *EducationModel { return &EducationModel{Cache: cache} }

const (
	EducationPrefixDetail = "education"
	EducationPrefixList   = "educations"
)

const educationLevelOrderExpr = `
CASE e.level
	WHEN 'PRIMARY' THEN 1
	WHEN 'LOWER_SECONDARY' THEN 2
	WHEN 'UPPER_SECONDARY' THEN 3
	WHEN 'VOCATIONAL' THEN 4
	WHEN 'DIPLOMA' THEN 5
	WHEN 'BACHELOR' THEN 6
	WHEN 'MASTER' THEN 7
	WHEN 'DOCTORATE' THEN 8
	ELSE 99
END
`

var sortEducationCols = map[string]string{
	"institution":      "e.institution_name",
	"institution_name": "e.institution_name",
	"location":         "e.location",
	"entry_year":       "e.entry_year",
	"graduation_year":  "e.graduation_year",
	"gpa":              "e.grade",
	"created_at":       "e.created_at",
	"updated_at":       "e.updated_at",
	"level":            strings.TrimSpace(educationLevelOrderExpr),
}

// GetOne ...
func (m EducationModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Education, error) {
	key := utils.DetailKey(EducationPrefixDetail, id)
	var one responses.Education
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
	SELECT
		e.id,
		e.user_id,
		e.level,
		e.institution_name,
		e.location,
		e.major,
		e.entry_year,
		e.graduation_year,
		e.grade,
		e.title,
		e.updated_at,
		e.created_at,
		json_build_object(
			'id', u.id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name',  u.last_name,
			'nickname', u.nickname
		) AS user
	FROM sc_user.educations e
	LEFT JOIN sc_user.users u ON u.id = e.user_id
	WHERE e.id = $1
	LIMIT 1`

	var list []responses.Education
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.Education{}, err
	}
	if len(list) == 0 {
		return responses.Education{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m EducationModel) GetAll(ctx context.Context, qy responses.EducationQuery) (items []responses.Education, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(
			fmt.Sprintf(
				"(e.institution_name ILIKE $%d OR e.location ILIKE $%d OR e.major ILIKE $%d OR e.title ILIKE $%d)",
				len(args)+1, len(args)+2, len(args)+3, len(args)+4,
			),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if qy.UserID != nil {
		add(fmt.Sprintf("e.user_id = $%d", len(args)+1), *qy.UserID)
	}
	if s := strings.TrimSpace(qy.Level); s != "" {
		add(fmt.Sprintf("e.level = $%d::sc_user.education_level", len(args)+1), strings.ToUpper(s))
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	kList := utils.ListKey(
		EducationPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.UserID),
		strings.ToUpper(strings.TrimSpace(qy.Level)),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		fmt.Sprintf("%d", qy.Page),
		fmt.Sprintf("%d", qy.PerPage),
	)

	kCount := utils.CountListKey(
		EducationPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.UserID),
		strings.ToUpper(strings.TrimSpace(qy.Level)),
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_user.educations e" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(
		total,
		utils.PageParams{Page: qy.Page, PerPage: qy.PerPage, Sort: qy.Sort, Order: qy.Order},
	)

	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, sortEducationCols, "e.created_at")

	var cached struct {
		Items []responses.Education
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	levelExpr := strings.TrimSpace(educationLevelOrderExpr)
	isLevelSort := strings.EqualFold(strings.TrimSpace(qy.Sort), "level") && strings.TrimSpace(col) == levelExpr

	orderParts := []string{}
	if isLevelSort {
		orderParts = append(orderParts, levelExpr+" "+dir)
	} else {
		orderParts = append(orderParts, col+" "+dir)
	}

	if strings.TrimSpace(col) != "e.created_at" {
		orderParts = append(orderParts, "e.created_at DESC")
	}
	orderParts = append(orderParts, "e.id ASC")

	sqlList := `
	SELECT
		e.id,
		e.user_id,
		e.level,
		e.institution_name,
		e.location,
		e.major,
		e.entry_year,
		e.graduation_year,
		e.grade,
		e.title,
		e.updated_at,
		e.created_at,
		json_build_object(
			'id', u.id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name',  u.last_name,
			'nickname', u.nickname
		) AS user
	FROM sc_user.educations e
	LEFT JOIN sc_user.users u ON u.id = e.user_id` +
		ws +
		" ORDER BY " + strings.Join(orderParts, ", ") +
		" LIMIT " + fmt.Sprint(limit) +
		" OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Education
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
