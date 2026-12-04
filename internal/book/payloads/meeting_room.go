package payloads

type CreateMeetingRoomForm struct {
	OfficeID    *string `json:"office_id" binding:"omitempty,uuid"`
	Code        string  `json:"code" binding:"required,max=50"`
	Name        string  `json:"name" binding:"required,max=150"`
	Description *string `json:"description" binding:"omitempty"`
	Capacity    *int    `json:"capacity" binding:"omitempty,gte=0"`
	Floor       *string `json:"floor" binding:"omitempty,max=50"`
	Status      *string `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type UpdateMeetingRoomForm struct {
	OfficeID    *string `json:"office_id"`
	Code        string  `json:"code" binding:"required,max=50"`
	Name        string  `json:"name" binding:"required,max=150"`
	Description *string `json:"description" binding:"omitempty"`
	Capacity    *int    `json:"capacity" binding:"omitempty,gte=0"`
	Floor       *string `json:"floor" binding:"omitempty,max=50"`
	Status      string  `json:"status" binding:"required,oneof=ACTIVE INACTIVE"`
}
