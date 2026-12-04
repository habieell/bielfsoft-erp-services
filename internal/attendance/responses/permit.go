package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// PermitQuery ...
type PermitQuery struct {
	Search      string
	UserID      *uuid.UUID
	ApproverID  *uuid.UUID
	Status      string
	FromDate    *time.Time
	ToDate      *time.Time
	Sort        string
	Order       string
	Page        int
	PerPage     int
	OnlyPending bool
}

// PermitAttachment ...
type PermitAttachment struct {
	ID        uuid.UUID `db:"id" json:"id"`
	URL       string    `db:"url" json:"url"`
	Filename  string    `db:"filename" json:"filename"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// PermitApproval ...
type PermitApproval struct {
	ID            uuid.UUID        `db:"id" json:"id"`
	ApproverID    uuid.UUID        `db:"approver_id" json:"approver_id"`
	ApproverLevel string           `db:"approver_level" json:"approver_level"`
	Status        string           `db:"status" json:"status"`
	Note          *string          `db:"note" json:"note"`
	StepOrder     int              `db:"step_order" json:"step_order"`
	DecidedAt     *time.Time       `db:"decided_at" json:"decided_at"`
	Approver      *json.RawMessage `db:"approver" json:"approver"`
}

// Permit ...
type Permit struct {
	ID          uuid.UUID        `db:"id" json:"id"`
	Kind        string           `db:"kind" json:"kind"`
	TypeID      uuid.UUID        `db:"type_id" json:"type_id"`
	RequesterID uuid.UUID        `db:"requester_id" json:"requester_id"`
	StartDate   time.Time        `db:"start_date" json:"start_date"`
	EndDate     time.Time        `db:"end_date" json:"end_date"`
	StartTime   *string          `db:"start_time" json:"start_time"`
	EndTime     *string          `db:"end_time" json:"end_time"`
	Note        string           `db:"note" json:"note"`
	Status      string           `db:"status" json:"status"`
	Requester   *json.RawMessage `db:"requester" json:"requester"`
	TypeInfo    *json.RawMessage `db:"type_info" json:"type_info"`
	Approvals   *json.RawMessage `db:"approvals" json:"approvals"`
	Attachments *json.RawMessage `db:"attachments" json:"attachments"`
	CreatedAt   time.Time        `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time        `db:"updated_at" json:"updated_at"`
}
