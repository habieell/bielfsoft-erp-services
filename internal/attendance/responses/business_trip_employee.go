package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// BusinessTripEmployeeQuery ...
type BusinessTripEmployeeQuery struct {
	Search      string     `json:"-"`
	Status      string     `json:"-"`
	UserID      *uuid.UUID `json:"-"`
	ApproverID  *uuid.UUID `json:"-"`
	OnlyPending bool       `json:"-"`
	FromDate    *time.Time `json:"-"`
	ToDate      *time.Time `json:"-"`
	Sort        string     `json:"-"`
	Order       string     `json:"-"`
	Page        int        `json:"-"`
	PerPage     int        `json:"-"`
}

// BusinessTripMember ...
type BusinessTripMember struct {
	ID        uuid.UUID        `db:"id"         json:"id"`
	Role      string           `db:"role"       json:"role"`
	User      *json.RawMessage `db:"user"       json:"user"`
	CreatedAt time.Time        `db:"created_at" json:"created_at"`
	UpdatedAt time.Time        `db:"updated_at" json:"updated_at"`
}

// BusinessTripExpense ...
type BusinessTripExpense struct {
	ID              uuid.UUID  `db:"id"               json:"id"`
	RequestID       uuid.UUID  `db:"request_id"       json:"request_id"`
	ExpenseCategory string     `db:"expense_category" json:"expense_category"`
	ExpenseAmount   float64    `db:"expense_amount"   json:"expense_amount"`
	ApprovedAmount  *float64   `db:"approved_amount"  json:"approved_amount"`
	CurrencyCode    string     `db:"currency_code"    json:"currency_code"`
	PayerType       string     `db:"payer_type"       json:"payer_type"`
	PayTo           string     `db:"pay_to"           json:"pay_to"`
	ReceiptURL      *string    `db:"receipt_url"      json:"receipt_url"`
	Note            string     `db:"note"             json:"note"`
	IsRealization   bool       `db:"is_realization"   json:"is_realization"`
	TaxAmount       *float64   `db:"tax_amount"       json:"tax_amount"`
	Status          string     `db:"status"           json:"status"`
	PaidAt          *time.Time `db:"paid_at"          json:"paid_at"`
	PaidBy          *uuid.UUID `db:"paid_by"          json:"paid_by"`
	PaymentMethod   *string    `db:"payment_method"   json:"payment_method"`
	PaymentRef      *string    `db:"payment_ref"      json:"payment_ref"`
	CreatedAt       time.Time  `db:"created_at"       json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"       json:"updated_at"`
}
