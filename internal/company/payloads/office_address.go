package payloads

import "github.com/google/uuid"

// CreateOfficeAddressForm ...
type CreateOfficeAddressForm struct {
	OfficeID    uuid.UUID `json:"office_id" binding:"required"`
	Street      *string   `json:"street" binding:"omitempty,max=255"`
	RT          *string   `json:"rt" binding:"omitempty,max=10"`
	RW          *string   `json:"rw" binding:"omitempty,max=10"`
	Village     *string   `json:"village" binding:"omitempty,max=100"`
	SubDistrict *string   `json:"sub_district" binding:"omitempty,max=100"`
	City        *string   `json:"city" binding:"omitempty,max=100"`
	Province    *string   `json:"province" binding:"omitempty,max=100"`
	Country     *string   `json:"country" binding:"omitempty,max=100"`
	PostalCode  *string   `json:"postal_code" binding:"omitempty,max=20"`
}

// UpdateOfficeAddressForm ...
type UpdateOfficeAddressForm struct {
	OfficeID    *uuid.UUID `json:"office_id" binding:"omitempty"`
	Street      *string    `json:"street" binding:"omitempty,max=255"`
	RT          *string    `json:"rt" binding:"omitempty,max=10"`
	RW          *string    `json:"rw" binding:"omitempty,max=10"`
	Village     *string    `json:"village" binding:"omitempty,max=100"`
	SubDistrict *string    `json:"sub_district" binding:"omitempty,max=100"`
	City        *string    `json:"city" binding:"omitempty,max=100"`
	Province    *string    `json:"province" binding:"omitempty,max=100"`
	Country     *string    `json:"country" binding:"omitempty,max=100"`
	PostalCode  *string    `json:"postal_code" binding:"omitempty,max=20"`
}
