package payloads

import (
	"time"

	"github.com/google/uuid"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
)

// LeaveCreateForm ...
type LeaveCreateForm struct {
	TypeID string   `form:"type_id" binding:"required"`
	Dates  []string `form:"dates[]" binding:"required"`
	Note   string   `form:"note"`
}

// LeaveUpdateForm ...
type LeaveUpdateForm struct {
	TypeID string   `form:"type_id" binding:"required"`
	Dates  []string `form:"dates[]" binding:"required"`
	Note   string   `form:"note"`
}

// LeaveApproveForm ...
type LeaveApproveForm struct {
	Note string `json:"note"`
}

// LeaveRejectForm ...
type LeaveRejectForm struct {
	Note string `json:"note"`
}

// LeaveCreateParams ...
type LeaveCreateParams struct {
	RequesterID uuid.UUID
	TypeID      uuid.UUID
	Dates       []time.Time
	Minutes     *int
	Note        string
	Attachments []attresp.LeaveAttachment
}

// LeaveUpdateParams ...
type LeaveUpdateParams struct {
	ID          uuid.UUID
	ActorID     uuid.UUID
	TypeID      uuid.UUID
	Dates       []time.Time
	Minutes     *int
	Note        string
	Attachments []attresp.LeaveAttachment
}

// LeaveApproverQuery ...
type LeaveApproverQuery struct {
	ApproverID  uuid.UUID
	OnlyPending bool
	Page        int
	PerPage     int
}

// LeaveApproverInfo ...
type LeaveApproverInfo struct {
	ApproverID uuid.UUID
	Level      string
}
