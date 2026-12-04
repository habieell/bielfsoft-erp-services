package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// VehicleQuery ...
type VehicleQuery struct {
	Search    string
	CompanyID *uuid.UUID
	OfficeID  *uuid.UUID
	Kind      string
	Brand     string
	Plate     string
	Active    *bool
	FromYear  *int
	ToYear    *int
	Sort      string
	Order     string
	Page      int
	PerPage   int
}

// Vehicle ...
type Vehicle struct {
	ID              uuid.UUID        `db:"id, primarykey" json:"id"`
	CompanyID       uuid.UUID        `db:"company_id" json:"-"`
	Company         *json.RawMessage `db:"company" json:"company"`
	OfficeID        *uuid.UUID       `db:"office_id" json:"-"`
	Office          *json.RawMessage `db:"office" json:"office"`
	Kind            string           `db:"kind" json:"kind"`
	Brand           string           `db:"brand" json:"brand"`
	Model           *string          `db:"model" json:"model"`
	PlateNumber     string           `db:"plate_number" json:"plate_number"`
	ManufactureYear *int             `db:"manufacture_year" json:"manufacture_year"`
	Color           *string          `db:"color" json:"color"`
	Active          bool             `db:"active" json:"active"`
	Available       bool             `db:"available" json:"available"`
	UpdatedAt       time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt       time.Time        `db:"created_at" json:"created_at"`
}
