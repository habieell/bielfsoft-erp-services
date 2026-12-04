package payloads

import (
	"time"

	"github.com/google/uuid"

	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
)

// BusinessTripEmployeeCreateForm ...
type BusinessTripEmployeeCreateForm struct {
	TypeID                 string                        `json:"type_id"                  form:"type_id"                  binding:"required"`
	StartDate              string                        `json:"start_date"               form:"start_date"               binding:"required"`
	EndDate                string                        `json:"end_date"                 form:"end_date"                 binding:"required"`
	StartTime              string                        `json:"start_time"               form:"start_time"               binding:"required"`
	EndTime                string                        `json:"end_time"                 form:"end_time"                 binding:"required"`
	Note                   string                        `json:"note"                     form:"note"`
	Destination            string                        `json:"destination"              form:"destination"              binding:"required"`
	RequiresCompanyVehicle string                        `json:"requires_company_vehicle" form:"requires_company_vehicle"`
	DriverUserID           string                        `json:"driver_user_id"           form:"driver_user_id"`
	Transport              string                        `json:"transport"                form:"transport"`
	VehiclePlate           string                        `json:"vehicle_plate"            form:"vehicle_plate"`
	TripNote               string                        `json:"trip_note"                form:"trip_note"`
	NeedsCashAdvance       bool                          `json:"needs_cash_advance"       form:"needs_cash_advance"`
	CashAdvanceAmount      *float64                      `json:"cash_advance_amount"      form:"cash_advance_amount"`
	CashAdvanceNote        string                        `json:"cash_advance_note"        form:"cash_advance_note"`
	AdvanceItems           []BusinessTripAdvanceItemForm `json:"advance_items"            form:"advance_items"`
	PICUserID              string                        `json:"pic_user_id"              form:"pic_user_id"`
	MemberIDs              []string                      `json:"member_ids"               form:"member_ids"`
}

// BusinessTripAdvanceItemForm ...
type BusinessTripAdvanceItemForm struct {
	Label  string  `json:"label"  form:"label"  binding:"required"`
	Amount float64 `json:"amount" form:"amount" binding:"required"`
}

// BusinessTripEmployeeCreateParams ...
type BusinessTripEmployeeCreateParams struct {
	RequesterID            uuid.UUID
	TypeID                 *uuid.UUID
	StartDate              time.Time
	EndDate                time.Time
	StartTime              *string
	EndTime                *string
	Minutes                int
	Note                   string
	Destination            string
	RequiresCompanyVehicle bool
	DriverUserID           *uuid.UUID
	Transport              string
	VehiclePlate           string
	TripNote               string
	NeedsCashAdvance       bool
	CashAdvanceAmount      *float64
	CashAdvanceNote        string
	AdvanceItems           []BusinessTripAdvanceItemParam
	PicUserID              *uuid.UUID
	MemberIDs              []uuid.UUID
	Attachments            []attresp.BusinessTripAttachment
}

// BusinessTripAdvanceItemParam ...
type BusinessTripAdvanceItemParam struct {
	Label  string
	Amount float64
}

// BusinessTripEmployeeCancelForm ...
type BusinessTripEmployeeCancelForm struct {
	Reason string `json:"reason" form:"reason" binding:"required"`
}

// BusinessTripEmployeeApproveForm ...
type BusinessTripEmployeeApproveForm = BusinessTripApproveForm

// BusinessTripEmployeeRejectForm ...
type BusinessTripEmployeeRejectForm = BusinessTripRejectForm

// BusinessTripReimbursementItemForm ...
type BusinessTripReimbursementItemForm struct {
	Label  string  `json:"label"  form:"label"  binding:"required"`
	Amount float64 `json:"amount" form:"amount" binding:"required"`
}

// BusinessTripReimbursementCreateParams ...
type BusinessTripReimbursementCreateParams struct {
	RequestID   uuid.UUID
	ActorID     uuid.UUID
	Note        string
	Items       []BusinessTripReimbursementItemParam
	Attachments []BusinessTripExpenseAttachmentParam
}

// BusinessTripReimbursementCreateForm ...
type BusinessTripReimbursementCreateForm struct {
	Note  string                              `json:"note"  form:"note"`
	Items []BusinessTripReimbursementItemForm `json:"reimbursement_items" form:"reimbursement_items"`
}

// BusinessTripReimbursementItemParam ...
type BusinessTripReimbursementItemParam struct {
	Label  string
	Amount float64
}

// BusinessTripRealizationCreateForm ...
type BusinessTripRealizationCreateForm struct {
	ExpenseCategory string `json:"expense_category" form:"expense_category" binding:"required"`
	ExpenseAmount   string `json:"expense_amount"   form:"expense_amount"   binding:"required"`
	CurrencyCode    string `json:"currency_code"    form:"currency_code"`
	PayTo           string `json:"pay_to"           form:"pay_to"`
	Note            string `json:"note"             form:"note"`
}

// BusinessTripRealizationCreateParams ...
type BusinessTripRealizationCreateParams struct {
	RequestID       uuid.UUID
	ActorID         uuid.UUID
	ExpenseCategory string
	ExpenseAmount   float64
	CurrencyCode    string
	PayTo           string
	Note            string
	Attachments     []BusinessTripExpenseAttachmentParam
}

// BusinessTripExpenseAttachmentParam ...
type BusinessTripExpenseAttachmentParam struct {
	URL      string
	Filename string
}

// BusinessTripReportForm ...
type BusinessTripReportForm struct {
	Summary string `json:"summary" form:"summary" binding:"required"`
	Detail  string `json:"detail"  form:"detail"`
}

// BusinessTripReportParams ...
type BusinessTripReportParams struct {
	RequestID uuid.UUID
	ActorID   uuid.UUID
	Summary   string
	Detail    string
}

// BusinessTripProofForm ...
type BusinessTripProofForm struct {
	VisitDate string `json:"visit_date" form:"visit_date" binding:"required"`
	Filename  string `json:"filename"   form:"filename"`
}

// BusinessTripProofBulkForm ...
type BusinessTripProofBulkForm struct {
	Proofs []BusinessTripProofForm `json:"proofs" form:"proofs"`
}

// BusinessTripProofItemParam ...
type BusinessTripProofItemParam struct {
	VisitDate time.Time
	URL       string
	Filename  string
}

// BusinessTripProofParams ...
type BusinessTripProofParams struct {
	RequestID uuid.UUID
	ActorID   uuid.UUID
	Items     []BusinessTripProofItemParam
}
