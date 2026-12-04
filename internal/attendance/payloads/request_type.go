package payloads

// CreateRequestTypeForm ...
type CreateRequestTypeForm struct {
	Kind       string `json:"kind" binding:"required,oneof=LEAVE PERMIT BUSINESS_TRIP"`
	Code       string `json:"code" binding:"required,max=64"`
	Name       string `json:"name" binding:"required,max=128"`
	MaxDays    *int   `json:"max_days" binding:"omitempty,gte=0"`
	MaxMinutes *int   `json:"max_minutes" binding:"omitempty,gte=0"`
}

// UpdateRequestTypeForm ...
type UpdateRequestTypeForm struct {
	Kind       *string `json:"kind" binding:"omitempty,oneof=LEAVE PERMIT BUSINESS_TRIP"`
	Code       *string `json:"code" binding:"omitempty,max=64"`
	Name       *string `json:"name" binding:"omitempty,max=128"`
	MaxDays    *int    `json:"max_days" binding:"omitempty,gte=0"`
	MaxMinutes *int    `json:"max_minutes" binding:"omitempty,gte=0"`
}
