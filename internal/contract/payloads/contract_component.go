package payloads

import "github.com/google/uuid"

// CreateContractComponentForm ...
type CreateContractComponentForm struct {
	ContractID      uuid.UUID `json:"contract_id" binding:"required"`
	ComponentTypeID uuid.UUID `json:"component_type_id" binding:"required"`
	Amount          float64   `json:"amount" binding:"required,gte=0"`
	CurrencyCode    *string   `json:"currency_code" binding:"omitempty,len=3"`
	Note            *string   `json:"note" binding:"omitempty"`
}

// UpdateContractComponentForm ...
type UpdateContractComponentForm struct {
	ContractID      *uuid.UUID `json:"contract_id" binding:"omitempty"`
	ComponentTypeID *uuid.UUID `json:"component_type_id" binding:"omitempty"`
	Amount          *float64   `json:"amount" binding:"omitempty,gte=0"`
	CurrencyCode    *string    `json:"currency_code" binding:"omitempty,len=3"`
	Note            *string    `json:"note" binding:"omitempty"`
}
