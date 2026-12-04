package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/company/payloads"
	"example.com/jkerp/erp/backend/internal/company/responses"
	"example.com/jkerp/erp/backend/utils"
)

type DepartmentModel struct{ Cache utils.Cache }

func NewDepartmentModel(cache utils.Cache) *DepartmentModel {
	return &DepartmentModel{Cache: cache}
}

// cache prefixes
const (
	DepartmentPrefixDetail = "department"
	DepartmentPrefixList   = "departments"
)

// short cols
var sortDepartmentCols = map[string]string{
	"name":       "d.name",
	"created_at": "d.created_at",
	"updated_at": "d.updated_at",
}

func (m DepartmentModel) GetOne(ctx context.Context, id uuid.UUID) (responses.Department, error) {
	key := utils.DetailKey(DepartmentPrefixDetail, id)
	var one responses.Department
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.OfficeID != uuid.Nil {
		return one, nil
	}
	q := `
	SELECT
		d.id,
		d.office_id,
		d.director_id,
		d.manager_id,
		d.supervisor_id,
		d."name",
		d.updated_at,
		d.created_at,
		jsonb_build_object('id', o.id, 'name', o.name) AS office,
		CASE WHEN d.director_id   IS NOT NULL
				THEN jsonb_build_object('id', dir.id, 'first_name', dir.first_name, 'last_name', dir.last_name)
		END AS director,
		CASE WHEN d.manager_id    IS NOT NULL
				THEN jsonb_build_object('id', mgr.id, 'first_name', mgr.first_name, 'last_name', mgr.last_name)
		END AS manager,
		CASE WHEN d.supervisor_id IS NOT NULL
				THEN jsonb_build_object('id', sup.id, 'first_name', sup.first_name, 'last_name', sup.last_name)
		END AS supervisor
	FROM sc_company.departments d
	LEFT JOIN sc_company.offices o ON o.id = d.office_id
	LEFT JOIN sc_user.users dir ON dir.id = d.director_id
	LEFT JOIN sc_user.users mgr ON mgr.id = d.manager_id
	LEFT JOIN sc_user.users sup ON sup.id = d.supervisor_id
	WHERE d.id=$1 LIMIT 1`
	var list []responses.Department
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return responses.Department{}, err
	}
	if len(list) == 0 {
		return responses.Department{}, sql.ErrNoRows
	}
	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

func (m DepartmentModel) GetAll(ctx context.Context, q responses.DepartmentQuery) (items []responses.Department, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) { wheres = append(wheres, expr); args = append(args, vals...) }

	if s := strings.TrimSpace(q.Search); s != "" {
		add(fmt.Sprintf("(d.name ILIKE $%d)", len(args)+1), "%"+s+"%")
	}
	if q.OfficeID != nil {
		add(fmt.Sprintf("d.office_id = $%d", len(args)+1), *q.OfficeID)
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	officeIDPart := ""
	if q.OfficeID != nil {
		officeIDPart = q.OfficeID.String()
	}
	kList := utils.ListKey(
		DepartmentPrefixList,
		strings.TrimSpace(q.Search),
		officeIDPart,
		fmt.Sprintf("%d", q.Page),
		fmt.Sprintf("%d", q.PerPage),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
	)
	kCount := utils.CountListKey(
		DepartmentPrefixList,
		strings.TrimSpace(q.Search),
		officeIDPart,
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM sc_company.departments d LEFT JOIN sc_company.offices o ON o.id = d.office_id" + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{Page: q.Page, PerPage: q.PerPage, Sort: q.Sort, Order: q.Order})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortDepartmentCols, "d.created_at")

	var cached struct {
		Items []responses.Department
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
	SELECT
		d.id,
		d.office_id,
		d.director_id,
		d.manager_id,
		d.supervisor_id,
		d."name",
		d.updated_at,
		d.created_at,
		jsonb_build_object('id', o.id, 'name', o.name) AS office,
		CASE WHEN d.director_id   IS NOT NULL
				THEN jsonb_build_object('id', dir.id, 'first_name', dir.first_name, 'last_name', dir.last_name)
		END AS director,
		CASE WHEN d.manager_id    IS NOT NULL
				THEN jsonb_build_object('id', mgr.id, 'first_name', mgr.first_name, 'last_name', mgr.last_name)
		END AS manager,
		CASE WHEN d.supervisor_id IS NOT NULL
				THEN jsonb_build_object('id', sup.id, 'first_name', sup.first_name, 'last_name', sup.last_name)
		END AS supervisor
	FROM sc_company.departments d
	LEFT JOIN sc_company.offices o ON o.id = d.office_id
	LEFT JOIN sc_user.users dir ON dir.id = d.director_id
	LEFT JOIN sc_user.users mgr ON mgr.id = d.manager_id
	LEFT JOIN sc_user.users sup ON sup.id = d.supervisor_id
	` + ws + " ORDER BY " + col + " " + dir + " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)
	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.Department
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}

func (m DepartmentModel) OfficeExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var ok bool
	q := `SELECT EXISTS (SELECT 1 FROM sc_company.offices WHERE id=$1)`
	if err := db.GetDB().Db.QueryRowContext(ctx, q, id).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}

func (m DepartmentModel) UserExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var ok bool
	q := `SELECT EXISTS (SELECT 1 FROM sc_user.users WHERE id=$1)`
	if err := db.GetDB().Db.QueryRowContext(ctx, q, id).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}

func (m DepartmentModel) HasAnyLeader(ctx context.Context, userID uuid.UUID, exclude *uuid.UUID) (bool, error) {
	q := `
		SELECT EXISTS (
			SELECT 1
			FROM sc_company.departments d
			WHERE (d.director_id = $1 OR d.manager_id = $1 OR d.supervisor_id = $1)
			  AND ($2::uuid IS NULL OR d.id <> $2)
		)`
	var exists bool
	var ex interface{}
	if exclude != nil {
		ex = *exclude
	}
	if err := db.GetDB().Db.QueryRowContext(ctx, q, userID, ex).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

type LeaderOccupation struct {
	DepartmentID uuid.UUID `db:"department_id"`
	Name         string    `db:"name"`
	Role         string    `db:"role"`
}

func (m DepartmentModel) GetLeaderOccupations(ctx context.Context, userID uuid.UUID, exclude *uuid.UUID) ([]LeaderOccupation, error) {
	var ex interface{}
	if exclude != nil {
		ex = *exclude
	}
	q := `
		SELECT d.id AS department_id, d.name, 'director' AS role
		FROM sc_company.departments d
		WHERE d.director_id = $1 AND ($2::uuid IS NULL OR d.id <> $2)
		UNION ALL
		SELECT d.id AS department_id, d.name, 'manager' AS role
		FROM sc_company.departments d
		WHERE d.manager_id = $1 AND ($2::uuid IS NULL OR d.id <> $2)
		UNION ALL
		SELECT d.id AS department_id, d.name, 'supervisor' AS role
		FROM sc_company.departments d
		WHERE d.supervisor_id = $1 AND ($2::uuid IS NULL OR d.id <> $2)
	`
	var rows []LeaderOccupation
	if _, err := db.GetDB().Select(&rows, q, userID, ex); err != nil {
		return nil, err
	}
	return rows, nil
}

func (m DepartmentModel) HasActiveContractInDepartment(ctx context.Context, userID uuid.UUID, departmentID uuid.UUID) (bool, error) {
	q := `
		SELECT EXISTS (
			SELECT 1
			FROM sc_contract.contracts c
			WHERE c.user_id = $1
			  AND c.department_id = $2
			  AND c.status = 'ACTIVE'
			  AND c.start_date <= CURRENT_DATE
			  AND (c.end_date IS NULL OR c.end_date >= CURRENT_DATE)
		)`
	var ok bool
	if err := db.GetDB().Db.QueryRowContext(ctx, q, userID, departmentID).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}

func (m DepartmentModel) HasActiveContractInOffice(ctx context.Context, userID uuid.UUID, officeID uuid.UUID) (bool, error) {
	q := `
		SELECT EXISTS (
			SELECT 1
			FROM sc_contract.contracts c
			WHERE c.user_id = $1
			  AND c.office_id = $2
			  AND c.status = 'ACTIVE'
			  AND c.start_date <= CURRENT_DATE
			  AND (c.end_date IS NULL OR c.end_date >= CURRENT_DATE)
		)`
	var ok bool
	if err := db.GetDB().Db.QueryRowContext(ctx, q, userID, officeID).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}

func (m DepartmentModel) Create(ctx context.Context, form payloads.CreateDepartmentForm) (uuid.UUID, error) {
	cols := []string{"office_id", "name"}
	args := []interface{}{form.OfficeID, form.Name}

	if form.DirectorID != uuid.Nil {
		cols = append(cols, "director_id")
		args = append(args, form.DirectorID)
	}
	if form.ManagerID != uuid.Nil {
		cols = append(cols, "manager_id")
		args = append(args, form.ManagerID)
	}
	if form.SupervisorID != uuid.Nil {
		cols = append(cols, "supervisor_id")
		args = append(args, form.SupervisorID)
	}

	ph := make([]string, len(cols))
	for i := range ph {
		ph[i] = fmt.Sprintf("$%d", i+1)
	}

	q := fmt.Sprintf(
		"INSERT INTO sc_company.departments (%s) VALUES (%s) RETURNING id",
		strings.Join(cols, ", "),
		strings.Join(ph, ", "),
	)

	var id uuid.UUID
	if err := db.GetDB().Db.QueryRowContext(ctx, q, args...).Scan(&id); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (m DepartmentModel) Update(ctx context.Context, id uuid.UUID, form payloads.UpdateDepartmentForm) (int64, error) {
	sets := []string{}
	args := []interface{}{}
	add := func(expr string, v interface{}) { sets = append(sets, expr); args = append(args, v) }

	if form.OfficeID != nil {
		add(fmt.Sprintf("office_id = $%d", len(args)+1), *form.OfficeID)
	}
	if form.Name != nil {
		add(fmt.Sprintf(`"name" = $%d`, len(args)+1), *form.Name)
	}
	if form.DirectorID.Set {
		if !form.DirectorID.Valid {
			sets = append(sets, "director_id = NULL")
		} else {
			add(fmt.Sprintf("director_id = $%d", len(args)+1), form.DirectorID.Value)
		}
	}
	if form.ManagerID.Set {
		if !form.ManagerID.Valid {
			sets = append(sets, "manager_id = NULL")
		} else {
			add(fmt.Sprintf("manager_id = $%d", len(args)+1), form.ManagerID.Value)
		}
	}
	if form.SupervisorID.Set {
		if !form.SupervisorID.Valid {
			sets = append(sets, "supervisor_id = NULL")
		} else {
			add(fmt.Sprintf("supervisor_id = $%d", len(args)+1), form.SupervisorID.Value)
		}
	}

	if len(sets) == 0 {
		return 0, sql.ErrNoRows
	}

	q := fmt.Sprintf("UPDATE sc_company.departments SET %s WHERE id = $%d", strings.Join(sets, ", "), len(args)+1)
	args = append(args, id)

	res, err := db.GetDB().Db.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (m DepartmentModel) Delete(ctx context.Context, id uuid.UUID) (int64, error) {
	res, err := db.GetDB().Db.ExecContext(ctx, `DELETE FROM sc_company.departments WHERE id=$1`, id)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
