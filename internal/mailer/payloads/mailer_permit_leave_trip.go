package payloads

// RequestNotificationMailForm ...
type RequestNotificationMailForm struct {
	Kind          string   `json:"kind" binding:"required,oneof=PERMIT LEAVE BUSINESS_TRIP"`
	SubmissionID  string   `json:"submission_id" binding:"required,uuid"`
	RequestLabel  string   `json:"request_label" binding:"required,min=1,max=100"`
	TypeLabel     string   `json:"type_label" binding:"required,min=1,max=150"`
	ApplicantName string   `json:"applicant_name" binding:"required,min=1,max=255"`
	ApplicantNIP  string   `json:"applicant_nip" binding:"required,min=1,max=100"`
	Note          string   `json:"note" binding:"omitempty,max=1000"`
	ReceiverEmail []string `json:"receiver_email" binding:"required,min=1,dive,required,email"`
	Cc            []string `json:"cc" binding:"omitempty,dive,email"`
	Subject       string   `json:"subject" binding:"omitempty,min=1,max=255"`
}

// DecisionNotificationMailForm ...
type DecisionNotificationMailForm struct {
	Kind          string   `json:"kind" binding:"required,oneof=PERMIT LEAVE BUSINESS_TRIP"`
	SubmissionID  string   `json:"submission_id" binding:"required,uuid"`
	RequestLabel  string   `json:"request_label" binding:"required,min=1,max=100"`
	TypeLabel     string   `json:"type_label" binding:"required,min=1,max=150"`
	ApplicantName string   `json:"applicant_name" binding:"required,min=1,max=255"`
	ApplicantNIP  string   `json:"applicant_nip" binding:"required,min=1,max=100"`
	StatusLabel   string   `json:"status_label" binding:"required,min=1,max=100"`
	DecidedBy     string   `json:"decided_by" binding:"required,min=1,max=255"`
	DecidedAt     string   `json:"decided_at" binding:"required,min=1,max=255"`
	Note          string   `json:"note" binding:"omitempty,max=1000"`
	ApproverNote  string   `json:"approver_note" binding:"omitempty,max=1000"`
	ReceiverEmail []string `json:"receiver_email" binding:"required,min=1,dive,required,email"`
	Cc            []string `json:"cc" binding:"omitempty,dive,email"`
	Subject       string   `json:"subject" binding:"omitempty,min=1,max=255"`
}
