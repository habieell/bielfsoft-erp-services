package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ContractComponentQuery ...
type ContractComponentQuery struct {
	Search          string
	ContractID      *uuid.UUID
	ComponentTypeID *uuid.UUID
	Sort            string
	Order           string
	Page            int
	PerPage         int
}

// ContractComponent ...
type ContractComponent struct {
	ID              uuid.UUID        `db:"id, primarykey" json:"id"`
	ContractID      uuid.UUID        `db:"contract_id" json:"contract_id"`
	ComponentTypeID uuid.UUID        `db:"component_type_id" json:"-"`
	ComponentType   *json.RawMessage `db:"component_type" json:"component_type"`
	Amount          float64          `db:"amount" json:"amount"`
	CurrencyCode    string           `db:"currency_code" json:"currency_code"`
	Note            *string          `db:"note" json:"note"`
	UpdatedAt       time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt       time.Time        `db:"created_at" json:"created_at"`
}
