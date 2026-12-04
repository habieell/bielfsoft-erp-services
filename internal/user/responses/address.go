package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AddressQuery ...
type AddressQuery struct {
	Search      string
	UserID      *uuid.UUID
	AddressType string
	City        string
	Province    string
	PostalCode  string
	Sort        string
	Order       string
	Page        int
	PerPage     int
}

// Address ...
type Address struct {
	ID          uuid.UUID        `db:"id, primarykey" json:"id"`
	UserID      uuid.UUID        `db:"user_id" json:"-"`
	User        *json.RawMessage `db:"user" json:"user"`
	AddressType string           `db:"address_type" json:"address_type"`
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
