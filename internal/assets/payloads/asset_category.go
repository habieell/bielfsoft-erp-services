package payloads

import "github.com/google/uuid"

// CreateAssetCategoryForm ...
type CreateAssetCategoryForm struct {
	CompanyID   uuid.UUID `json:"company_id" binding:"required"`
	OfficeID    uuid.UUID `json:"office_id" binding:"required"`
	Name        string    `json:"name" binding:"required,max=100"`
	Description *string   `json:"description" binding:"omitempty"`
	IsActive    *bool     `json:"is_active" binding:"omitempty"`
}

// UpdateAssetCategoryForm ...
type UpdateAssetCategoryForm struct {
	CompanyID   *uuid.UUID `json:"company_id" binding:"omitempty"`
	OfficeID    *uuid.UUID `json:"office_id" binding:"omitempty"`
	Name        *string    `json:"name" binding:"omitempty,max=100"`
	Description *string    `json:"description" binding:"omitempty"`
	IsActive    *bool      `json:"is_active" binding:"omitempty"`
}
