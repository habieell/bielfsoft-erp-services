package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AssetCategoryQuery ...
type AssetCategoryQuery struct {
	Search    string
	CompanyID *uuid.UUID
	OfficeID  *uuid.UUID
	IsActive  *bool
	Sort      string
	Order     string
	Page      int
	PerPage   int
}

// AssetCategory ...
type AssetCategory struct {
	ID          uuid.UUID        `db:"id" json:"id"`
	CompanyID   uuid.UUID        `db:"company_id" json:"-"`
	Company     *json.RawMessage `db:"company" json:"company"`
	OfficeID    uuid.UUID        `db:"office_id" json:"-"`
	Office      *json.RawMessage `db:"office" json:"office"`
	Name        string           `db:"name" json:"name"`
	Description *string          `db:"description" json:"description"`
	IsActive    bool             `db:"is_active" json:"is_active"`
	AssetCount  int              `db:"asset_count" json:"asset_count"`
	UpdatedAt   time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt   time.Time        `db:"created_at" json:"created_at"`
}
