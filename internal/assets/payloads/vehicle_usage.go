package payloads

import "github.com/google/uuid"

// CreateVehicleUsageForm ...
type CreateVehicleUsageForm struct {
	VehicleID      uuid.UUID  `json:"vehicle_id" binding:"required"`
	UserID         *uuid.UUID `json:"user_id" binding:"omitempty"`
	DriverID       *uuid.UUID `json:"driver_id" binding:"omitempty"`
	BusinessTripID *uuid.UUID `json:"business_trip_id" binding:"omitempty"`
	Purpose        *string    `json:"purpose" binding:"omitempty"`
	Origin         *string    `json:"origin" binding:"omitempty"`
	Destination    *string    `json:"destination" binding:"omitempty"`
	StartTime      string     `json:"start_time" binding:"required"`
	EndTime        *string    `json:"end_time" binding:"omitempty"`
	OdometerStart  *float64   `json:"odometer_start" binding:"omitempty"`
	OdometerEnd    *float64   `json:"odometer_end" binding:"omitempty"`
}

// UpdateVehicleUsageForm ...
type UpdateVehicleUsageForm struct {
	VehicleID      *uuid.UUID `json:"vehicle_id" binding:"omitempty"`
	UserID         *uuid.UUID `json:"user_id" binding:"omitempty"`
	DriverID       *uuid.UUID `json:"driver_id" binding:"omitempty"`
	BusinessTripID *uuid.UUID `json:"business_trip_id" binding:"omitempty"`
	Purpose        *string    `json:"purpose" binding:"omitempty"`
	Origin         *string    `json:"origin" binding:"omitempty"`
	Destination    *string    `json:"destination" binding:"omitempty"`
	StartTime      *string    `json:"start_time" binding:"omitempty"`
	EndTime        *string    `json:"end_time" binding:"omitempty"`
	OdometerStart  *float64   `json:"odometer_start" binding:"omitempty"`
	OdometerEnd    *float64   `json:"odometer_end" binding:"omitempty"`
}
