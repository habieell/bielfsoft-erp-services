package responses

import (
	"time"

	"github.com/google/uuid"
)

// VehicleUsageDriverQuery ...
type VehicleUsageDriverQuery struct {
	Search   string
	OfficeID uuid.UUID

	StartDate time.Time
	EndDate   time.Time

	StartSecond int
	EndSecond   int

	Sort    string
	Order   string
	Page    int
	PerPage int
}

// DriverBusySlot ...
type DriverBusySlot struct {
	UsageID   uuid.UUID `json:"usage_id"`
	VehicleID uuid.UUID `json:"vehicle_id"`
	Purpose   *string   `json:"purpose"`
	StartTime string    `json:"start_time"`
	EndTime   *string   `json:"end_time"`
	IsDone    bool      `json:"is_done"`
}

// DriverAvailabilityDay ...
type DriverAvailabilityDay struct {
	Date      string           `json:"date"`
	Available bool             `json:"available"`
	Busy      []DriverBusySlot `json:"busy"`
}

// VehicleUsageDriverRow ...
type VehicleUsageDriverRow struct {
	ID           uuid.UUID               `json:"id"`
	NIP          string                  `json:"nip"`
	FirstName    string                  `json:"first_name"`
	LastName     *string                 `json:"last_name"`
	Nickname     *string                 `json:"nickname"`
	PhotoURL     *string                 `json:"photo_url"`
	Availability []DriverAvailabilityDay `json:"availability"`
}
