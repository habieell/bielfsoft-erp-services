package payloads

// CreateWorkScheduleForm ...
type CreateWorkScheduleForm struct {
	Name string `json:"name" binding:"required,max=255"`
}

// UpdateWorkScheduleForm ...
type UpdateWorkScheduleForm struct {
	Name *string `json:"name" binding:"omitempty,max=255"`
}
