package payloads

// AttendanceCorrectionCreateForm ...
type AttendanceCorrectionCreateForm struct {
	CorrectionType string `form:"correction_type" binding:"required,oneof=LATE ABSENT"`
	CorrectionDate string `form:"correction_date" binding:"required"`
	Note           string `form:"note"`
}

// AttendanceCorrectionApproveForm ...
type AttendanceCorrectionApproveForm struct {
	Note string `json:"note"`
}

// AttendanceCorrectionRejectForm ...
type AttendanceCorrectionRejectForm struct {
	Note string `json:"note"`
}
