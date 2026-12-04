package payloads

import (
	"time"

	"github.com/google/uuid"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
)

// PermitCreateForm ...
type PermitCreateForm struct {
	TypeID    string `form:"type_id" binding:"required"`
	StartDate string `form:"start_date" binding:"required"`
	EndDate   string `form:"end_date" binding:"required"`
	StartTime string `form:"start_time"`
	EndTime   string `form:"end_time"`
	Note      string `form:"note"`
}

// PermitApproveForm ...
type PermitApproveForm struct {
	Note string `json:"note"`
}

// PermitRejectForm ...
type PermitRejectForm struct {
	Note string `json:"note"`
}

// PermitCreateParams ...
type PermitCreateParams struct {
	RequesterID uuid.UUID
	TypeID      uuid.UUID
	StartDate   time.Time
	EndDate     time.Time
	StartTime   *string
	EndTime     *string
	Note        string
	Attachments []attresp.PermitAttachment
}

// PermitApproverQuery ...
type PermitApproverQuery struct {
	ApproverID  uuid.UUID
	OnlyPending bool
	Page        int
	PerPage     int
}

// PermitHistoryQuery ...
type PermitHistoryQuery struct {
	ActorID  uuid.UUID
	Search   string
	Status   string
	FromDate *time.Time
	ToDate   *time.Time
	Sort     string
	Order    string
	Page     int
	PerPage  int
}
