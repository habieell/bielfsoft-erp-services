package payloads

import "github.com/google/uuid"

// CreateVehicleForm ...
type CreateVehicleForm struct {
	CompanyID       uuid.UUID  `json:"company_id" binding:"required"`
	OfficeID        *uuid.UUID `json:"office_id" binding:"omitempty"`
	Kind            string     `json:"kind" binding:"required,oneof=CAR MOTORCYCLE TRUCK BUS OTHER"`
	Brand           string     `json:"brand" binding:"required,max=100"`
	Model           *string    `json:"model" binding:"omitempty,max=100"`
	PlateNumber     string     `json:"plate_number" binding:"required,max=20"`
	ManufactureYear *int       `json:"manufacture_year" binding:"omitempty"`
	Color           *string    `json:"color" binding:"omitempty,max=50"`
	Active          *bool      `json:"active" binding:"omitempty"`
}

// UpdateVehicleForm ...
type UpdateVehicleForm struct {
	CompanyID       *uuid.UUID `json:"company_id" binding:"omitempty"`
	OfficeID        *uuid.UUID `json:"office_id" binding:"omitempty"`
	Kind            *string    `json:"kind" binding:"omitempty,oneof=CAR MOTORCYCLE TRUCK BUS OTHER"`
	Brand           *string    `json:"brand" binding:"omitempty,max=100"`
	Model           *string    `json:"model" binding:"omitempty,max=100"`
	PlateNumber     *string    `json:"plate_number" binding:"omitempty,max=20"`
	ManufactureYear *int       `json:"manufacture_year" binding:"omitempty"`
	Color           *string    `json:"color" binding:"omitempty,max=50"`
	Active          *bool      `json:"active" binding:"omitempty"`
}
