package payloads

import (
	"github.com/google/uuid"
	"example.com/jkerp/erp/backend/utils"
)

// CreateDepartmentForm ...
type CreateDepartmentForm struct {
	OfficeID     uuid.UUID `json:"office_id" binding:"required"`
	DirectorID   uuid.UUID `json:"director_id" binding:"omitempty"`
	ManagerID    uuid.UUID `json:"manager_id" binding:"omitempty"`
	SupervisorID uuid.UUID `json:"supervisor_id" binding:"omitempty"`
	Name         string    `json:"name" binding:"required,max=255"`
}

// UpdateDepartmentForm ...
type UpdateDepartmentForm struct {
	OfficeID     *uuid.UUID         `json:"office_id" binding:"omitempty"`
	DirectorID   utils.NullableUUID `json:"director_id" binding:"omitempty"`
	ManagerID    utils.NullableUUID `json:"manager_id" binding:"omitempty"`
	SupervisorID utils.NullableUUID `json:"supervisor_id" binding:"omitempty"`
	Name         *string            `json:"name" binding:"omitempty,max=255"`
}
