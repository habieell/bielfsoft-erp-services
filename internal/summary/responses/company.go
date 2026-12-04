package responses

import "github.com/google/uuid"

// CompanySummaryQuery ...
type CompanySummaryQuery struct {
	CompanyID      *uuid.UUID
	OfficeID       *uuid.UUID
	DepartmentID   *uuid.UUID
	PositionID     *uuid.UUID
	ContractStatus string
}

// PositionNode ...
type PositionNode struct {
	ID            uuid.UUID `json:"id"`
	DepartmentID  uuid.UUID `json:"department_id"`
	Name          string    `json:"name"`
	EmployeeTotal int64     `json:"employee_total"`
}

// DepartmentNode ...
type DepartmentNode struct {
	ID            uuid.UUID      `json:"id"`
	OfficeID      uuid.UUID      `json:"office_id"`
	Name          string         `json:"name"`
	PositionTotal int64          `json:"position_total"`
	EmployeeTotal int64          `json:"employee_total"`
	Positions     []PositionNode `json:"positions,omitempty"`
}

// OfficeNode ...
type OfficeNode struct {
	ID              uuid.UUID        `json:"id"`
	CompanyID       uuid.UUID        `json:"company_id"`
	Name            string           `json:"name"`
	DepartmentTotal int64            `json:"department_total"`
	EmployeeTotal   int64            `json:"employee_total"`
	Departments     []DepartmentNode `json:"departments,omitempty"`
}

// CompanyNode ...
type CompanyNode struct {
	ID            uuid.UUID    `json:"id"`
	Name          string       `json:"name"`
	OfficeTotal   int64        `json:"office_total"`
	EmployeeTotal int64        `json:"employee_total"`
	Offices       []OfficeNode `json:"offices,omitempty"`
}

// CompanySummary ...
type CompanySummary struct {
	CompanyID      *uuid.UUID `json:"company_id,omitempty"`
	OfficeID       *uuid.UUID `json:"office_id,omitempty"`
	DepartmentID   *uuid.UUID `json:"department_id,omitempty"`
	PositionID     *uuid.UUID `json:"position_id,omitempty"`
	ContractStatus string     `json:"contract_status"`

	TotalCompany    int64 `json:"total_company"`
	TotalOffice     int64 `json:"total_office"`
	TotalDepartment int64 `json:"total_department"`
	TotalPosition   int64 `json:"total_position"`
	TotalEmployee   int64 `json:"total_employee"`

	Companies []CompanyNode `json:"companies,omitempty"`
}
