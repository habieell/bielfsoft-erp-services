package payloads

type CreateMeetingRoomBookForm struct {
	MeetingRoomID string  `json:"meeting_room_id" binding:"required,uuid"`
	Title         string  `json:"title" binding:"required,max=200"`
	Agenda        *string `json:"agenda" binding:"omitempty"`
	BookingDate   string  `json:"booking_date" binding:"required"`
	StartTime     string  `json:"start_time" binding:"required"`
	EndTime       string  `json:"end_time" binding:"required"`
}

type UpdateMeetingRoomBookForm struct {
	MeetingRoomID *string `json:"meeting_room_id" binding:"omitempty,uuid"`
	Title         *string `json:"title" binding:"omitempty,max=200"`
	Agenda        *string `json:"agenda" binding:"omitempty"`
	BookingDate   *string `json:"booking_date" binding:"omitempty"`
	StartTime     *string `json:"start_time" binding:"omitempty"`
	EndTime       *string `json:"end_time" binding:"omitempty"`
}
