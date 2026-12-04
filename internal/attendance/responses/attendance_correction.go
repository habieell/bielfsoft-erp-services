package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AttendanceCorrectionQuery ...
type AttendanceCorrectionQuery struct {
	Search      string
	UserID      *uuid.UUID
	Status      string
	FromDate    *time.Time
	ToDate      *time.Time
	OnlyPending bool
	Sort        string
	Order       string
	Page        int
	PerPage     int
}

// AttendanceCorrectionAttachment ...
type AttendanceCorrectionAttachment struct {
	ID        uuid.UUID `db:"id" json:"id"`
	URL       string    `db:"url" json:"url"`
	Filename  string    `db:"filename" json:"filename"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// AttendanceCorrection ...
type AttendanceCorrection struct {
	ID           uuid.UUID  `db:"id" json:"id"`
	UserID       uuid.UUID  `db:"user_id" json:"user_id"`
	AttendanceID *uuid.UUID `db:"attendance_id" json:"attendance_id"`

	CorrectionType string  `db:"correction_type" json:"correction_type"`
	CorrectionDate string  `db:"correction_date" json:"correction_date"`
	Note           *string `db:"note" json:"note"`
	Status         string  `db:"status" json:"status"`

	ApprovedBy *uuid.UUID `db:"approved_by" json:"approved_by"`
	ApprovedAt *time.Time `db:"approved_at" json:"approved_at"`

	RejectedBy   *uuid.UUID `db:"rejected_by" json:"rejected_by"`
	RejectedAt   *time.Time `db:"rejected_at" json:"rejected_at"`
	RejectReason *string    `db:"reject_reason" json:"reject_reason"`

	User       *json.RawMessage `db:"user" json:"user"`
	Attendance *json.RawMessage `db:"attendance" json:"attendance"`
	Attachment *json.RawMessage `db:"attachment" json:"attachment"`

	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}
