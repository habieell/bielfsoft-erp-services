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

// ContractModel ...
type ContractModel struct{ Cache utils.Cache }

// NewContractModel ...
func NewContractModel(cache utils.Cache) *ContractModel {
	return &ContractModel{Cache: cache}
}

const (
	// ContractPrefixDetail ...
	ContractPrefixDetail = "contract"
	// ContractPrefixList ...
	ContractPrefixList = "contracts"
)

var sortContractCols = map[string]string{
	"start_date":          "c.start_date",
	"end_date":            "c.end_date",
	"created_at":          "c.created_at",
	"updated_at":          "c.updated_at",
	"status":              "c.status",
	"attendance_mode":     "c.attendance_mode",
	"target_work_minutes": "c.target_work_minutes",
}

// GetOne ...
func (m ContractModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Contract, error) {
	key := utils.DetailKey(ContractPrefixDetail, id)

	var one responses.Contract
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
	SELECT
		c.id,
		c.user_id,
		c.company_id,
		c.office_id,
		c.department_id,
		c.position_id,
		c.work_schedules_id,
		c.attendance_mode,
		c.has_annual_leave,
		c.target_work_minutes,
		c.start_date,
		c.end_date,
		c.status::text AS status,
		c.bank_name,
		c.bank_account_no,
		json_build_object(
			'id', u.id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name', u.last_name
		) AS user_obj,
		json_build_object(
			'id', co.id,
			'name', co.name,
			'status', co.status
		) AS company,
		json_build_object(
			'id', o.id,
			'name', o.name,
			'office_type', o.office_type
		) AS office,
		CASE
			WHEN d.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', d.id,
				'name', d.name
			)
		END AS department,
		CASE
			WHEN p.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', p.id,
				'name', p.name
			)
		END AS position,
		CASE
			WHEN ws.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', ws.id,
				'name', ws.name
			)
		END AS work_schedule,
		CASE
			WHEN mu.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', mu.id,
				'nip', mu.nip,
				'first_name', mu.first_name,
				'last_name', mu.last_name
			)
		END AS manager,
		CASE
			WHEN du.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', du.id,
				'nip', du.nip,
				'first_name', du.first_name,
				'last_name', du.last_name
			)
		END AS director,
		CASE
			WHEN hu.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', hu.id,
				'nip', hu.nip,
				'first_name', hu.first_name,
				'last_name', hu.last_name
			)
		END AS hr,
		CASE
			WHEN fu.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', fu.id,
				'nip', fu.nip,
				'first_name', fu.first_name,
				'last_name', fu.last_name
			)
		END AS finance,
		(
			SELECT COALESCE(
				json_agg(
					json_build_object(
						'id',             alb.id,
						'year',           alb.year,
						'valid_from',     alb.valid_from,
						'valid_until',    alb.valid_until,
						'quota_days',     alb.quota_days,
						'remaining_days', alb.remaining_days,
						'note',           alb.note
					)
					ORDER BY alb.year, alb.valid_from
				),
				'[]'::json
			)
			FROM sc_attendance.annual_leave_balances alb
			WHERE alb.user_id = c.user_id
		) AS annual_leave_balances,
		(
			SELECT COALESCE(
				json_agg(
					json_build_object(
						'id',            cc.id,
						'amount',        cc.amount,
						'currency_code', cc.currency_code,
						'note',          cc.note,
						'component_type', json_build_object(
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
						)
					)
					ORDER BY ct.group_code, ct.display_group, ct.display_order, ct.name
				),
				'[]'::json
			)
			FROM sc_contract.contract_components cc
			JOIN sc_contract.contract_component_types ct
				ON ct.id = cc.component_type_id
			WHERE cc.contract_id = c.id
		) AS components,
		c.updated_at,
		c.created_at
	FROM sc_contract.contracts c
	JOIN sc_user.users u             ON u.id  = c.user_id
	JOIN sc_company.companies co     ON co.id = c.company_id
	JOIN sc_company.offices o        ON o.id  = c.office_id
	LEFT JOIN sc_company.departments d     ON d.id  = c.department_id
	LEFT JOIN sc_company.positions p       ON p.id  = c.position_id
	LEFT JOIN sc_company.work_schedules ws ON ws.id = c.work_schedules_id
	LEFT JOIN sc_user.users mu            ON mu.id = d.manager_id
	LEFT JOIN sc_user.users du            ON du.id = d.director_id
	LEFT JOIN sc_user.users hu            ON hu.id = o.hr_id
	LEFT JOIN sc_user.users fu            ON fu.id = o.finance_id
	WHERE c.id = $1
	LIMIT 1
	`

	var list []responses.Contract
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.Contract{}, err
	}
	if len(list) == 0 {
		return responses.Contract{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))

	return list[0], nil
}

// GetAll ...
func (m ContractModel) GetAll(ctx context.Context, q responses.ContractQuery) (items []responses.Contract, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		idx := len(args) + 1
		add(
			fmt.Sprintf("(u.nip ILIKE $%[1]d OR u.first_name ILIKE $%[1]d OR u.last_name ILIKE $%[1]d OR co.name ILIKE $%[1]d)", idx),
			"%"+s+"%",
		)
	}
	if q.UserID != nil {
		add(fmt.Sprintf("c.user_id = $%d", len(args)+1), *q.UserID)
	}
	if q.CompanyID != nil {
		add(fmt.Sprintf("c.company_id = $%d", len(args)+1), *q.CompanyID)
	}
	if q.OfficeID != nil {
		add(fmt.Sprintf("c.office_id = $%d", len(args)+1), *q.OfficeID)
	}
	if q.DepartmentID != nil {
		add(fmt.Sprintf("c.department_id = $%d", len(args)+1), *q.DepartmentID)
	}
	if q.PositionID != nil {
		add(fmt.Sprintf("c.position_id = $%d", len(args)+1), *q.PositionID)
	}
	if q.WorkScheduleID != nil {
		add(fmt.Sprintf("c.work_schedules_id = $%d", len(args)+1), *q.WorkScheduleID)
	}
	if s := strings.TrimSpace(q.Status); s != "" {
		add(fmt.Sprintf("c.status = $%d", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(q.AttendanceMode); s != "" {
		add(fmt.Sprintf("c.attendance_mode = $%d", len(args)+1), strings.ToUpper(s))
	}
	if q.HasAnnualLeave != nil {
		add(fmt.Sprintf("c.has_annual_leave = $%d", len(args)+1), *q.HasAnnualLeave)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	userPart, compPart, offPart, deptPart, posPart, wsPart := "", "", "", "", "", ""
	if q.UserID != nil {
		userPart = q.UserID.String()
	}
	if q.CompanyID != nil {
		compPart = q.CompanyID.String()
	}
	if q.OfficeID != nil {
		offPart = q.OfficeID.String()
	}
	if q.DepartmentID != nil {
		deptPart = q.DepartmentID.String()
	}
	if q.PositionID != nil {
		posPart = q.PositionID.String()
	}
	if q.WorkScheduleID != nil {
		wsPart = q.WorkScheduleID.String()
	}

	hasALPart := ""
	if q.HasAnnualLeave != nil {
		if *q.HasAnnualLeave {
			hasALPart = "true"
		} else {
			hasALPart = "false"
		}
	}

	statusPart := strings.ToUpper(strings.TrimSpace(q.Status))
	attModePart := strings.ToUpper(strings.TrimSpace(q.AttendanceMode))

	kList := utils.ListKey(
		ContractPrefixList,
		strings.TrimSpace(q.Search),
		userPart, compPart, offPart, deptPart, posPart, wsPart,
		statusPart,
		attModePart,
		hasALPart,
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	)
	kCount := utils.CountListKey(
		ContractPrefixList,
		strings.TrimSpace(q.Search),
		userPart, compPart, offPart, deptPart, posPart, wsPart,
		statusPart,
		attModePart,
		hasALPart,
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
		SELECT COUNT(1)
		FROM sc_contract.contracts c
		JOIN sc_user.users u             ON u.id  = c.user_id
		JOIN sc_company.companies co     ON co.id = c.company_id
		JOIN sc_company.offices o        ON o.id  = c.office_id
		LEFT JOIN sc_company.departments d     ON d.id  = c.department_id
		LEFT JOIN sc_company.positions p       ON p.id  = c.position_id
		LEFT JOIN sc_company.work_schedules ws ON ws.id = c.work_schedules_id
		` + ws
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
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortContractCols, "c.created_at")

	var cached struct {
		Items []responses.Contract
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
	SELECT
		c.id,
		c.user_id,
		c.company_id,
		c.office_id,
		c.department_id,
		c.position_id,
		c.work_schedules_id,
		c.attendance_mode,
		c.has_annual_leave,
		c.target_work_minutes,
		c.start_date,
		c.end_date,
		c.status::text AS status,
		c.bank_name,
		c.bank_account_no,
		json_build_object(
			'id', u.id,
			'nip', u.nip,
			'first_name', u.first_name,
			'last_name', u.last_name
		) AS user_obj,
		json_build_object(
			'id', co.id,
			'name', co.name,
			'status', co.status
		) AS company,
		json_build_object(
			'id', o.id,
			'name', o.name,
			'office_type', o.office_type
		) AS office,
		CASE
			WHEN d.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', d.id,
				'name', d.name
			)
		END AS department,
		CASE
			WHEN p.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', p.id,
				'name', p.name
			)
		END AS position,
		CASE
			WHEN ws.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', ws.id,
				'name', ws.name
			)
		END AS work_schedule,
		CASE
			WHEN mu.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', mu.id,
				'nip', mu.nip,
				'first_name', mu.first_name,
				'last_name', mu.last_name
			)
		END AS manager,
		CASE
			WHEN du.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', du.id,
				'nip', du.nip,
				'first_name', du.first_name,
				'last_name', du.last_name
			)
		END AS director,
		CASE
			WHEN hu.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', hu.id,
				'nip', hu.nip,
				'first_name', hu.first_name,
				'last_name', hu.last_name
			)
		END AS hr,
		CASE
			WHEN fu.id IS NULL THEN NULL
			ELSE json_build_object(
				'id', fu.id,
				'nip', fu.nip,
				'first_name', fu.first_name,
				'last_name', fu.last_name
			)
		END AS finance,
		(
			SELECT COALESCE(
				json_agg(
					json_build_object(
						'id',             alb.id,
						'year',           alb.year,
						'valid_from',     alb.valid_from,
						'valid_until',    alb.valid_until,
						'quota_days',     alb.quota_days,
						'remaining_days', alb.remaining_days,
						'note',           alb.note
					)
					ORDER BY alb.year, alb.valid_from
				),
				'[]'::json
			)
			FROM sc_attendance.annual_leave_balances alb
			WHERE alb.user_id = c.user_id
		) AS annual_leave_balances,
		c.updated_at,
		c.created_at
	FROM sc_contract.contracts c
	JOIN sc_user.users u             ON u.id  = c.user_id
	JOIN sc_company.companies co     ON co.id = c.company_id
	JOIN sc_company.offices o        ON o.id  = c.office_id
	LEFT JOIN sc_company.departments d     ON d.id  = c.department_id
	LEFT JOIN sc_company.positions p       ON p.id  = c.position_id
	LEFT JOIN sc_company.work_schedules ws ON ws.id = c.work_schedules_id
	LEFT JOIN sc_user.users mu            ON mu.id = d.manager_id
	LEFT JOIN sc_user.users du            ON du.id = d.director_id
	LEFT JOIN sc_user.users hu            ON hu.id = o.hr_id
	LEFT JOIN sc_user.users fu            ON fu.id = o.finance_id
	` + ws + " ORDER BY " + col + " " + dir +
		" LIMIT " + fmt.Sprint(limit) +
		" OFFSET " + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Contract
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
