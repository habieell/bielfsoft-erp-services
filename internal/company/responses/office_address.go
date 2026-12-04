package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// OfficeAddressQuery ...
type OfficeAddressQuery struct {
	Search     string
	OfficeID   *uuid.UUID
	City       string
	Province   string
	PostalCode string
	Sort       string
	Order      string
	Page       int
	PerPage    int
}

// OfficeAddress ...
type OfficeAddress struct {
	ID          uuid.UUID        `db:"id, primarykey" json:"id"`
	OfficeID    uuid.UUID        `db:"office_id" json:"-"`
	Office      *json.RawMessage `db:"office" json:"office"`
	Street      *string          `db:"street" json:"street"`
	RT          *string          `db:"rt" json:"rt"`
	RW          *string          `db:"rw" json:"rw"`
	Village     *string          `db:"village" json:"village"`
	SubDistrict *string          `db:"sub_district" json:"sub_district"`
	City        *string          `db:"city" json:"city"`
	Province    *string          `db:"province" json:"province"`
	Country     *string          `db:"country" json:"country"`
	PostalCode  *string          `db:"postal_code" json:"postal_code"`
	UpdatedAt   time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt   time.Time        `db:"created_at" json:"created_at"`
}
