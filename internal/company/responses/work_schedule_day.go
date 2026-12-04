package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// WorkScheduleDayQuery ...
type WorkScheduleDayQuery struct {
	Search          string
	WorkSchedulesID *uuid.UUID
	Weekday         string
	Sort            string
	Order           string
	Page            int
	PerPage         int
}

// WorkScheduleDay ...
type WorkScheduleDay struct {
	ID                      uuid.UUID        `db:"id, primarykey" json:"id"`
	WorkSchedulesID         uuid.UUID        `db:"work_schedules_id" json:"-"`
	WorkSchedule            *json.RawMessage `db:"work_schedule" json:"work_schedule"`
	Weekday                 string           `db:"weekday" json:"weekday"`
	StartTime               *string          `db:"start_time" json:"start_time"`
	EndTime                 *string          `db:"end_time" json:"end_time"`
	MaxLateMinutes          int              `db:"max_late_minutes" json:"max_late_minutes"`
	ExtendMinutes           int              `db:"extend_minutes" json:"extend_minutes"`
	LateDeductionPercent    float64          `db:"late_deduction_percent" json:"late_deduction_percent"`
	AbsenceDeductionPercent float64          `db:"absence_deduction_percent" json:"absence_deduction_percent"`
	EarlyLeaveDeductionPct  float64          `db:"early_leave_deduction_percent" json:"early_leave_deduction_percent"`
	UpdatedAt               time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt               time.Time        `db:"created_at" json:"created_at"`
}
