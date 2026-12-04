package models

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/user/payloads"
	"example.com/jkerp/erp/backend/internal/user/responses"
	"example.com/jkerp/erp/backend/utils"
)

// UserModel ...
type UserModel struct{ Cache utils.Cache }

// NewUserModel ...
func NewUserModel(cache utils.Cache) *UserModel { return &UserModel{Cache: cache} }

// prefix ...
const (
	UserPrefixDetail = "user"
	UserPrefixList   = "users"
)

// sort ...
var sortUserCols = map[string]string{
	"nip":        "u.nip",
	"first_name": "u.first_name",
	"last_name":  "u.last_name",
	"created_at": "u.created_at",
	"updated_at": "u.updated_at",
}

// GetOne ...
func (m UserModel) GetOne(ctx context.Context, id uuid.UUID) (responses.User, error) {
	key := utils.DetailKey(UserPrefixDetail, id)
	var one responses.User
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
	SELECT
		u.id,
		u.nip,
		u.first_name,
		u.last_name,
		u.nickname,
		u.gender,
		u.birth_place,
		u.birth_date,
		u.blood_type,
		u.height,
		u.weight,
		u.photo_url,
		COALESCE(st.marital_status::text, 'SINGLE') AS marital_status,
		json_build_object(
			'id', a.id,
			'email', a.email,
			'role', a.role,
			'is_active', a.is_active
		) AS auth,
		json_build_object(
			'id', ec.id,
			'start_date', ec.start_date,
			'end_date', ec.end_date,
			'status', ec.status,
			'attendance_mode', ec.attendance_mode,
			'bank_name', ec.bank_name,
			'bank_account_no', ec.bank_account_no
		) AS contract,
		json_build_object('id', c.id,  'name', c.name)  AS company,
		json_build_object('id', o.id,  'name', o.name)  AS office,
		json_build_object('id', d.id,  'name', d.name)  AS department,
		json_build_object('id', p.id,  'name', p.name)  AS position,
		json_build_object('id', pl.id, 'name', pl.name) AS position_level,
		json_build_object('id', ws.id, 'name', ws.name) AS work_schedule,
		ct.contacts,
		ad.addresses,
		ed.educations,
		dc.documents,
		fm.families,
		u.updated_at,
		u.created_at
	FROM sc_user.users u
	LEFT JOIN sc_auth.auth a ON a.id = u.auth_id
	LEFT JOIN sc_user.statuses st ON st.user_id = u.id
	LEFT JOIN LATERAL (
		SELECT
			ec1.id,
			ec1.start_date,
			ec1.end_date,
			ec1.status,
			ec1.attendance_mode,
			ec1.bank_name,
			ec1.bank_account_no,
			ec1.company_id,
			ec1.office_id,
			ec1.department_id,
			ec1.position_id,
			ec1.work_schedules_id
		FROM sc_contract.contracts ec1
		WHERE ec1.user_id = u.id
		ORDER BY (ec1.status = 'ACTIVE') DESC, ec1.start_date DESC
		LIMIT 1
	) ec ON TRUE
	LEFT JOIN sc_company.companies        c  ON c.id  = ec.company_id
	LEFT JOIN sc_company.offices          o  ON o.id  = ec.office_id
	LEFT JOIN sc_company.departments      d  ON d.id  = ec.department_id
	LEFT JOIN sc_company.positions        p  ON p.id  = ec.position_id
	LEFT JOIN sc_company.position_levels  pl ON pl.id = p.position_level_id
	LEFT JOIN sc_company.work_schedules   ws ON ws.id = ec.work_schedules_id
	LEFT JOIN LATERAL (
		SELECT row_to_json(ct.*) AS contacts
		FROM sc_user.contacts ct
		WHERE ct.user_id = u.id
		LIMIT 1
	) ct ON TRUE
	LEFT JOIN LATERAL (
		SELECT NULLIF(json_agg(row_to_json(ad.*))::jsonb,'[]'::jsonb)::json AS addresses
		FROM sc_user.addresses ad
		WHERE ad.user_id = u.id
	) ad ON TRUE
	LEFT JOIN LATERAL (
		SELECT NULLIF(json_agg(row_to_json(ed.*))::jsonb,'[]'::jsonb)::json AS educations
		FROM sc_user.educations ed
		WHERE ed.user_id = u.id
	) ed ON TRUE
	LEFT JOIN LATERAL (
		SELECT NULLIF(json_agg(row_to_json(dc.*))::jsonb,'[]'::jsonb)::json AS documents
		FROM sc_user.documents dc
		WHERE dc.user_id = u.id
	) dc ON TRUE
	LEFT JOIN LATERAL (
		WITH ranked AS (
			SELECT
				fm1.id,
				fm1.user_id,
				fm1.relation,
				fm1.name,
				fm1.birth_date,
				fm1.marital_date,
				fm1.gender,
				fm1.phone,
				fm1.last_education_level,
				fm1.last_education_major,
				fm1.occupation,
				fm1.position,
				fm1.is_dependent,
				fm1.updated_at,
				fm1.created_at,
				ROW_NUMBER() OVER (
					PARTITION BY fm1.user_id, fm1.relation
					ORDER BY (
						CASE
							WHEN fm1.relation = 'SPOUSE' THEN fm1.marital_date
							ELSE fm1.birth_date
						END
					) ASC NULLS LAST, fm1.id ASC
				) AS order_no
			FROM sc_user.families fm1
			WHERE fm1.user_id = u.id
		)
		SELECT NULLIF(
			json_agg(
				row_to_json(ranked)
				ORDER BY
					CASE ranked.relation
						WHEN 'SPOUSE' THEN 1
						WHEN 'CHILD' THEN 2
						WHEN 'PARENT' THEN 3
						WHEN 'SIBLING' THEN 4
						ELSE 99
					END ASC,
					CASE
						WHEN ranked.relation = 'SPOUSE' THEN ranked.marital_date
						ELSE ranked.birth_date
					END ASC NULLS LAST,
					ranked.id ASC
			)::jsonb,
			'[]'::jsonb
		)::json AS families
		FROM ranked
	) fm ON TRUE
	WHERE u.id = $1
	LIMIT 1;
	`

	var list []responses.User
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.User{}, err
	}
	if len(list) == 0 {
		return responses.User{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m UserModel) GetAll(ctx context.Context, qy responses.UserQuery) (items []responses.User, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(
			fmt.Sprintf(
				"(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR u.nickname ILIKE $%d OR a.email ILIKE $%d)",
				len(args)+1, len(args)+2, len(args)+3, len(args)+4, len(args)+5,
			),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if qy.PositionID != nil {
		add(fmt.Sprintf("ec.position_id = $%d", len(args)+1), *qy.PositionID)
	}
	if qy.CompanyID != nil {
		add(fmt.Sprintf("ec.company_id = $%d", len(args)+1), *qy.CompanyID)
	}
	if qy.OfficeID != nil {
		add(fmt.Sprintf("ec.office_id = $%d", len(args)+1), *qy.OfficeID)
	}
	if qy.DepartmentID != nil {
		add(fmt.Sprintf("ec.department_id = $%d", len(args)+1), *qy.DepartmentID)
	}
	if s := strings.TrimSpace(qy.Gender); s != "" {
		add(fmt.Sprintf("u.gender = $%d", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(qy.BloodType); s != "" {
		add(fmt.Sprintf("u.blood_type = $%d", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(qy.MaritalStatus); s != "" {
		add(fmt.Sprintf("st.marital_status = $%d", len(args)+1), strings.ToUpper(s))
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	kList := utils.ListKey(
		UserPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.CompanyID),
		utils.UUIDOrNil(qy.OfficeID),
		utils.UUIDOrNil(qy.DepartmentID),
		utils.UUIDOrNil(qy.PositionID),
		strings.ToUpper(strings.TrimSpace(qy.Gender)),
		strings.ToUpper(strings.TrimSpace(qy.BloodType)),
		strings.ToUpper(strings.TrimSpace(qy.MaritalStatus)),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		strconv.Itoa(qy.Page),
		strconv.Itoa(qy.PerPage),
	)
	kCount := utils.CountListKey(
		UserPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.CompanyID),
		utils.UUIDOrNil(qy.OfficeID),
		utils.UUIDOrNil(qy.DepartmentID),
		utils.UUIDOrNil(qy.PositionID),
		strings.ToUpper(strings.TrimSpace(qy.Gender)),
		strings.ToUpper(strings.TrimSpace(qy.BloodType)),
		strings.ToUpper(strings.TrimSpace(qy.MaritalStatus)),
	)

	baseFrom := `
	FROM sc_user.users u
	LEFT JOIN sc_auth.auth a ON a.id = u.auth_id
	LEFT JOIN sc_user.statuses st ON st.user_id = u.id
	LEFT JOIN LATERAL (
		SELECT
			ec1.id,
			ec1.start_date,
			ec1.end_date,
			ec1.status,
			ec1.attendance_mode,
			ec1.bank_name,
			ec1.bank_account_no,
			ec1.company_id,
			ec1.office_id,
			ec1.department_id,
			ec1.position_id,
			ec1.work_schedules_id
		FROM sc_contract.contracts ec1
		WHERE ec1.user_id = u.id
		ORDER BY (ec1.status = 'ACTIVE') DESC, ec1.start_date DESC
		LIMIT 1
	) ec ON TRUE
	LEFT JOIN sc_company.companies        c  ON c.id  = ec.company_id
	LEFT JOIN sc_company.offices          o  ON o.id  = ec.office_id
	LEFT JOIN sc_company.departments      d  ON d.id  = ec.department_id
	LEFT JOIN sc_company.positions        p  ON p.id  = ec.position_id
	LEFT JOIN sc_company.position_levels  pl ON pl.id = p.position_level_id
	LEFT JOIN sc_company.work_schedules   ws ON ws.id = ec.work_schedules_id
	LEFT JOIN LATERAL (
		SELECT row_to_json(ct.*) AS contacts
		FROM sc_user.contacts ct
		WHERE ct.user_id = u.id
		LIMIT 1
	) ct ON TRUE
	LEFT JOIN LATERAL (
		SELECT NULLIF(json_agg(row_to_json(ad.*))::jsonb,'[]'::jsonb)::json AS addresses
		FROM sc_user.addresses ad
		WHERE ad.user_id = u.id
	) ad ON TRUE
	LEFT JOIN LATERAL (
		SELECT NULLIF(json_agg(row_to_json(ed.*))::jsonb,'[]'::jsonb)::json AS educations
		FROM sc_user.educations ed
		WHERE ed.user_id = u.id
	) ed ON TRUE
	LEFT JOIN LATERAL (
		SELECT NULLIF(json_agg(row_to_json(dc.*))::jsonb,'[]'::jsonb)::json AS documents
		FROM sc_user.documents dc
		WHERE dc.user_id = u.id
	) dc ON TRUE
	LEFT JOIN LATERAL (
		WITH ranked AS (
			SELECT
				fm1.id,
				fm1.user_id,
				fm1.relation,
				fm1.name,
				fm1.birth_date,
				fm1.marital_date,
				fm1.gender,
				fm1.phone,
				fm1.last_education_level,
				fm1.last_education_major,
				fm1.occupation,
				fm1.position,
				fm1.is_dependent,
				fm1.updated_at,
				fm1.created_at,
				ROW_NUMBER() OVER (
					PARTITION BY fm1.user_id, fm1.relation
					ORDER BY (
						CASE
							WHEN fm1.relation = 'SPOUSE' THEN fm1.marital_date
							ELSE fm1.birth_date
						END
					) ASC NULLS LAST, fm1.id ASC
				) AS order_no
			FROM sc_user.families fm1
			WHERE fm1.user_id = u.id
		)
		SELECT NULLIF(
			json_agg(
				row_to_json(ranked)
				ORDER BY
					CASE ranked.relation
						WHEN 'SPOUSE' THEN 1
						WHEN 'CHILD' THEN 2
						WHEN 'PARENT' THEN 3
						WHEN 'SIBLING' THEN 4
						ELSE 99
					END ASC,
					CASE
						WHEN ranked.relation = 'SPOUSE' THEN ranked.marital_date
						ELSE ranked.birth_date
					END ASC NULLS LAST,
					ranked.id ASC
			)::jsonb,
			'[]'::jsonb
		)::json AS families
		FROM ranked
	) fm ON TRUE
	`

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM (" + "SELECT u.id " + baseFrom + ws + ") x"
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	noPagination := qy.Page <= 0 && qy.PerPage <= 0

	page := qy.Page
	perPage := qy.PerPage
	if noPagination {
		page = 1
		if total > 0 {
			perPage = int(total)
		} else {
			perPage = 1
		}
	}

	limit, offset, meta := utils.Paginate(
		total,
		utils.PageParams{
			Page:    page,
			PerPage: perPage,
			Sort:    qy.Sort,
			Order:   qy.Order,
		},
	)
	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, sortUserCols, "u.created_at")

	var cached struct {
		Items []responses.User
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	selectCols := `
u.id,
u.nip,
u.first_name,
u.last_name,
u.nickname,
u.gender,
u.birth_place,
u.birth_date,
u.blood_type,
u.height,
u.weight,
u.photo_url,
COALESCE(st.marital_status::text, 'SINGLE') AS marital_status,
json_build_object(
	'id', a.id,
	'email', a.email,
	'role', a.role,
	'is_active', a.is_active
) AS auth,
json_build_object(
	'id', ec.id,
	'start_date', ec.start_date,
	'end_date', ec.end_date,
	'status', ec.status,
	'attendance_mode', ec.attendance_mode,
	'bank_name', ec.bank_name,
	'bank_account_no', ec.bank_account_no
) AS contract,
json_build_object('id', c.id,  'name', c.name)  AS company,
json_build_object('id', o.id,  'name', o.name)  AS office,
json_build_object('id', d.id,  'name', d.name)  AS department,
json_build_object('id', p.id,  'name', p.name)  AS position,
json_build_object('id', pl.id, 'name', pl.name) AS position_level,
json_build_object('id', ws.id, 'name', ws.name) AS work_schedule,
ct.contacts,
ad.addresses,
ed.educations,
dc.documents,
fm.families,
u.updated_at,
u.created_at
`

	sqlList := "SELECT " + selectCols + baseFrom + ws +
		" ORDER BY " + col + " " + dir

	if !noPagination {
		sqlList += " LIMIT " + fmt.Sprint(limit) +
			" OFFSET " + fmt.Sprint(offset)
	}

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.User
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}

// GetAllByEmployee ...
func (m UserModel) GetAllByEmployee(ctx context.Context, qy responses.UserQuery) (items []responses.UserByEmployee, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(
			fmt.Sprintf(
				"(u.nip ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d OR u.nickname ILIKE $%d OR a.email ILIKE $%d)",
				len(args)+1, len(args)+2, len(args)+3, len(args)+4, len(args)+5,
			),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}

	add(fmt.Sprintf("a.is_active = $%d", len(args)+1), true)

	if qy.PositionID != nil {
		add(fmt.Sprintf("ec.position_id = $%d", len(args)+1), *qy.PositionID)
	}
	if qy.CompanyID != nil {
		add(fmt.Sprintf("ec.company_id = $%d", len(args)+1), *qy.CompanyID)
	}
	if qy.OfficeID != nil {
		add(fmt.Sprintf("ec.office_id = $%d", len(args)+1), *qy.OfficeID)
	}
	if qy.DepartmentID != nil {
		add(fmt.Sprintf("ec.department_id = $%d", len(args)+1), *qy.DepartmentID)
	}
	if s := strings.TrimSpace(qy.Gender); s != "" {
		add(fmt.Sprintf("u.gender = $%d", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(qy.BloodType); s != "" {
		add(fmt.Sprintf("u.blood_type = $%d", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(qy.MaritalStatus); s != "" {
		add(fmt.Sprintf("st.marital_status = $%d", len(args)+1), strings.ToUpper(s))
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	kList := utils.ListKey(
		UserPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.CompanyID),
		utils.UUIDOrNil(qy.OfficeID),
		utils.UUIDOrNil(qy.DepartmentID),
		utils.UUIDOrNil(qy.PositionID),
		strings.ToUpper(strings.TrimSpace(qy.Gender)),
		strings.ToUpper(strings.TrimSpace(qy.BloodType)),
		strings.ToUpper(strings.TrimSpace(qy.MaritalStatus)),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		strconv.Itoa(qy.Page),
		strconv.Itoa(qy.PerPage),
		"by_employee",
	)
	kCount := utils.CountListKey(
		UserPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.CompanyID),
		utils.UUIDOrNil(qy.OfficeID),
		utils.UUIDOrNil(qy.DepartmentID),
		utils.UUIDOrNil(qy.PositionID),
		strings.ToUpper(strings.TrimSpace(qy.Gender)),
		strings.ToUpper(strings.TrimSpace(qy.BloodType)),
		strings.ToUpper(strings.TrimSpace(qy.MaritalStatus)),
		"by_employee",
	)

	baseFrom := `
	FROM sc_user.users u
	LEFT JOIN sc_auth.auth a ON a.id = u.auth_id
	LEFT JOIN sc_user.statuses st ON st.user_id = u.id
	LEFT JOIN LATERAL (
		SELECT
			ec1.id,
			ec1.start_date,
			ec1.end_date,
			ec1.status,
			ec1.attendance_mode,
			ec1.bank_name,
			ec1.bank_account_no,
			ec1.company_id,
			ec1.office_id,
			ec1.department_id,
			ec1.position_id,
			ec1.work_schedules_id
		FROM sc_contract.contracts ec1
		WHERE ec1.user_id = u.id
		ORDER BY (ec1.status = 'ACTIVE') DESC, ec1.start_date DESC
		LIMIT 1
	) ec ON TRUE
	LEFT JOIN sc_company.companies        c  ON c.id  = ec.company_id
	LEFT JOIN sc_company.offices          o  ON o.id  = ec.office_id
	LEFT JOIN sc_company.departments      d  ON d.id  = ec.department_id
	LEFT JOIN sc_company.positions        p  ON p.id  = ec.position_id
	LEFT JOIN sc_company.position_levels  pl ON pl.id = p.position_level_id
	LEFT JOIN sc_company.work_schedules   ws ON ws.id = ec.work_schedules_id
	LEFT JOIN LATERAL (
		SELECT row_to_json(ct.*) AS contacts
		FROM sc_user.contacts ct
		WHERE ct.user_id = u.id
		LIMIT 1
	) ct ON TRUE
	LEFT JOIN LATERAL (
		SELECT NULLIF(json_agg(row_to_json(ad.*))::jsonb,'[]'::jsonb)::json AS addresses
		FROM sc_user.addresses ad
		WHERE ad.user_id = u.id
	) ad ON TRUE
	LEFT JOIN LATERAL (
		SELECT NULLIF(json_agg(row_to_json(ed.*))::jsonb,'[]'::jsonb)::json AS educations
		FROM sc_user.educations ed
		WHERE ed.user_id = u.id
	) ed ON TRUE
	LEFT JOIN LATERAL (
		SELECT NULLIF(json_agg(row_to_json(dc.*))::jsonb,'[]'::jsonb)::json AS documents
		FROM sc_user.documents dc
		WHERE dc.user_id = u.id
	) dc ON TRUE
	LEFT JOIN LATERAL (
		WITH ranked AS (
			SELECT
				fm1.id,
				fm1.user_id,
				fm1.relation,
				fm1.name,
				fm1.birth_date,
				fm1.marital_date,
				fm1.gender,
				fm1.phone,
				fm1.last_education_level,
				fm1.last_education_major,
				fm1.occupation,
				fm1.position,
				fm1.is_dependent,
				fm1.updated_at,
				fm1.created_at,
				ROW_NUMBER() OVER (
					PARTITION BY fm1.user_id, fm1.relation
					ORDER BY (
						CASE
							WHEN fm1.relation = 'SPOUSE' THEN fm1.marital_date
							ELSE fm1.birth_date
						END
					) ASC NULLS LAST, fm1.id ASC
				) AS order_no
			FROM sc_user.families fm1
			WHERE fm1.user_id = u.id
		)
		SELECT NULLIF(
			json_agg(
				row_to_json(ranked)
				ORDER BY
					CASE ranked.relation
						WHEN 'SPOUSE' THEN 1
						WHEN 'CHILD' THEN 2
						WHEN 'PARENT' THEN 3
						WHEN 'SIBLING' THEN 4
						ELSE 99
					END ASC,
					CASE
						WHEN ranked.relation = 'SPOUSE' THEN ranked.marital_date
						ELSE ranked.birth_date
					END ASC NULLS LAST,
					ranked.id ASC
			)::jsonb,
			'[]'::jsonb
		)::json AS families
		FROM ranked
	) fm ON TRUE
	`

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM (" + "SELECT u.id " + baseFrom + ws + ") x"
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	noPagination := qy.Page <= 0 && qy.PerPage <= 0

	page := qy.Page
	perPage := qy.PerPage
	if noPagination {
		page = 1
		if total > 0 {
			perPage = int(total)
		} else {
			perPage = 1
		}
	}

	limit, offset, meta := utils.Paginate(
		total,
		utils.PageParams{
			Page:    page,
			PerPage: perPage,
			Sort:    qy.Sort,
			Order:   qy.Order,
		},
	)
	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, sortUserCols, "u.created_at")

	var cached struct {
		Items []responses.UserByEmployee
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	selectCols := `
	u.id,
	u.nip,
	u.first_name,
	u.last_name,
	u.nickname,
	u.gender,
	a.role,
	u.photo_url,
	json_build_object('id', c.id, 'name', c.name) AS company,
	json_build_object('id', o.id, 'name', o.name) AS office,
	json_build_object('id', d.id, 'name', d.name) AS department,
	json_build_object('id', p.id, 'name', p.name) AS position,
	json_build_object('id', pl.id, 'name', pl.name) AS position_level,
	u.updated_at,
	u.created_at
	`

	sqlList := "SELECT " + selectCols + baseFrom + ws +
		" ORDER BY " + col + " " + dir

	if !noPagination {
		sqlList += " LIMIT " + fmt.Sprint(limit) +
			" OFFSET " + fmt.Sprint(offset)
	}

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.UserByEmployee
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}

// Create ...
func (m UserModel) Create(ctx context.Context, form payloads.CreateUserForm) (uuid.UUID, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return uuid.Nil, err
	}
	defer func() { _ = utils.TxSafeRollback(tx) }()

	now := time.Now()

	role := "EMPLOYEE"
	if form.Role != nil && strings.TrimSpace(*form.Role) != "" {
		role = strings.ToUpper(strings.TrimSpace(*form.Role))
	}

	email := strings.ToLower(strings.TrimSpace(form.Email))
	pass := uuid.NewString()
	if form.Password != nil && strings.TrimSpace(*form.Password) != "" {
		pass = strings.TrimSpace(*form.Password)
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return uuid.Nil, err
	}

	var authID uuid.UUID
	if err := tx.QueryRowContext(
		ctx,
		`
		INSERT INTO sc_auth.auth (id, email, password, role, is_active, created_at, updated_at)
		VALUES (gen_random_uuid(), $1, $2, $3, TRUE, $4, $4)
		RETURNING id
	`,
		email,
		string(hashed),
		role,
		now,
	).Scan(&authID); err != nil {
		return uuid.Nil, err
	}

	birthDate, err := utils.ParseDatePtr(form.BirthDate)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid birth_date (expect YYYY-MM-DD): %w", err)
	}

	marital := "SINGLE"
	if form.MaritalStatus != nil && strings.TrimSpace(*form.MaritalStatus) != "" {
		marital = strings.ToUpper(strings.TrimSpace(*form.MaritalStatus))
	}

	taxStatus := "TK/0"

	var userID uuid.UUID
	if err := tx.QueryRowContext(
		ctx,
		`
		INSERT INTO sc_user.users (
			id,
			auth_id,
			nip,
			first_name,
			last_name,
			nickname,
			gender,
			birth_place,
			birth_date,
			blood_type,
			height,
			weight,
			photo_url,
			created_at,
			updated_at
		) VALUES (
			gen_random_uuid(),
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7,
			$8,
			$9,
			$10,
			$11,
			$12,
			$13,
			$13
		)
		RETURNING id
	`,
		authID,
		strings.TrimSpace(form.NIP),
		strings.TrimSpace(form.FirstName),
		utils.StrPtrTrim(form.LastName),
		utils.StrPtrTrim(form.Nickname),
		utils.StrPtrUpper(form.Gender),
		utils.StrPtrTrim(form.BirthPlace),
		birthDate,
		utils.StrPtrUpper(form.BloodType),
		form.Height,
		form.Weight,
		utils.StrPtrTrim(form.PhotoURL),
		now,
	).Scan(&userID); err != nil {
		return uuid.Nil, err
	}

	if _, err := tx.ExecContext(
		ctx,
		`
		INSERT INTO sc_user.statuses (
			id,
			user_id,
			marital_status,
			tax_status,
			created_at,
			updated_at
		) VALUES (
			gen_random_uuid(),
			$1,
			$2,
			$3,
			$4,
			$4
		)
		ON CONFLICT (user_id) DO UPDATE
		SET marital_status = EXCLUDED.marital_status,
		    tax_status     = EXCLUDED.tax_status,
		    updated_at     = EXCLUDED.updated_at
	`,
		userID,
		marital,
		taxStatus,
		now,
	); err != nil {
		return uuid.Nil, err
	}

	if err := tx.Commit(); err != nil {
		return uuid.Nil, err
	}
	return userID, nil
}

// Update ...
func (m UserModel) Update(ctx context.Context, id uuid.UUID, form payloads.UpdateUserForm) (int64, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = utils.TxSafeRollback(tx) }()

	var authID uuid.UUID
	if err := tx.QueryRowContext(ctx, `SELECT auth_id FROM sc_user.users WHERE id = $1`, id).Scan(&authID); err != nil {
		if err == sql.ErrNoRows {
			return 0, sql.ErrNoRows
		}
		return 0, err
	}

	var totalAff int64

	setA, argsA := []string{}, []interface{}{}
	if form.Email != nil {
		setA = append(setA, fmt.Sprintf("email = $%d", len(argsA)+1))
		argsA = append(argsA, strings.ToLower(strings.TrimSpace(*form.Email)))
	}
	if form.Role != nil {
		setA = append(setA, fmt.Sprintf("role = $%d", len(argsA)+1))
		argsA = append(argsA, strings.ToUpper(strings.TrimSpace(*form.Role)))
	}
	if form.Password != nil {
		hashed, err := bcrypt.GenerateFromPassword([]byte(strings.TrimSpace(*form.Password)), bcrypt.DefaultCost)
		if err != nil {
			return 0, err
		}
		setA = append(setA, fmt.Sprintf("password = $%d", len(argsA)+1))
		argsA = append(argsA, string(hashed))
	}
	if len(setA) > 0 {
		setA = append(setA, fmt.Sprintf("updated_at = $%d", len(argsA)+1))
		argsA = append(argsA, time.Now(), authID)
		res, err := tx.ExecContext(
			ctx,
			`UPDATE sc_auth.auth SET `+strings.Join(setA, ",")+` WHERE id = $`+fmt.Sprint(len(argsA)),
			argsA...,
		)
		if err != nil {
			return 0, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			totalAff += n
		}
	}

	setU, argsU := []string{}, []interface{}{}
	if form.NIP != nil {
		setU = append(setU, fmt.Sprintf("nip = $%d", len(argsU)+1))
		argsU = append(argsU, strings.TrimSpace(*form.NIP))
	}
	if form.FirstName != nil {
		setU = append(setU, fmt.Sprintf("first_name = $%d", len(argsU)+1))
		argsU = append(argsU, strings.TrimSpace(*form.FirstName))
	}
	if form.LastName != nil {
		setU = append(setU, fmt.Sprintf("last_name = $%d", len(argsU)+1))
		argsU = append(argsU, utils.StrPtrTrim(form.LastName))
	}
	if form.Nickname != nil {
		setU = append(setU, fmt.Sprintf("nickname = $%d", len(argsU)+1))
		argsU = append(argsU, utils.StrPtrTrim(form.Nickname))
	}
	if form.Gender != nil {
		setU = append(setU, fmt.Sprintf("gender = $%d", len(argsU)+1))
		argsU = append(argsU, utils.StrPtrUpper(form.Gender))
	}
	if form.BirthPlace != nil {
		setU = append(setU, fmt.Sprintf("birth_place = $%d", len(argsU)+1))
		argsU = append(argsU, utils.StrPtrTrim(form.BirthPlace))
	}
	if form.BirthDate != nil {
		bd, err := utils.ParseDatePtr(form.BirthDate)
		if err != nil {
			return 0, fmt.Errorf("invalid birth_date (expect YYYY-MM-DD): %w", err)
		}
		setU = append(setU, fmt.Sprintf("birth_date = $%d", len(argsU)+1))
		argsU = append(argsU, bd)
	}
	if form.BloodType != nil {
		setU = append(setU, fmt.Sprintf("blood_type = $%d", len(argsU)+1))
		argsU = append(argsU, utils.StrPtrUpper(form.BloodType))
	}
	if form.Height != nil {
		setU = append(setU, fmt.Sprintf("height = $%d", len(argsU)+1))
		argsU = append(argsU, form.Height)
	}
	if form.Weight != nil {
		setU = append(setU, fmt.Sprintf("weight = $%d", len(argsU)+1))
		argsU = append(argsU, form.Weight)
	}
	if form.PhotoURL != nil {
		setU = append(setU, fmt.Sprintf("photo_url = $%d", len(argsU)+1))
		argsU = append(argsU, utils.StrPtrTrim(form.PhotoURL))
	}

	if len(setU) > 0 {
		setU = append(setU, fmt.Sprintf("updated_at = $%d", len(argsU)+1))
		argsU = append(argsU, time.Now(), id)
		res, err := tx.ExecContext(
			ctx,
			`UPDATE sc_user.users SET `+strings.Join(setU, ",")+` WHERE id = $`+fmt.Sprint(len(argsU)),
			argsU...,
		)
		if err != nil {
			return 0, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			totalAff += n
		}
	}

	if form.MaritalStatus != nil {
		marital := strings.ToUpper(strings.TrimSpace(*form.MaritalStatus))
		if marital != "" {
			now := time.Now()
			taxStatus := "TK/0"

			res, err := tx.ExecContext(
				ctx,
				`
				INSERT INTO sc_user.statuses (
					id,
					user_id,
					marital_status,
					tax_status,
					created_at,
					updated_at
				) VALUES (
					gen_random_uuid(),
					$1,
					$2,
					$3,
					$4,
					$4
				)
				ON CONFLICT (user_id) DO UPDATE
				SET marital_status = EXCLUDED.marital_status,
				    tax_status     = EXCLUDED.tax_status,
				    updated_at     = EXCLUDED.updated_at
			`,
				id,
				marital,
				taxStatus,
				now,
			)
			if err != nil {
				return 0, err
			}
			if n, _ := res.RowsAffected(); n > 0 {
				totalAff += n
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return totalAff, nil
}

// Delete ...
func (m UserModel) Delete(ctx context.Context, id uuid.UUID) (int64, error) {
	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = utils.TxSafeRollback(tx) }()

	var authID uuid.UUID
	if err := tx.QueryRowContext(ctx, `SELECT auth_id FROM sc_user.users WHERE id = $1`, id).Scan(&authID); err != nil {
		if err == sql.ErrNoRows {
			return 0, sql.ErrNoRows
		}
		return 0, err
	}

	res, err := tx.ExecContext(ctx, `DELETE FROM sc_auth.auth WHERE id = $1`, authID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return 0, sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return n, nil
}
