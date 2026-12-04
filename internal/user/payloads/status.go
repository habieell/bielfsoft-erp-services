package payloads

import "github.com/google/uuid"

// CreateStatusForm ...
type CreateStatusForm struct {
	UserID        uuid.UUID `json:"user_id" binding:"required"`
	MaritalStatus string    `json:"marital_status" binding:"required,oneof=SINGLE MARRIED"`
	TaxStatus     string    `json:"tax_status" binding:"required,oneof=TK/0 TK/1 TK/2 TK/3 K/0 K/1 K/2 K/3"`
}

// UpdateStatusForm ...
type UpdateStatusForm struct {
	UserID        *uuid.UUID `json:"user_id" binding:"omitempty"`
	MaritalStatus *string    `json:"marital_status" binding:"omitempty,oneof=SINGLE MARRIED"`
	TaxStatus     *string    `json:"tax_status" binding:"omitempty,oneof=TK/0 TK/1 TK/2 TK/3 K/0 K/1 K/2 K/3"`
}
