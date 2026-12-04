package payloads

import "github.com/google/uuid"

// CreateContractForm ...
type CreateContractForm struct {
	UserID         uuid.UUID  `json:"user_id" binding:"required"`
	CompanyID      uuid.UUID  `json:"company_id" binding:"required"`
	OfficeID       uuid.UUID  `json:"office_id" binding:"required"`
	DepartmentID   *uuid.UUID `json:"department_id" binding:"omitempty"`
	PositionID     *uuid.UUID `json:"position_id" binding:"omitempty"`
	AttendanceMode string     `json:"attendance_mode" binding:"required,oneof=SCHEDULED FLEXIBLE"`
	WorkScheduleID *uuid.UUID `json:"work_schedules_id" binding:"omitempty"`
	HasAnnualLeave *bool      `json:"has_annual_leave" binding:"omitempty"`

	TargetWorkMinutes *int `json:"target_work_minutes" binding:"omitempty,gte=1"`

	StartDate string  `json:"start_date" binding:"required,datetime=2006-01-02"`
	EndDate   *string `json:"end_date" binding:"omitempty,datetime=2006-01-02"`
	Status    *string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE ENDED"`

	BankName      *string `json:"bank_name" binding:"omitempty,max=100"`
	BankAccountNo *string `json:"bank_account_no" binding:"omitempty,max=100"`
}

// UpdateContractForm ...
type UpdateContractForm struct {
	UserID         *uuid.UUID `json:"user_id" binding:"omitempty"`
	CompanyID      *uuid.UUID `json:"company_id" binding:"omitempty"`
	OfficeID       *uuid.UUID `json:"office_id" binding:"omitempty"`
	DepartmentID   *uuid.UUID `json:"department_id" binding:"omitempty"`
	PositionID     *uuid.UUID `json:"position_id" binding:"omitempty"`
	AttendanceMode *string    `json:"attendance_mode" binding:"omitempty,oneof=SCHEDULED FLEXIBLE"`
	WorkScheduleID *uuid.UUID `json:"work_schedules_id" binding:"omitempty"`
	HasAnnualLeave *bool      `json:"has_annual_leave" binding:"omitempty"`

	TargetWorkMinutes *int `json:"target_work_minutes" binding:"omitempty,gte=1"`

	StartDate *string `json:"start_date" binding:"omitempty,datetime=2006-01-02"`
	EndDate   *string `json:"end_date" binding:"omitempty,datetime=2006-01-02"`
	Status    *string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE ENDED"`

	BankName      *string `json:"bank_name" binding:"omitempty,max=100"`
	BankAccountNo *string `json:"bank_account_no" binding:"omitempty,max=100"`
}
