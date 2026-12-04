package payloads

import "github.com/google/uuid"

// CreateJobdeskForm ...
type CreateJobdeskForm struct {
	PositionID uuid.UUID `json:"position_id" binding:"required"`
	Task       string    `json:"task" binding:"required"`
}

// UpdateJobdeskForm ...
type UpdateJobdeskForm struct {
	PositionID *uuid.UUID `json:"position_id" binding:"omitempty"`
	Task       *string    `json:"task" binding:"omitempty"`
}
