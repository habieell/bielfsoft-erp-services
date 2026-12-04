package payloads

import "github.com/google/uuid"

// CreatePositionForm ...
type CreatePositionForm struct {
	DepartmentID    uuid.UUID `json:"department_id" binding:"required"`
	PositionLevelID uuid.UUID `json:"position_level_id" binding:"required"`
	Name            string    `json:"name" binding:"required,max=255"`
	Description     *string   `json:"description" binding:"omitempty"`
}

// UpdatePositionForm ...
type UpdatePositionForm struct {
	DepartmentID    *uuid.UUID `json:"department_id" binding:"omitempty"`
	PositionLevelID *uuid.UUID `json:"position_level_id" binding:"omitempty"`
	Name            *string    `json:"name" binding:"omitempty,max=255"`
	Description     *string    `json:"description" binding:"omitempty"`
}
