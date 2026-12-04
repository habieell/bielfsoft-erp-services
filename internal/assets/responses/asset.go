package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type AssetQuery struct {
	Search       string
	CompanyID    *uuid.UUID
	OfficeID     *uuid.UUID
	CategoryID   *uuid.UUID
	TrackingMode string
	Condition    string
	Available    *bool
	Sort         string
	Order        string
	Page         int
	PerPage      int
}

type Asset struct {
	ID                uuid.UUID        `db:"id" json:"id"`
	CategoryID        uuid.UUID        `db:"category_id" json:"-"`
	Category          *json.RawMessage `db:"category" json:"category"`
	Company           *json.RawMessage `db:"company" json:"company"`
	Office            *json.RawMessage `db:"office" json:"office"`
	TrackingMode      string           `db:"tracking_mode" json:"tracking_mode"`
	AssetCode         string           `db:"asset_code" json:"asset_code"`
	SerialNumber      *string          `db:"serial_number" json:"serial_number"`
	Name              string           `db:"name" json:"name"`
	Brand             *string          `db:"brand" json:"brand"`
	Model             *string          `db:"model" json:"model"`
	Description       *string          `db:"description" json:"description"`
	Condition         string           `db:"condition" json:"condition"`
	QuantityTotal     int              `db:"quantity_total" json:"quantity_total"`
	QuantityAssigned  int              `db:"quantity_assigned" json:"quantity_assigned"`
	QuantityAvailable int              `db:"quantity_available" json:"quantity_available"`
	PurchaseDate      *time.Time       `db:"purchase_date" json:"purchase_date"`
	PurchasePrice     *float64         `db:"purchase_price" json:"purchase_price"`
	CurrencyCode      *string          `db:"currency_code" json:"currency_code"`
	WarrantyExpiry    *time.Time       `db:"warranty_expiry" json:"warranty_expiry"`
	SupplierName      *string          `db:"supplier_name" json:"supplier_name"`
	Available         bool             `db:"available" json:"available"`
	ActiveAssignments *json.RawMessage `db:"active_assignments" json:"active_assignments"`
	Files             *json.RawMessage `db:"files" json:"files"`
	UpdatedAt         time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt         time.Time        `db:"created_at" json:"created_at"`
}
