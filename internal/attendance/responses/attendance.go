package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AttendanceQuery ...
type AttendanceQuery struct {
	Search   string
	UserID   *uuid.UUID
	Status   string
	FromDate *time.Time
	ToDate   *time.Time
	Sort     string
	Order    string
	Page     int
	PerPage  int
}

// Attendance ...
type Attendance struct {
	ID                   uuid.UUID        `db:"id" json:"id"`
	Date                 string           `db:"date" json:"date"`
	User                 *json.RawMessage `db:"user" json:"user"`
	Schedule             *json.RawMessage `db:"schedule" json:"schedule"`
	CheckIn              *json.RawMessage `db:"check_in" json:"check_in"`
	CheckOut             *json.RawMessage `db:"check_out" json:"check_out"`
	Status               *string          `db:"status" json:"status"`
	DayStatus            *string          `db:"day_status" json:"day_status"`
	Penalty              *json.RawMessage `db:"penalty" json:"penalty"`
	Note                 *string          `db:"note" json:"note"`
	WorkMinutes          *int             `db:"work_minutes" json:"work_minutes"`
	IsCorrected          bool             `db:"is_corrected" json:"is_corrected"`
	CorrectionRequestID  *uuid.UUID       `db:"correction_request_id" json:"correction_request_id"`
	CorrectionApprovedAt *time.Time       `db:"correction_approved_at" json:"correction_approved_at"`
	CorrectionApprovedBy *uuid.UUID       `db:"correction_approved_by" json:"correction_approved_by"`
	UpdatedAt            time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt            time.Time        `db:"created_at" json:"created_at"`
}
