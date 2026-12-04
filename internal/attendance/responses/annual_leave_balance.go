package responses

import (
	"time"

	"github.com/google/uuid"
)

// AnnualLeaveBalanceQuery ...
type AnnualLeaveBalanceQuery struct {
	Search       string
	UserID       *uuid.UUID
	Year         *int
	ActiveOn     *time.Time
	HasRemaining *bool
	Sort         string
	Order        string
	Page         int
	PerPage      int
}

// AnnualLeaveBalance ...
type AnnualLeaveBalance struct {
	ID            uuid.UUID `db:"id" json:"id"`
	UserID        uuid.UUID `db:"user_id" json:"user_id"`
	FirstName     string    `db:"first_name" json:"first_name"`
	LastName      *string   `db:"last_name" json:"last_name"`
	Year          int       `db:"year" json:"year"`
	ValidFrom     time.Time `db:"valid_from" json:"valid_from"`
	ValidUntil    time.Time `db:"valid_until" json:"valid_until"`
	QuotaDays     int       `db:"quota_days" json:"quota_days"`
	RemainingDays int       `db:"remaining_days" json:"remaining_days"`
	Note          *string   `db:"note" json:"note"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}
