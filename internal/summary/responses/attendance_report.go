package responses

import "github.com/google/uuid"

// AttendanceReportQuery ...
type AttendanceReportQuery struct {
	Month        int
	Year         int
	CompanyID    *uuid.UUID
	OfficeID     *uuid.UUID
	DepartmentID *uuid.UUID
	PositionID   *uuid.UUID
	UserID       *uuid.UUID
}

// AttendanceReportPeriod ...
type AttendanceReportPeriod struct {
	Month     int    `json:"month"`
	Year      int    `json:"year"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

// AttendanceReportFilters ...
type AttendanceReportFilters struct {
	CompanyID    *uuid.UUID `json:"company_id,omitempty"`
	OfficeID     *uuid.UUID `json:"office_id,omitempty"`
	DepartmentID *uuid.UUID `json:"department_id,omitempty"`
	PositionID   *uuid.UUID `json:"position_id,omitempty"`
	UserID       *uuid.UUID `json:"user_id,omitempty"`
}

// SimpleRef ...
type SimpleRef struct {
	ID   *uuid.UUID `json:"id,omitempty"`
	Name *string    `json:"name,omitempty"`
}

// AttendanceEmployeeIdentity ...
type AttendanceEmployeeIdentity struct {
	UserID     uuid.UUID  `json:"user_id"`
	Name       string     `json:"name"`
	NIP        *string    `json:"nip,omitempty"`
	Company    CompanyRef `json:"company"`
	Office     SimpleRef  `json:"office"`
	Department SimpleRef  `json:"department"`
	Position   SimpleRef  `json:"position"`
}

// AttendanceEmployeeSummary ...
type AttendanceEmployeeSummary struct {
	TotalPresentDays      int64 `json:"total_present_days"`
	TotalLateDays         int64 `json:"total_late_days"`
	TotalAbsentDays       int64 `json:"total_absent_days"`
	TotalPermitDays       int64 `json:"total_permit_days"`
	TotalLeaveDays        int64 `json:"total_leave_days"`
	TotalBusinessTripDays int64 `json:"total_business_trip_days"`
	TotalCompensationDays int64 `json:"total_compensation_days"`
	TotalWorkMinutes      int64 `json:"total_work_minutes"`
}

// AttendanceReportRecord ...
type AttendanceReportRecord struct {
	Date              string  `json:"date"`
	CheckInTime       *string `json:"check_in_time,omitempty"`
	CheckInLatitude   *string `json:"check_in_latitude,omitempty"`
	CheckInLongitude  *string `json:"check_in_longitude,omitempty"`
	CheckOutTime      *string `json:"check_out_time,omitempty"`
	CheckOutLatitude  *string `json:"check_out_latitude,omitempty"`
	CheckOutLongitude *string `json:"check_out_longitude,omitempty"`
	Note              *string `json:"note,omitempty"`
	AttendanceStatus  string  `json:"attendance_status"`
	AbsenceStatus     string  `json:"absence_status"`
}

// AttendanceEmployeeReport ...
type AttendanceEmployeeReport struct {
	Identity    AttendanceEmployeeIdentity `json:"identity"`
	Summary     AttendanceEmployeeSummary  `json:"summary"`
	Attendances []AttendanceReportRecord   `json:"attendances"`
}

// AttendanceReport ...
type AttendanceReport struct {
	Period  AttendanceReportPeriod     `json:"period"`
	Filters AttendanceReportFilters    `json:"filters"`
	Data    []AttendanceEmployeeReport `json:"data"`
}
