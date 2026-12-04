package payloads

import (
	"time"

	"github.com/google/uuid"
)

// BusinessTripApproverQuery ...
type BusinessTripApproverQuery struct {
	ApproverID  uuid.UUID
	Search      string
	OnlyPending bool
	Status      string
	FromDate    *time.Time
	ToDate      *time.Time
	Sort        string
	Order       string
	Page        int
	PerPage     int
}

// BusinessTripHistoryQuery ...
type BusinessTripHistoryQuery struct {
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

// BusinessTripApproveForm ...
type BusinessTripApproveForm struct {
	Note string `json:"note"`
}

// BusinessTripRejectForm ...
type BusinessTripRejectForm struct {
	Note string `json:"note" binding:"required"`
}
