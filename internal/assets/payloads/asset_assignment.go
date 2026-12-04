package payloads

import "github.com/google/uuid"

// CreateAssetAssignmentForm ...
type CreateAssetAssignmentForm struct {
	AssetID            uuid.UUID  `json:"asset_id" binding:"required"`
	AssigneeUserID     *uuid.UUID `json:"assignee_user_id" binding:"omitempty"`
	AssignedPlace      *string    `json:"assigned_place" binding:"omitempty,max=255"`
	AssignedDate       string     `json:"assigned_date" binding:"required"`
	ExpectedReturnDate *string    `json:"expected_return_date" binding:"omitempty"`
	Quantity           int        `json:"quantity" binding:"required,min=1"`
	ConditionOnAssign  *string    `json:"condition_on_assign" binding:"omitempty,oneof=GOOD MINOR_DAMAGE DAMAGED UNDER_REPAIR"`
	Notes              *string    `json:"notes" binding:"omitempty"`
}

// UpdateAssetAssignmentForm ...
type UpdateAssetAssignmentForm struct {
	AssigneeUserID     *uuid.UUID `json:"assignee_user_id" binding:"omitempty"`
	AssignedPlace      *string    `json:"assigned_place" binding:"omitempty,max=255"`
	AssignedDate       *string    `json:"assigned_date" binding:"omitempty"`
	ExpectedReturnDate *string    `json:"expected_return_date" binding:"omitempty"`
	Quantity           *int       `json:"quantity" binding:"omitempty,min=1"`
	ConditionOnAssign  *string    `json:"condition_on_assign" binding:"omitempty,oneof=GOOD MINOR_DAMAGE DAMAGED UNDER_REPAIR"`
	Notes              *string    `json:"notes" binding:"omitempty"`
}

// ReturnAssetAssignmentForm ...
type ReturnAssetAssignmentForm struct {
	ReturnedDate      string  `json:"returned_date" binding:"required"`
	ConditionOnReturn *string `json:"condition_on_return" binding:"omitempty,oneof=GOOD MINOR_DAMAGE DAMAGED UNDER_REPAIR"`
	Notes             *string `json:"notes" binding:"omitempty"`
}
