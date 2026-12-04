package payloads

import "github.com/google/uuid"

// CreateWorkScheduleDayForm ...
type CreateWorkScheduleDayForm struct {
	WorkSchedulesID         uuid.UUID `json:"work_schedules_id" binding:"required"`
	Weekday                 string    `json:"weekday" binding:"required,max=10"`
	StartTime               *string   `json:"start_time" binding:"omitempty,datetime=15:04"`
	EndTime                 *string   `json:"end_time" binding:"omitempty,datetime=15:04"`
	MaxLateMinutes          *int      `json:"max_late_minutes" binding:"omitempty,min=0"`
	ExtendMinutes           *int      `json:"extend_minutes" binding:"omitempty,min=0"`
	LateDeductionPercent    *float64  `json:"late_deduction_percent" binding:"omitempty,gte=0,lte=100"`
	AbsenceDeductionPercent *float64  `json:"absence_deduction_percent" binding:"omitempty,gte=0,lte=100"`
	EarlyLeaveDeductionPct  *float64  `json:"early_leave_deduction_percent" binding:"omitempty,gte=0,lte=100"`
}

// UpdateWorkScheduleDayForm ...
type UpdateWorkScheduleDayForm struct {
	WorkSchedulesID         *uuid.UUID `json:"work_schedules_id" binding:"omitempty"`
	Weekday                 *string    `json:"weekday" binding:"omitempty,max=10"`
	StartTime               *string    `json:"start_time" binding:"omitempty,datetime=15:04"`
	EndTime                 *string    `json:"end_time" binding:"omitempty,datetime=15:04"`
	MaxLateMinutes          *int       `json:"max_late_minutes" binding:"omitempty,min=0"`
	ExtendMinutes           *int       `json:"extend_minutes" binding:"omitempty,min=0"`
	LateDeductionPercent    *float64   `json:"late_deduction_percent" binding:"omitempty,gte=0,lte=100"`
	AbsenceDeductionPercent *float64   `json:"absence_deduction_percent" binding:"omitempty,gte=0,lte=100"`
	EarlyLeaveDeductionPct  *float64   `json:"early_leave_deduction_percent" binding:"omitempty,gte=0,lte=100"`
}
