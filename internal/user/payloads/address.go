package payloads

import "github.com/google/uuid"

// CreateAddressForm ...
type CreateAddressForm struct {
	UserID      uuid.UUID `json:"user_id" binding:"required"`
	AddressType string    `json:"address_type" binding:"required,oneof=PARENT_HOME OWN_HOME RENTED DORM OTHER"`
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

// UpdateAddressForm ...
type UpdateAddressForm struct {
	UserID      *uuid.UUID `json:"user_id" binding:"omitempty"`
	AddressType *string    `json:"address_type" binding:"omitempty,oneof=PARENT_HOME OWN_HOME RENTED DORM OTHER"`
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
