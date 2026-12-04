package payloads

// AttendanceCheckInForm ...
type AttendanceCheckInForm struct {
	Lat string `form:"lat" binding:"required"`
	Lng string `form:"lng" binding:"required"`
}

// AttendanceCheckOutForm ...
type AttendanceCheckOutForm struct {
	Lat string `form:"lat" binding:"required"`
	Lng string `form:"lng" binding:"required"`
}

// AttendanceNoteForm ...
type AttendanceNoteForm struct {
	Note string `json:"note" binding:"required"`
}
