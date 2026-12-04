package models

import "log"

// CompensationRequestEmailData ...
type CompensationRequestEmailData struct {
	DetailURL       string
	RequestLabel    string
	ApplicantName   string
	ApplicantNIP    string
	EventName       string
	OfficeName      string
	EventDatesLabel string
	MemberCount     int
	Note            string
}

// CompensationDecisionEmailData ...
type CompensationDecisionEmailData struct {
	DetailURL       string
	RequestLabel    string
	ApplicantName   string
	ApplicantNIP    string
	EventName       string
	OfficeName      string
	EventDatesLabel string
	MemberCount     int
	StatusLabel     string
	DecidedBy       string
	DecidedAt       string
	Note            string
	ApproverNote    string
}

// SendCompensationRequestNotification ...
func (m MailerModel) SendCompensationRequestNotification(subject string, to []string, cc []string, data CompensationRequestEmailData) error {
	html, err := renderTemplate("compensation_request", data)
	if err != nil {
		return err
	}
	return sendHTMLMail(subject, to, cc, html)
}

// SendCompensationDecisionNotification ...
func (m MailerModel) SendCompensationDecisionNotification(subject string, to []string, cc []string, data CompensationDecisionEmailData) error {
	html, err := renderTemplate("compensation_decision", data)
	if err != nil {
		return err
	}
	return sendHTMLMail(subject, to, cc, html)
}

// SendCompensationRequestNotificationAsync ...
func (m MailerModel) SendCompensationRequestNotificationAsync(subject string, to []string, cc []string, data CompensationRequestEmailData) {
	go func() {
		if err := m.SendCompensationRequestNotification(subject, to, cc, data); err != nil {
			log.Printf("failed to send compensation request notification email: %v", err)
		}
	}()
}

// SendCompensationDecisionNotificationAsync ...
func (m MailerModel) SendCompensationDecisionNotificationAsync(subject string, to []string, cc []string, data CompensationDecisionEmailData) {
	go func() {
		if err := m.SendCompensationDecisionNotification(subject, to, cc, data); err != nil {
			log.Printf("failed to send compensation decision notification email: %v", err)
		}
	}()
}
