package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// StatusQuery ...
type StatusQuery struct {
	Search        string
	UserID        *uuid.UUID
	MaritalStatus string
	TaxStatus     string
	Sort          string
	Order         string
	Page          int
	PerPage       int
}

// Status ...
type Status struct {
	ID            uuid.UUID        `db:"id, primarykey" json:"id"`
	UserID        uuid.UUID        `db:"user_id" json:"-"`
	User          *json.RawMessage `db:"user" json:"user"`
	MaritalStatus string           `db:"marital_status" json:"marital_status"`
	TaxStatus     string           `db:"tax_status" json:"tax_status"`
	UpdatedAt     time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt     time.Time        `db:"created_at" json:"created_at"`
}
