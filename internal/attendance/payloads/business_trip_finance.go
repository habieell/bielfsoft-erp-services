package payloads

import (
	"time"

	"github.com/google/uuid"
)

// BusinessTripFinanceRequestQuery ...
type BusinessTripFinanceRequestQuery struct {
	FinanceID   uuid.UUID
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

// BusinessTripAdvanceApproveItemForm ...
type BusinessTripAdvanceApproveItemForm struct {
	ItemID         string `json:"item_id" form:"item_id" binding:"required"`
	ApprovedAmount string `json:"approved_amount" form:"approved_amount" binding:"required"`
}

// BusinessTripAdvanceApproveForm ...
type BusinessTripAdvanceApproveForm struct {
	Note  string                               `json:"note" form:"note"`
	Items []BusinessTripAdvanceApproveItemForm `json:"items" form:"items" binding:"required,dive"`
}

// BusinessTripAdvanceApproveItemParam ...
type BusinessTripAdvanceApproveItemParam struct {
	ItemID         uuid.UUID
	ApprovedAmount float64
}

// BusinessTripAdvanceApproveParams ...
type BusinessTripAdvanceApproveParams struct {
	Note  string
	Items []BusinessTripAdvanceApproveItemParam
}

// BusinessTripAdvanceRealizationForm ...
type BusinessTripAdvanceRealizationForm struct {
	Note  string                                   `form:"note"`
	Items []BusinessTripAdvanceRealizationItemForm `form:"items"`
}

// BusinessTripAdvanceRealizationItemForm ...
type BusinessTripAdvanceRealizationItemForm struct {
	AdvanceItemID  string `form:"advance_item_id"`
	RealizedAmount string `form:"realized_amount"`
}

// BusinessTripAdvanceRealizationItemParam ...
type BusinessTripAdvanceRealizationItemParam struct {
	AdvanceItemID  uuid.UUID
	RealizedAmount float64
}

// BusinessTripAdvanceRealizationParams ...
type BusinessTripAdvanceRealizationParams struct {
	AdvanceID   uuid.UUID
	ActorID     uuid.UUID
	Note        string
	Items       []BusinessTripAdvanceRealizationItemParam
	Attachments []BusinessTripFinancePaymentAttachmentParam
}

// BusinessTripFinancePaymentAttachmentParam ...
type BusinessTripFinancePaymentAttachmentParam struct {
	URL      string
	Filename string
}

// BusinessTripFinancePaymentCreateForm ...
type BusinessTripFinancePaymentCreateForm struct {
	Amount        string `form:"amount" binding:"required"`
	PaymentMethod string `form:"payment_method" binding:"required"`
	PaymentDate   string `form:"payment_date" binding:"required"`
	PaymentRef    string `form:"payment_ref"`
	Note          string `form:"note"`
	Kind          string `form:"kind"`
	PayTo         string `form:"pay_to"`
	PayToMemberID string `form:"pay_to_member_id"`
	CurrencyCode  string `form:"currency_code"`
	AdvanceID     string `form:"advance_id"`
	ExpenseID     string `form:"expense_id"`
}

// BusinessTripFinancePaymentCreateParams ...
type BusinessTripFinancePaymentCreateParams struct {
	RequestID     uuid.UUID
	ActorID       uuid.UUID
	Kind          string
	PayTo         string
	PayToMemberID *uuid.UUID
	Amount        float64
	CurrencyCode  string
	PaymentMethod string
	PaymentDate   time.Time
	PaymentRef    string
	Note          string
	AdvanceID     *uuid.UUID
	ExpenseID     *uuid.UUID
	Attachments   []BusinessTripFinancePaymentAttachmentParam
}

// BusinessTripReimbursementApproveItemForm ...
type BusinessTripReimbursementApproveItemForm struct {
	ExpenseID      string `json:"expense_id" form:"expense_id" binding:"required"`
	ApprovedAmount string `json:"approved_amount" form:"approved_amount" binding:"required"`
}

// BusinessTripReimbursementApproveForm ...
type BusinessTripReimbursementApproveForm struct {
	Note  string                                     `json:"note" form:"note"`
	Items []BusinessTripReimbursementApproveItemForm `json:"items" form:"items" binding:"required,dive"`
}

// BusinessTripReimbursementApproveItemParam ...
type BusinessTripReimbursementApproveItemParam struct {
	ExpenseID      uuid.UUID
	ApprovedAmount float64
}

// BusinessTripReimbursementApproveParams ...
type BusinessTripReimbursementApproveParams struct {
	Note  string
	Items []BusinessTripReimbursementApproveItemParam
}
