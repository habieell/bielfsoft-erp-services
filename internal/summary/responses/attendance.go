package responses

import (
	"time"

	"github.com/google/uuid"
)

// AttendanceSummaryQuery ...
type AttendanceSummaryQuery struct {
	UserID         *uuid.UUID
	CompanyID      *uuid.UUID
	OfficeID       *uuid.UUID
	DepartmentID   *uuid.UUID
	PositionID     *uuid.UUID
	ContractStatus string
	FromDate       time.Time
	ToDate         time.Time
}

// CompanyRef ...
type CompanyRef struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// OfficeRef ...
type OfficeRef struct {
	ID        uuid.UUID `json:"id"`
	CompanyID uuid.UUID `json:"company_id"`
	Name      string    `json:"name"`
}

// AttendanceSummary ...
type AttendanceSummary struct {
	Date      AttendanceDate             `json:"date"`
	Companies []AttendanceCompanySummary `json:"companies"`
}

// AttendanceDate ...
type AttendanceDate struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// AttendanceCompanySummary ...
type AttendanceCompanySummary struct {
	Company        CompanyRef                `json:"company"`
	TotalEmployees int64                     `json:"total_employees"`
	Attendance     AttendanceCompare         `json:"attendance"`
	Absence        AbsenceCompare            `json:"absence"`
	Offices        []AttendanceOfficeSummary `json:"offices"`
}

// AttendanceOfficeSummary ...
type AttendanceOfficeSummary struct {
	Office         OfficeRef         `json:"office"`
	TotalEmployees int64             `json:"total_employees"`
	Attendance     AttendanceCompare `json:"attendance"`
	Absence        AbsenceCompare    `json:"absence"`
}

// AttendanceCompare ...
type AttendanceCompare struct {
	LastMonth     MonthAttendance `json:"last_month"`
	CurrentMonth  MonthAttendance `json:"current_month"`
	ChangePercent float64         `json:"change_percent"`
}

// MonthAttendance ...
type MonthAttendance struct {
	MonthLabel  string `json:"month_label"`
	PresentDays int64  `json:"present_days"`
}

// AbsenceCompare ...
type AbsenceCompare struct {
	LastMonth    AbsenceDetail `json:"last_month"`
	CurrentMonth AbsenceDetail `json:"current_month"`
}

// AbsentAbsence ...
type AbsentAbsence struct {
	TotalDays int64 `json:"total_days"`
}

// AbsenceDetail ...
type AbsenceDetail struct {
	Absent       AbsentAbsence `json:"absent"`
	Permit       PermitAbsence `json:"permit"`
	Leave        DayAbsence    `json:"leave"`
	BusinessTrip DayAbsence    `json:"business_trip"`
}

// PermitAbsence ...
type PermitAbsence struct {
	Requests     int64 `json:"requests"`
	TotalMinutes int64 `json:"total_minutes"`
	TotalDays    int64 `json:"total_days"`
}

// DayAbsence ...
type DayAbsence struct {
	Requests  int64 `json:"requests"`
	TotalDays int64 `json:"total_days"`
}
