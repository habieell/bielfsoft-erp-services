package payloads

// MailerTestForm ...
type MailerTestForm struct {
	Type          string   `json:"type" binding:"required,min=1,max=50"`
	Subject       string   `json:"subject" binding:"required,min=1,max=255"`
	ReceiverEmail []string `json:"receiver_email" binding:"required,min=1,dive,required,email"`
	Cc            []string `json:"cc" binding:"omitempty,dive,email"`
}
