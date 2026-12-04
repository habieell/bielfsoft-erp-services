package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// VehicleUsageQuery ...
type VehicleUsageQuery struct {
	Search         string
	VehicleID      *uuid.UUID
	UserID         *uuid.UUID
	BusinessTripID *uuid.UUID
	CompanyID      *uuid.UUID
	OfficeID       *uuid.UUID
	FromStartTime  *time.Time
	ToStartTime    *time.Time
	Sort           string
	Order          string
	Page           int
	PerPage        int
}

// VehicleUsage ...
type VehicleUsage struct {
	ID             uuid.UUID        `db:"id, primarykey" json:"id"`
	VehicleID      uuid.UUID        `db:"vehicle_id" json:"-"`
	Vehicle        *json.RawMessage `db:"vehicle" json:"vehicle"`
	UserID         *uuid.UUID       `db:"user_id" json:"-"`
	User           *json.RawMessage `db:"user_json" json:"user"`
	DriverID       *uuid.UUID       `db:"driver_id" json:"-"`
	Driver         *json.RawMessage `db:"driver_json" json:"driver"`
	BusinessTripID *uuid.UUID       `db:"business_trip_id" json:"-"`
	BusinessTrip   *json.RawMessage `db:"business_trip" json:"business_trip"`
	Purpose        *string          `db:"purpose" json:"purpose"`
	Origin         *string          `db:"origin" json:"origin"`
	Destination    *string          `db:"destination" json:"destination"`
	StartTime      time.Time        `db:"start_time" json:"start_time"`
	EndTime        *time.Time       `db:"end_time" json:"end_time"`
	OdometerStart  *float64         `db:"odometer_start" json:"odometer_start"`
	OdometerEnd    *float64         `db:"odometer_end" json:"odometer_end"`
	UpdatedAt      time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt      time.Time        `db:"created_at" json:"created_at"`
	Available      bool             `db:"-" json:"available"`
}

// VehicleAvailabilityQuery ...
type VehicleAvailabilityQuery struct {
	VehicleID      *uuid.UUID
	CompanyID      *uuid.UUID
	OfficeID       *uuid.UUID
	StartTime      time.Time
	EndTime        time.Time
	FilterByPeriod bool
	UseNow         bool
	Page           int
	PerPage        int
}

// VehicleAvailabilityUsage ...
type VehicleAvailabilityUsage struct {
	ID           *uuid.UUID       `json:"id"`
	Purpose      *string          `json:"purpose"`
	StartTime    *time.Time       `json:"start_time"`
	EndTime      *time.Time       `json:"end_time"`
	InUseNow     bool             `json:"in_use_now"`
	User         *json.RawMessage `json:"user"`
	Driver       *json.RawMessage `json:"driver"`
	BusinessTrip *json.RawMessage `json:"business_trip"`
}

// VehicleAvailability ...
type VehicleAvailability struct {
	VehicleID  uuid.UUID                  `json:"vehicle_id"`
	Vehicle    *json.RawMessage           `json:"vehicle"`
	Company    *json.RawMessage           `json:"company"`
	Office     *json.RawMessage           `json:"office"`
	Available  bool                       `json:"available"`
	Usages     []VehicleAvailabilityUsage `json:"usages"`
	PeriodFrom time.Time                  `json:"period_from"`
	PeriodTo   time.Time                  `json:"period_to"`
}
