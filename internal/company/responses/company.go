package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// CompanyQuery ...
type CompanyQuery struct {
	ID       *uuid.UUID
	Search   string
	Status   string
	Industry string
	Sort     string
	Order    string
	Page     int
	PerPage  int
}

// Company ...
type Company struct {
	ID             uuid.UUID        `db:"id, primarykey" json:"id"`
	Name           string           `db:"name" json:"name"`
	Description    *string          `db:"description" json:"description"`
	LogoURL        *string          `db:"logo_url" json:"logo_url"`
	FoundationYear *int             `db:"foundation_year" json:"foundation_year"`
	WebsiteURL     *string          `db:"website_url" json:"website_url"`
	Industry       *string          `db:"industry" json:"industry"`
	Status         string           `db:"status" json:"status"`
	OwnerID        *uuid.UUID       `db:"owner_id" json:"owner_id"`
	Owner          *json.RawMessage `db:"owner" json:"owner"`
	UpdatedAt      time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt      time.Time        `db:"created_at" json:"created_at"`
}
