package responses

import (
	"github.com/google/uuid"
)

// PublicApprovalUser ...
type PublicApprovalUser struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
}

// PublicApprovalType ...
type PublicApprovalType struct {
	ID   uuid.UUID `json:"id"`
	Kind string    `json:"kind"`
	Code string    `json:"code"`
	Name string    `json:"name"`
}

// PublicApprovalDetail ...
type PublicApprovalDetail struct {
	Status    string             `json:"status"`
	Level     string             `json:"level"`
	Note      string             `json:"note"`
	DecidedAt *string            `json:"decided_at"`
	CreatedAt string             `json:"created_at"`
	UpdatedAt string             `json:"updated_at"`
	Approver  PublicApprovalUser `json:"approver"`
}

// PublicApprovalRequest ...
type PublicApprovalRequest struct {
	ID           uuid.UUID          `json:"id"`
	Kind         string             `json:"kind"`
	Status       string             `json:"status"`
	Note         string             `json:"note"`
	StartDate    string             `json:"start_date"`
	EndDate      string             `json:"end_date"`
	Minutes      int                `json:"minutes"`
	IsCanceled   bool               `json:"is_canceled"`
	CancelReason *string            `json:"cancel_reason"`
	CreatedAt    string             `json:"created_at"`
	UpdatedAt    string             `json:"updated_at"`
	Requester    PublicApprovalUser `json:"requester"`
	Type         PublicApprovalType `json:"type"`
}

// PublicApproval ...
type PublicApproval struct {
	ApprovalID uuid.UUID             `json:"id"`
	Approval   PublicApprovalDetail  `json:"approval"`
	Request    PublicApprovalRequest `json:"request"`
}
