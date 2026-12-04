package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// LeaveQuery ...
type LeaveQuery struct {
	Search      string
	UserID      *uuid.UUID
	TypeID      *uuid.UUID
	ApproverID  *uuid.UUID
	Status      string
	Sort        string
	Order       string
	Page        int
	PerPage     int
	OnlyPending bool
}

// LeaveAttachment ...
type LeaveAttachment struct {
	ID        uuid.UUID `db:"id" json:"id"`
	URL       string    `db:"url" json:"url"`
	Filename  string    `db:"filename" json:"filename"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// LeaveApproval ...
type LeaveApproval struct {
	ID            uuid.UUID        `db:"id" json:"id"`
	ApproverID    uuid.UUID        `db:"approver_id" json:"approver_id"`
	ApproverLevel string           `db:"approver_level" json:"approver_level"`
	Status        string           `db:"status" json:"status"`
	Note          *string          `db:"note" json:"note"`
	StepOrder     int              `db:"step_order" json:"step_order"`
	DecidedAt     *time.Time       `db:"decided_at" json:"decided_at"`
	Approver      *json.RawMessage `db:"approver" json:"approver"`
}

// Leave ...
type Leave struct {
	ID          uuid.UUID        `db:"id" json:"id"`
	Kind        string           `db:"kind" json:"kind"`
	TypeID      uuid.UUID        `db:"type_id" json:"type_id"`
	RequesterID uuid.UUID        `db:"requester_id" json:"requester_id"`
	Minutes     *int             `db:"minutes" json:"minutes"`
	Note        string           `db:"note" json:"note"`
	Status      string           `db:"status" json:"status"`
	Dates       *json.RawMessage `db:"dates" json:"dates"`
	Requester   *json.RawMessage `db:"requester" json:"requester"`
	Type        *json.RawMessage `db:"type" json:"type"`
	Approvals   *json.RawMessage `db:"approvals" json:"approvals"`
	Attachments *json.RawMessage `db:"attachments" json:"attachments"`
	CreatedAt   time.Time        `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time        `db:"updated_at" json:"updated_at"`
}
