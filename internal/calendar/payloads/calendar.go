package payloads

// UpdateDayForm ...
type UpdateDayForm struct {
	IsHoliday         *bool   `json:"is_holiday" binding:"omitempty"`
	IsNationalHoliday *bool   `json:"is_national_holiday" binding:"omitempty"`
	IsJointLeave      *bool   `json:"is_joint_leave" binding:"omitempty"`
	Description       *string `json:"description" binding:"omitempty,max=255"`
	Source            *string `json:"source" binding:"omitempty,max=20"`
	Ref               *string `json:"ref" binding:"omitempty,max=255"`
}

// BulkUpdateDayItem ...
type BulkUpdateDayItem struct {
	Date              string  `json:"date" binding:"required"`
	IsHoliday         *bool   `json:"is_holiday" binding:"omitempty"`
	IsNationalHoliday *bool   `json:"is_national_holiday" binding:"omitempty"`
	IsJointLeave      *bool   `json:"is_joint_leave" binding:"omitempty"`
	Description       *string `json:"description" binding:"omitempty,max=255"`
	Source            *string `json:"source" binding:"omitempty,max=20"`
	Type              *string `json:"type" binding:"omitempty,max=20"`
	Ref               *string `json:"ref" binding:"omitempty,max=255"`
}

// BulkUpdateDayForm ...
type BulkUpdateDayForm struct {
	Items []BulkUpdateDayItem `json:"items" binding:"required"`
}
