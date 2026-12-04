package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AssetFileQuery ...
type AssetFileQuery struct {
	Search   string
	AssetID  *uuid.UUID
	FileType string
	Sort     string
	Order    string
	Page     int
	PerPage  int
}

// AssetFile ...
type AssetFile struct {
	ID          uuid.UUID        `db:"id" json:"id"`
	AssetID     uuid.UUID        `db:"asset_id" json:"-"`
	Asset       *json.RawMessage `db:"asset" json:"asset"`
	FileType    string           `db:"file_type" json:"file_type"`
	FileName    string           `db:"file_name" json:"file_name"`
	FileURL     string           `db:"file_url" json:"file_url"`
	Description *string          `db:"description" json:"description"`
	UpdatedAt   time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt   time.Time        `db:"created_at" json:"created_at"`
}
