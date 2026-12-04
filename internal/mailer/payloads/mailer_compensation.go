package payloads

// CompensationRequestNotificationMailForm ...
type CompensationRequestNotificationMailForm struct {
	SubmissionID     string   `json:"submission_id" binding:"required,uuid"`
	RequestLabel     string   `json:"request_label" binding:"omitempty,min=1,max=100"`
	ApplicantName    string   `json:"applicant_name" binding:"required,min=1,max=255"`
	ApplicantNIP     string   `json:"applicant_nip" binding:"required,min=1,max=100"`
	EventName        string   `json:"event_name" binding:"required,min=1,max=255"`
	OfficeName       string   `json:"office_name" binding:"required,min=1,max=255"`
	EventDatesLabel  string   `json:"event_dates_label" binding:"required,min=1,max=255"`
	MemberCount      int      `json:"member_count" binding:"required,min=1"`
	Note             string   `json:"note" binding:"omitempty,max=1000"`
	ReceiverEmail    []string `json:"receiver_email" binding:"required,min=1,dive,required,email"`
	Cc               []string `json:"cc" binding:"omitempty,dive,email"`
	Subject          string   `json:"subject" binding:"omitempty,min=1,max=255"`
	RecipientContext string   `json:"recipient_context" binding:"omitempty,oneof=EMPLOYEE OWNER HR"`
}

// CompensationDecisionNotificationMailForm ...
type CompensationDecisionNotificationMailForm struct {
	SubmissionID     string   `json:"submission_id" binding:"required,uuid"`
	RequestLabel     string   `json:"request_label" binding:"omitempty,min=1,max=100"`
	ApplicantName    string   `json:"applicant_name" binding:"required,min=1,max=255"`
	ApplicantNIP     string   `json:"applicant_nip" binding:"required,min=1,max=100"`
	EventName        string   `json:"event_name" binding:"required,min=1,max=255"`
	OfficeName       string   `json:"office_name" binding:"required,min=1,max=255"`
	EventDatesLabel  string   `json:"event_dates_label" binding:"required,min=1,max=255"`
	MemberCount      int      `json:"member_count" binding:"required,min=1"`
	StatusLabel      string   `json:"status_label" binding:"required,min=1,max=100"`
	DecidedBy        string   `json:"decided_by" binding:"required,min=1,max=255"`
	DecidedAt        string   `json:"decided_at" binding:"required,min=1,max=255"`
	Note             string   `json:"note" binding:"omitempty,max=1000"`
	ApproverNote     string   `json:"approver_note" binding:"omitempty,max=1000"`
	ReceiverEmail    []string `json:"receiver_email" binding:"required,min=1,dive,required,email"`
	Cc               []string `json:"cc" binding:"omitempty,dive,email"`
	Subject          string   `json:"subject" binding:"omitempty,min=1,max=255"`
	RecipientContext string   `json:"recipient_context" binding:"omitempty,oneof=EMPLOYEE OWNER HR"`
}
