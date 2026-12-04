package payloads

// CreatePositionLevelForm ...
type CreatePositionLevelForm struct {
	Name        string  `json:"name" binding:"required,max=50"`
	Description *string `json:"description" binding:"omitempty"`
}

// UpdatePositionLevelForm ...
type UpdatePositionLevelForm struct {
	Name        *string `json:"name" binding:"omitempty,max=50"`
	Description *string `json:"description" binding:"omitempty"`
}
