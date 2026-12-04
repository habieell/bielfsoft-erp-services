package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ContractQuery ...
type ContractQuery struct {
	Search         string
	UserID         *uuid.UUID
	CompanyID      *uuid.UUID
	OfficeID       *uuid.UUID
	DepartmentID   *uuid.UUID
	PositionID     *uuid.UUID
	WorkScheduleID *uuid.UUID
	Status         string
	AttendanceMode string
	HasAnnualLeave *bool
	Sort           string
	Order          string
	Page           int
	PerPage        int
}

// Contract ...
type Contract struct {
	ID             uuid.UUID  `db:"id,primarykey" json:"id"`
	UserID         uuid.UUID  `db:"user_id" json:"-"`
	CompanyID      uuid.UUID  `db:"company_id" json:"-"`
	OfficeID       uuid.UUID  `db:"office_id" json:"-"`
	DepartmentID   *uuid.UUID `db:"department_id" json:"-"`
	PositionID     *uuid.UUID `db:"position_id" json:"-"`
	WorkScheduleID *uuid.UUID `db:"work_schedules_id" json:"-"`

	AttendanceMode    string `db:"attendance_mode" json:"attendance_mode"`
	HasAnnualLeave    bool   `db:"has_annual_leave" json:"has_annual_leave"`
	TargetWorkMinutes *int   `db:"target_work_minutes" json:"target_work_minutes"`

	StartDate time.Time  `db:"start_date" json:"start_date"`
	EndDate   *time.Time `db:"end_date" json:"end_date"`
	Status    string     `db:"status" json:"status"`

	BankName      *string `db:"bank_name" json:"bank_name"`
	BankAccountNo *string `db:"bank_account_no" json:"bank_account_no"`

	User         *json.RawMessage `db:"user_obj" json:"user"`
	Company      *json.RawMessage `db:"company" json:"company"`
	Office       *json.RawMessage `db:"office" json:"office"`
	Department   *json.RawMessage `db:"department" json:"department"`
	Position     *json.RawMessage `db:"position" json:"position"`
	WorkSchedule *json.RawMessage `db:"work_schedule" json:"work_schedule"`

	HR       *json.RawMessage `db:"hr" json:"hr"`
	Finance  *json.RawMessage `db:"finance" json:"finance"`
	Director *json.RawMessage `db:"director" json:"director"`
	Manager  *json.RawMessage `db:"manager" json:"manager"`

	AnnualLeaveBalances *json.RawMessage `db:"annual_leave_balances" json:"annual_leave_balances"`
	Components          *json.RawMessage `db:"components" json:"components"`

	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}
