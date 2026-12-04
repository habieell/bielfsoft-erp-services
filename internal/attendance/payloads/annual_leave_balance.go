package payloads

import "github.com/google/uuid"

// CreateAnnualLeaveBalanceForm ...
type CreateAnnualLeaveBalanceForm struct {
	UserID        uuid.UUID `json:"user_id" binding:"required"`
	Year          int       `json:"year" binding:"required"`
	ValidFrom     string    `json:"valid_from" binding:"required"`
	ValidUntil    string    `json:"valid_until" binding:"required"`
	QuotaDays     *int      `json:"quota_days" binding:"omitempty,min=0"`
	RemainingDays *int      `json:"remaining_days" binding:"omitempty,min=0"`
	Note          *string   `json:"note" binding:"omitempty"`
}

// UpdateAnnualLeaveBalanceForm ...
type UpdateAnnualLeaveBalanceForm struct {
	UserID        *uuid.UUID `json:"user_id" binding:"omitempty"`
	Year          *int       `json:"year" binding:"omitempty"`
	ValidFrom     *string    `json:"valid_from" binding:"omitempty"`
	ValidUntil    *string    `json:"valid_until" binding:"omitempty"`
	QuotaDays     *int       `json:"quota_days" binding:"omitempty,min=0"`
	RemainingDays *int       `json:"remaining_days" binding:"omitempty,min=0"`
	Note          *string    `json:"note" binding:"omitempty"`
}
