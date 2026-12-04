package models

import "log"

// RequestEmailData ...
type RequestEmailData struct {
	DetailURL     string
	RequestLabel  string
	TypeLabel     string
	ApplicantName string
	ApplicantNIP  string
	Note          string
}

// DecisionEmailData ...
type DecisionEmailData struct {
	DetailURL     string
	RequestLabel  string
	TypeLabel     string
	ApplicantName string
	ApplicantNIP  string
	StatusLabel   string
	DecidedBy     string
	DecidedAt     string
	Note          string
	ApproverNote  string
}

// SendRequestNotification ...
func (m MailerModel) SendRequestNotification(subject string, to []string, cc []string, data RequestEmailData) error {
	html, err := renderTemplate("permit_leave_trip_request", data)
	if err != nil {
		return err
	}
	return sendHTMLMail(subject, to, cc, html)
}

// SendDecisionNotification ...
func (m MailerModel) SendDecisionNotification(subject string, to []string, cc []string, data DecisionEmailData) error {
	html, err := renderTemplate("permit_leave_trip_decision", data)
	if err != nil {
		return err
	}
	return sendHTMLMail(subject, to, cc, html)
}

// SendRequestNotificationAsync ...
func (m MailerModel) SendRequestNotificationAsync(subject string, to []string, cc []string, data RequestEmailData) {
	go func() {
		if err := m.SendRequestNotification(subject, to, cc, data); err != nil {
			log.Printf("failed to send request notification email: %v", err)
		}
	}()
}

// SendDecisionNotificationAsync ...
func (m MailerModel) SendDecisionNotificationAsync(subject string, to []string, cc []string, data DecisionEmailData) {
	go func() {
		if err := m.SendDecisionNotification(subject, to, cc, data); err != nil {
			log.Printf("failed to send decision notification email: %v", err)
		}
	}()
}
