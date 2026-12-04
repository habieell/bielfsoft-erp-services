package payloads

import "github.com/google/uuid"

// CompensationEmployeeCreateForm ...
type CompensationEmployeeCreateForm struct {
	OfficeID    uuid.UUID                        `json:"office_id" binding:"required"`
	Name        string                           `json:"name" binding:"required"`
	Description *string                          `json:"description"`
	EventDates  []Date                           `json:"event_dates" binding:"required,min=1"`
	Members     []CompensationEmployeeMemberItem `json:"members" binding:"required,min=1"`
}

// CompensationEmployeeUpdateForm ...
type CompensationEmployeeUpdateForm = CompensationEmployeeCreateForm
