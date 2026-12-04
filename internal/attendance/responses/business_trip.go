package responses

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// BusinessTripQuery ...
type BusinessTripQuery struct {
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

// BusinessTripAttachment ...
type BusinessTripAttachment struct {
	URL       string     `db:"url"        json:"url"`
	Filename  string     `db:"filename"   json:"filename"`
	CreatedAt *time.Time `db:"created_at" json:"created_at"`
}

// BusinessTripReimbursementAttachment ...
type BusinessTripReimbursementAttachment struct {
	ID              uuid.UUID `json:"id"`
	ReimbursementID uuid.UUID `json:"reimbursement_id"`
	URL             string    `json:"url"`
	Filename        string    `json:"filename"`
	Note            *string   `json:"note"`
	CreatedAt       time.Time `json:"created_at"`
}

// BusinessTripReimbursementItem ...
type BusinessTripReimbursementItem struct {
	ExpenseID      uuid.UUID `json:"expense_id"`
	Amount         float64   `json:"amount"`
	ApprovedAmount *float64  `json:"approved_amount"`
	CurrencyCode   string    `json:"currency_code"`
	Note           string    `json:"note"`
	ReceiptURL     string    `json:"receipt_url"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// BusinessTripReimbursementQuery ...
type BusinessTripReimbursementQuery struct {
	Sort    string `json:"-"`
	Order   string `json:"-"`
	Page    int    `json:"-"`
	PerPage int    `json:"-"`
}

// BusinessTripReimbursement ...
type BusinessTripReimbursement struct {
	ID             uuid.UUID                             `json:"id"`
	RequestID      uuid.UUID                             `json:"request_id"`
	RequestedBy    uuid.UUID                             `json:"requested_by"`
	TotalAmount    float64                               `json:"total_amount"`
	ApprovedAmount *float64                              `json:"approved_amount"`
	CurrencyCode   string                                `json:"currency_code"`
	PayTo          string                                `json:"pay_to"`
	Status         string                                `json:"status"`
	Note           *string                               `json:"note"`
	Items          []BusinessTripReimbursementItem       `json:"items"`
	Attachments    []BusinessTripReimbursementAttachment `json:"attachments"`
	CreatedAt      time.Time                             `json:"created_at"`
	UpdatedAt      time.Time                             `json:"updated_at"`
}

// BusinessTripReimbursementWithTrip ...
type BusinessTripReimbursementWithTrip struct {
	BusinessTripReimbursement
	Trip BusinessTrip `json:"trip"`
}

// Scan ...
func (br *BusinessTripReimbursement) Scan(src interface{}) error {
	if src == nil {
		return nil
	}

	var b []byte
	switch v := src.(type) {
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return fmt.Errorf("BusinessTripReimbursement.Scan: unsupported type %T", src)
	}

	return json.Unmarshal(b, br)
}

// BusinessTrip ...
type BusinessTrip struct {
	ID                  uuid.UUID                  `db:"id"           json:"id"`
	Kind                string                     `db:"kind"         json:"kind"`
	TypeID              uuid.UUID                  `db:"type_id"      json:"type_id"`
	RequesterID         uuid.UUID                  `db:"requester_id" json:"requester_id"`
	PICUserID           *uuid.UUID                 `db:"pic_user_id"  json:"pic_user_id"`
	StartDate           time.Time                  `db:"start_date"   json:"start_date"`
	EndDate             time.Time                  `db:"end_date"     json:"end_date"`
	StartTime           *string                    `db:"start_time"   json:"start_time"`
	EndTime             *string                    `db:"end_time"     json:"end_time"`
	Minutes             *int                       `db:"minutes"      json:"minutes"`
	Note                string                     `db:"note"         json:"note"`
	Status              string                     `db:"status"       json:"status"`
	IsCanceled          bool                       `db:"is_canceled"  json:"is_canceled"`
	CancelReason        *string                    `db:"cancel_reason" json:"cancel_reason"`
	Requester           *json.RawMessage           `db:"requester"    json:"requester"`
	TypeInfo            *json.RawMessage           `db:"type_info"    json:"type_info"`
	Approvals           *json.RawMessage           `db:"approvals"    json:"approvals"`
	Attachments         *json.RawMessage           `db:"attachments"  json:"attachments"`
	Members             *json.RawMessage           `db:"members"      json:"members"`
	TripDetail          *json.RawMessage           `db:"trip_detail"  json:"trip_detail"`
	TripCosts           *json.RawMessage           `db:"trip_costs"   json:"trip_costs"`
	TripAdvances        *json.RawMessage           `db:"trip_advances" json:"trip_advances"`
	TripExpenses        *json.RawMessage           `db:"trip_expenses" json:"trip_expenses"`
	TripReimbursement   *BusinessTripReimbursement `db:"trip_reimbursement" json:"trip_reimbursement"`
	TripFinancePayments *json.RawMessage           `db:"trip_finance_payments" json:"trip_finance_payments"`
	TripReport          *json.RawMessage           `db:"trip_report"  json:"trip_report"`
	TripProofs          *json.RawMessage           `db:"trip_proofs"  json:"trip_proofs"`
	UpdatedAt           time.Time                  `db:"updated_at"   json:"updated_at"`
	CreatedAt           time.Time                  `db:"created_at"   json:"created_at"`
}

// BusinessTripByReimbursement ...
type BusinessTripByReimbursement struct {
	ID        uuid.UUID    `json:"id"`
	RequestID uuid.UUID    `json:"request_id"`
	Trip      BusinessTrip `json:"-"`
}

// MarshalJSON ...
func (x BusinessTripByReimbursement) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(x.Trip)
	if err != nil {
		return nil, err
	}

	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}

	m["id"] = x.ID
	m["request_id"] = x.RequestID

	return json.Marshal(m)
}
