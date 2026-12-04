package payloads

import "github.com/google/uuid"

// CreateAssetForm ...
type CreateAssetForm struct {
	CategoryID     uuid.UUID `json:"category_id" binding:"required"`
	TrackingMode   string    `json:"tracking_mode" binding:"required,oneof=PER_UNIT BULK"`
	AssetCode      string    `json:"asset_code" binding:"required,max=50"`
	SerialNumber   *string   `json:"serial_number" binding:"omitempty,max=150"`
	Name           string    `json:"name" binding:"required,max=255"`
	Brand          *string   `json:"brand" binding:"omitempty,max=100"`
	Model          *string   `json:"model" binding:"omitempty,max=100"`
	Description    *string   `json:"description" binding:"omitempty"`
	Condition      string    `json:"condition" binding:"required,oneof=GOOD MINOR_DAMAGE DAMAGED UNDER_REPAIR"`
	QuantityTotal  int       `json:"quantity_total" binding:"required,min=1"`
	PurchaseDate   *string   `json:"purchase_date" binding:"omitempty"`
	PurchasePrice  *float64  `json:"purchase_price" binding:"omitempty"`
	CurrencyCode   *string   `json:"currency_code" binding:"omitempty,len=3"`
	WarrantyExpiry *string   `json:"warranty_expiry" binding:"omitempty"`
	SupplierName   *string   `json:"supplier_name" binding:"omitempty,max=255"`
}

// UpdateAssetForm ...
type UpdateAssetForm struct {
	CategoryID     *uuid.UUID `json:"category_id" binding:"omitempty"`
	TrackingMode   *string    `json:"tracking_mode" binding:"omitempty,oneof=PER_UNIT BULK"`
	AssetCode      *string    `json:"asset_code" binding:"omitempty,max=50"`
	SerialNumber   *string    `json:"serial_number" binding:"omitempty,max=150"`
	Name           *string    `json:"name" binding:"omitempty,max=255"`
	Brand          *string    `json:"brand" binding:"omitempty,max=100"`
	Model          *string    `json:"model" binding:"omitempty,max=100"`
	Description    *string    `json:"description" binding:"omitempty"`
	Condition      *string    `json:"condition" binding:"omitempty,oneof=GOOD MINOR_DAMAGE DAMAGED UNDER_REPAIR"`
	QuantityTotal  *int       `json:"quantity_total" binding:"omitempty,min=1"`
	PurchaseDate   *string    `json:"purchase_date" binding:"omitempty"`
	PurchasePrice  *float64   `json:"purchase_price" binding:"omitempty"`
	CurrencyCode   *string    `json:"currency_code" binding:"omitempty,len=3"`
	WarrantyExpiry *string    `json:"warranty_expiry" binding:"omitempty"`
	SupplierName   *string    `json:"supplier_name" binding:"omitempty,max=255"`
}
