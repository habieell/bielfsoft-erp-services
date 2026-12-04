package payloads

import "github.com/google/uuid"

// CompensationOwnerDecisionForm ...
type CompensationOwnerDecisionForm struct {
	Action       string                           `json:"action" binding:"required,oneof=APPROVE REJECT"`
	RejectReason *string                          `json:"reject_reason"`
	OfficeID     uuid.UUID                        `json:"office_id"`
	Name         string                           `json:"name"`
	Description  *string                          `json:"description"`
	EventDates   []Date                           `json:"event_dates"`
	Members      []CompensationDecisionMemberItem `json:"members"`
}
