package models

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/summary/responses"
	"example.com/jkerp/erp/backend/utils"
)

// CompanySummaryModel ...
type CompanySummaryModel struct{ Cache utils.Cache }

// NewCompanySummaryModel ...
func NewCompanySummaryModel(cache utils.Cache) *CompanySummaryModel {
	return &CompanySummaryModel{Cache: cache}
}

const CompanySummaryPrefix = "summary_company"

// GetSummary ...
func (m CompanySummaryModel) GetSummary(ctx context.Context, q responses.CompanySummaryQuery) (responses.CompanySummary, error) {
	contractStatus := strings.TrimSpace(q.ContractStatus)
	if contractStatus == "" {
		contractStatus = "ACTIVE"
	}
	contractStatus = strings.ToUpper(contractStatus)

	key := utils.ListKey(
		CompanySummaryPrefix,
		utils.UUIDPtrString(q.CompanyID),
		utils.UUIDPtrString(q.OfficeID),
		utils.UUIDPtrString(q.DepartmentID),
		utils.UUIDPtrString(q.PositionID),
		contractStatus,
	)

	var cached responses.CompanySummary
	if ok, _ := m.Cache.GetJSON(ctx, key, &cached); ok {
		return cached, nil
	}

	out := responses.CompanySummary{
		CompanyID:      q.CompanyID,
		OfficeID:       q.OfficeID,
		DepartmentID:   q.DepartmentID,
		PositionID:     q.PositionID,
		ContractStatus: contractStatus,
		Companies:      []responses.CompanyNode{},
	}

	companyRows, err := db.GetDB().Db.QueryContext(ctx, `
SELECT c.id, c.name
FROM sc_company.companies c
WHERE ($1::uuid IS NULL OR c.id = $1::uuid)
ORDER BY c.name ASC
`, q.CompanyID)
	if err != nil {
		return responses.CompanySummary{}, err
	}
	defer func() { _ = companyRows.Close() }()

	companyMap := map[uuid.UUID]*responses.CompanyNode{}
	for companyRows.Next() {
		var cid uuid.UUID
		var name string
		if err := companyRows.Scan(&cid, &name); err != nil {
			return responses.CompanySummary{}, err
		}
		out.Companies = append(out.Companies, responses.CompanyNode{
			ID:      cid,
			Name:    name,
			Offices: []responses.OfficeNode{},
		})
	}
	if err := companyRows.Err(); err != nil {
		return responses.CompanySummary{}, err
	}

	for i := range out.Companies {
		c := &out.Companies[i]
		companyMap[c.ID] = c
	}

	out.TotalCompany = int64(len(out.Companies))
	if out.TotalCompany == 0 {
		_ = m.Cache.SetJSON(ctx, key, out, utils.WithJitter(30*time.Second, 10))
		return out, nil
	}

	officeRows, err := db.GetDB().Db.QueryContext(ctx, `
SELECT o.id, o.company_id, o.name
FROM sc_company.offices o
WHERE ($1::uuid IS NULL OR o.company_id = $1::uuid)
  AND ($2::uuid IS NULL OR o.id = $2::uuid)
ORDER BY o.name ASC
`, q.CompanyID, q.OfficeID)
	if err != nil {
		return responses.CompanySummary{}, err
	}
	defer func() { _ = officeRows.Close() }()

	officeMap := map[uuid.UUID]*responses.OfficeNode{}
	for officeRows.Next() {
		var oid, cid uuid.UUID
		var name string
		if err := officeRows.Scan(&oid, &cid, &name); err != nil {
			return responses.CompanySummary{}, err
		}
		cn := companyMap[cid]
		if cn == nil {
			continue
		}
		cn.Offices = append(cn.Offices, responses.OfficeNode{
			ID:          oid,
			CompanyID:   cid,
			Name:        name,
			Departments: []responses.DepartmentNode{},
		})
	}
	if err := officeRows.Err(); err != nil {
		return responses.CompanySummary{}, err
	}

	for _, cn := range companyMap {
		for i := range cn.Offices {
			o := &cn.Offices[i]
			officeMap[o.ID] = o
		}
	}

	deptRows, err := db.GetDB().Db.QueryContext(ctx, `
SELECT d.id, d.office_id, d.name
FROM sc_company.departments d
JOIN sc_company.offices o ON o.id = d.office_id
WHERE ($1::uuid IS NULL OR o.company_id = $1::uuid)
  AND ($2::uuid IS NULL OR o.id = $2::uuid)
  AND ($3::uuid IS NULL OR d.id = $3::uuid)
ORDER BY d.name ASC
`, q.CompanyID, q.OfficeID, q.DepartmentID)
	if err != nil {
		return responses.CompanySummary{}, err
	}
	defer func() { _ = deptRows.Close() }()

	deptMap := map[uuid.UUID]*responses.DepartmentNode{}
	for deptRows.Next() {
		var did, oid uuid.UUID
		var name string
		if err := deptRows.Scan(&did, &oid, &name); err != nil {
			return responses.CompanySummary{}, err
		}
		off := officeMap[oid]
		if off == nil {
			continue
		}
		off.Departments = append(off.Departments, responses.DepartmentNode{
			ID:        did,
			OfficeID:  oid,
			Name:      name,
			Positions: []responses.PositionNode{},
		})
	}
	if err := deptRows.Err(); err != nil {
		return responses.CompanySummary{}, err
	}

	for _, off := range officeMap {
		for i := range off.Departments {
			d := &off.Departments[i]
			deptMap[d.ID] = d
		}
	}

	posRows, err := db.GetDB().Db.QueryContext(ctx, `
SELECT p.id, p.department_id, p.name
FROM sc_company.positions p
JOIN sc_company.departments d ON d.id = p.department_id
JOIN sc_company.offices o ON o.id = d.office_id
WHERE ($1::uuid IS NULL OR o.company_id = $1::uuid)
  AND ($2::uuid IS NULL OR o.id = $2::uuid)
  AND ($3::uuid IS NULL OR d.id = $3::uuid)
  AND ($4::uuid IS NULL OR p.id = $4::uuid)
ORDER BY p.name ASC
`, q.CompanyID, q.OfficeID, q.DepartmentID, q.PositionID)
	if err != nil {
		return responses.CompanySummary{}, err
	}
	defer func() { _ = posRows.Close() }()

	for posRows.Next() {
		var pid, did uuid.UUID
		var name string
		if err := posRows.Scan(&pid, &did, &name); err != nil {
			return responses.CompanySummary{}, err
		}
		dep := deptMap[did]
		if dep == nil {
			continue
		}
		dep.Positions = append(dep.Positions, responses.PositionNode{
			ID:           pid,
			DepartmentID: did,
			Name:         name,
		})
	}
	if err := posRows.Err(); err != nil {
		return responses.CompanySummary{}, err
	}

	empByCompany := map[uuid.UUID]int64{}
	empByOffice := map[uuid.UUID]int64{}
	empByDept := map[uuid.UUID]int64{}
	empByPos := map[uuid.UUID]int64{}
	var totalEmp int64

	aggRows, err := db.GetDB().Db.QueryContext(ctx, `
SELECT
  ct.company_id,
  ct.office_id,
  ct.department_id,
  ct.position_id,
  COUNT(DISTINCT ct.user_id) AS employee_total
FROM sc_contract.contracts ct
WHERE ($1::uuid IS NULL OR ct.company_id = $1::uuid)
  AND ($2::uuid IS NULL OR ct.office_id = $2::uuid)
  AND ($3::uuid IS NULL OR ct.department_id = $3::uuid)
  AND ($4::uuid IS NULL OR ct.position_id = $4::uuid)
  AND LOWER(ct.status::text) = LOWER($5::text)
GROUP BY ct.company_id, ct.office_id, ct.department_id, ct.position_id
`, q.CompanyID, q.OfficeID, q.DepartmentID, q.PositionID, contractStatus)
	if err != nil {
		return responses.CompanySummary{}, err
	}
	defer func() { _ = aggRows.Close() }()

	for aggRows.Next() {
		var cid, oid, did, pid uuid.UUID
		var cnt int64
		if err := aggRows.Scan(&cid, &oid, &did, &pid, &cnt); err != nil {
			return responses.CompanySummary{}, err
		}
		totalEmp += cnt
		empByCompany[cid] += cnt
		empByOffice[oid] += cnt
		empByDept[did] += cnt
		empByPos[pid] += cnt
	}
	if err := aggRows.Err(); err != nil {
		return responses.CompanySummary{}, err
	}

	var totalOffice, totalDept, totalPos int64

	for i := range out.Companies {
		cn := &out.Companies[i]
		cn.EmployeeTotal = empByCompany[cn.ID]
		cn.OfficeTotal = int64(len(cn.Offices))
		totalOffice += cn.OfficeTotal

		for j := range cn.Offices {
			off := &cn.Offices[j]
			off.EmployeeTotal = empByOffice[off.ID]
			off.DepartmentTotal = int64(len(off.Departments))
			totalDept += off.DepartmentTotal

			for k := range off.Departments {
				dep := &off.Departments[k]
				dep.EmployeeTotal = empByDept[dep.ID]
				dep.PositionTotal = int64(len(dep.Positions))
				totalPos += dep.PositionTotal

				for x := range dep.Positions {
					pos := &dep.Positions[x]
					pos.EmployeeTotal = empByPos[pos.ID]
				}
			}
		}
	}

	out.TotalOffice = totalOffice
	out.TotalDepartment = totalDept
	out.TotalPosition = totalPos
	out.TotalEmployee = totalEmp

	_ = m.Cache.SetJSON(ctx, key, out, utils.WithJitter(30*time.Second, 10))
	return out, nil
}
