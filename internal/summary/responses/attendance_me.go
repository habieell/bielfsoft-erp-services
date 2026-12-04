package responses

import "github.com/google/uuid"

// AttendanceMeSummary ...
type AttendanceMeSummary struct {
	UserID   *uuid.UUID `json:"user_id,omitempty"`
	FromDate string     `json:"from_date"`
	ToDate   string     `json:"to_date"`

	Summary AttendanceTopSummary `json:"summary"`

	Attendance   AttendanceBlock   `json:"attendance"`
	Permit       PermitBlock       `json:"permit"`
	Leave        LeaveBlock        `json:"leave"`
	BusinessTrip BusinessTripBlock `json:"business_trip"`
}

// AttendanceTopSummary ...
type AttendanceTopSummary struct {
	Absence AbsenceMonthComparison `json:"absence"`
	Leave   LeaveBalanceSummary    `json:"leave"`
}

// AbsenceMonthComparison ...
type AbsenceMonthComparison struct {
	LastMonth       AbsenceMonthStat `json:"last_month"`
	CurrentMonth    AbsenceMonthStat `json:"current_month"`
	IncreasePercent float64          `json:"increase_percent"`
}

// AbsenceMonthStat ...
type AbsenceMonthStat struct {
	MonthLabel         string              `json:"month_label"`
	TotalDays          int64               `json:"total_days"`
	TotalRequests      int64               `json:"total_requests"`
	TotalPermitMinutes int64               `json:"total_permit_minutes"`
	Detail             AbsenceDetailByType `json:"detail"`
}

// AbsenceDetailByType ...
type AbsenceDetailByType struct {
	Attendance   AttendanceDetail `json:"attendance"`
	BusinessTrip AbsenceMetric    `json:"business_trip"`
	Leave        AbsenceMetric    `json:"leave"`
	Permit       PermitMetric     `json:"permit"`
}

// AbsenceMetric ...
type AbsenceMetric struct {
	Requests int64 `json:"requests"`
	Days     int64 `json:"days"`
}

// PermitMetric ...
type PermitMetric struct {
	Requests int64 `json:"requests"`
	Minutes  int64 `json:"minutes"`
}

// LeaveBalanceSummary ...
type LeaveBalanceSummary struct {
	Year          int     `json:"year"`
	ValidFrom     string  `json:"valid_from"`
	ValidUntil    string  `json:"valid_until"`
	QuotaDays     int64   `json:"quota_days"`
	UsedDays      int64   `json:"used_days"`
	RemainingDays int64   `json:"remaining_days"`
	UsagePercent  float64 `json:"usage_percent"`
}

// AttendanceBlock ...
type AttendanceBlock struct {
	Total  int64            `json:"total"`
	Detail AttendanceDetail `json:"detail"`
}

// AttendanceDetail ...
type AttendanceDetail struct {
	TotalDays    int64 `json:"total_days"`
	TotalPresent int64 `json:"total_present"`
	TotalLate    int64 `json:"total_late"`
	TotalAbsent  int64 `json:"total_absent"`
}

// PermitBlock ...
type PermitBlock struct {
	Total  int64        `json:"total"`
	Detail PermitDetail `json:"detail"`
}

// PermitDetail ...
type PermitDetail struct {
	Approved int64 `json:"approved"`
	Rejected int64 `json:"rejected"`
	Pending  int64 `json:"pending"`
}

// LeaveBlock ...
type LeaveBlock struct {
	Total  int64       `json:"total"`
	Detail LeaveDetail `json:"detail"`
}

// LeaveDetail ...
type LeaveDetail struct {
	ApprovedDays int64 `json:"approved_days"`
	Approved     int64 `json:"approved"`
	Rejected     int64 `json:"rejected"`
	Pending      int64 `json:"pending"`
}

// BusinessTripBlock ...
type BusinessTripBlock struct {
	Total  int64              `json:"total"`
	Detail BusinessTripDetail `json:"detail"`
}

// BusinessTripDetail ...
type BusinessTripDetail struct {
	ApprovedDays int64 `json:"approved_days"`
	Approved     int64 `json:"approved"`
	Rejected     int64 `json:"rejected"`
	Pending      int64 `json:"pending"`
}
