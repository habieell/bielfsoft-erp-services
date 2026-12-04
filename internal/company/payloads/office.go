package payloads

import "github.com/google/uuid"

// CreateOfficeForm ...
type CreateOfficeForm struct {
	Name        string    `json:"name" binding:"required,min=2,max=255"`
	OfficeType  *string   `json:"office_type" binding:"omitempty,max=100"`
	PhoneNumber *string   `json:"phone_number" binding:"omitempty,max=50"`
	Email       *string   `json:"email" binding:"omitempty,email"`
	CompanyID   uuid.UUID `json:"company_id" binding:"required"`
	HcID        uuid.UUID `json:"hr_id" binding:"required"`
	FinanceID   uuid.UUID `json:"finance_id" binding:"required"`
}

// UpdateOfficeForm ...
type UpdateOfficeForm struct {
	Name        *string    `json:"name" binding:"omitempty,min=2,max=255"`
	OfficeType  *string    `json:"office_type" binding:"omitempty,max=100"`
	PhoneNumber *string    `json:"phone_number" binding:"omitempty,max=50"`
	Email       *string    `json:"email" binding:"omitempty,email"`
	CompanyID   *uuid.UUID `json:"company_id" binding:"omitempty"`
	HcID        *uuid.UUID `json:"hr_id" binding:"omitempty"`
	FinanceID   *uuid.UUID `json:"finance_id" binding:"omitempty"`
}
