package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// OfficeQuery ...
type OfficeQuery struct {
	ID         *uuid.UUID
	Search     string
	CompanyID  *uuid.UUID
	OfficeType string
	Sort       string
	Order      string
	Page       int
	PerPage    int
}

// Office ...
type Office struct {
	ID          uuid.UUID        `db:"id, primarykey" json:"id"`
	CompanyID   uuid.UUID        `db:"company_id" json:"-"`
	Company     *json.RawMessage `db:"company" json:"company"`
	Name        string           `db:"name" json:"name"`
	OfficeType  *string          `db:"office_type" json:"office_type"`
	PhoneNumber *string          `db:"phone_number" json:"phone_number"`
	Email       *string          `db:"email" json:"email"`
	HcID        uuid.UUID        `db:"hr_id" json:"-"`
	Hc          *json.RawMessage `db:"hr" json:"hr"`
	FinanceID   uuid.UUID        `db:"finance_id" json:"-"`
	Finance     *json.RawMessage `db:"finance" json:"finance"`
	Address     *json.RawMessage `db:"address" json:"address"`
	UpdatedAt   time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt   time.Time        `db:"created_at" json:"created_at"`
}
