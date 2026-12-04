package models

import (
	"context"
	"database/sql"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	mailermodels "example.com/jkerp/erp/backend/internal/mailer/models"
)

// CompensationMailData ...
type CompensationMailData struct {
	EventID          uuid.UUID
	Status           string
	EventName        string
	EventDescription string
	OfficeName       string
	MemberCount      int
	Applicant        AttendanceMailUser
	Owner            AttendanceMailUser
	HR               AttendanceMailUser
	OwnerDecidedAt   *time.Time
	HRDecidedAt      *time.Time
	MinEventDate     *time.Time
	MaxEventDate     *time.Time
}

// loadCompensationMailData ...
func loadCompensationMailData(ctx context.Context, eventID uuid.UUID) (CompensationMailData, error) {
	var res CompensationMailData
	res.EventID = eventID

	var applicantID uuid.UUID
	var ownerID sql.NullString
	var hrID sql.NullString
	var ownerDecidedAt sql.NullTime
	var hrDecidedAt sql.NullTime
	var minEventDate sql.NullTime
	var maxEventDate sql.NullTime

	q := `
SELECT
	e.id,
	e.status::text,
	COALESCE(e.name, '') AS event_name,
	COALESCE(e.description, '') AS event_description,
	COALESCE(o.name, '') AS office_name,
	e.submitted_by_id,
	COALESCE(e.owner_id::text, ''),
	COALESCE(e.hr_id::text, ''),
	COALESCE((
		SELECT COUNT(1)
		FROM sc_attendance.compensation_event_members mem
		WHERE mem.event_id = e.id
	), 0) AS member_count,
	e.owner_decided_at,
	e.hr_decided_at,
	(
		SELECT MIN(ed.event_date)
		FROM sc_attendance.compensation_event_dates ed
		WHERE ed.event_id = e.id
	) AS min_event_date,
	(
		SELECT MAX(ed.event_date)
		FROM sc_attendance.compensation_event_dates ed
		WHERE ed.event_id = e.id
	) AS max_event_date
FROM sc_attendance.compensation_events e
LEFT JOIN sc_company.offices o ON o.id = e.office_id
WHERE e.id = $1
LIMIT 1
`
	err := db.GetDB().Db.QueryRowContext(ctx, q, eventID).Scan(
		&res.EventID,
		&res.Status,
		&res.EventName,
		&res.EventDescription,
		&res.OfficeName,
		&applicantID,
		&ownerID,
		&hrID,
		&res.MemberCount,
		&ownerDecidedAt,
		&hrDecidedAt,
		&minEventDate,
		&maxEventDate,
	)
	if err != nil {
		return res, err
	}

	applicant, err := loadAttendanceMailUser(ctx, applicantID)
	if err != nil {
		return res, err
	}
	res.Applicant = applicant

	if strings.TrimSpace(ownerID.String) != "" {
		if id, err := uuid.Parse(ownerID.String); err == nil {
			u, err := loadAttendanceMailUser(ctx, id)
			if err == nil {
				res.Owner = u
			}
		}
	}

	if strings.TrimSpace(hrID.String) != "" {
		if id, err := uuid.Parse(hrID.String); err == nil {
			u, err := loadAttendanceMailUser(ctx, id)
			if err == nil {
				res.HR = u
			}
		}
	}

	if ownerDecidedAt.Valid {
		t := ownerDecidedAt.Time
		res.OwnerDecidedAt = &t
	}
	if hrDecidedAt.Valid {
		t := hrDecidedAt.Time
		res.HRDecidedAt = &t
	}
	if minEventDate.Valid {
		t := minEventDate.Time
		res.MinEventDate = &t
	}
	if maxEventDate.Valid {
		t := maxEventDate.Time
		res.MaxEventDate = &t
	}

	return res, nil
}

// compensationEventDatesLabel ...
func compensationEventDatesLabel(data CompensationMailData) string {
	if data.MinEventDate == nil || data.MaxEventDate == nil {
		return "-"
	}

	minDate := data.MinEventDate.In(permitJakartaLoc()).Format("2006-01-02")
	maxDate := data.MaxEventDate.In(permitJakartaLoc()).Format("2006-01-02")

	if minDate == maxDate {
		return minDate
	}

	return minDate + " s/d " + maxDate
}

// compensationDecisionStatusLabel ...
func compensationDecisionStatusLabel(status string) string {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "PENDING_HR":
		return "Diteruskan ke HR"
	case "APPROVED":
		return "Disetujui"
	case "OWNER_REJECTED":
		return "Ditolak Owner"
	case "HR_REJECTED":
		return "Ditolak HR"
	default:
		return strings.TrimSpace(status)
	}
}

// compensationDecisionActorName ...
func compensationDecisionActorName(data CompensationMailData, status string) string {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "PENDING_HR", "OWNER_REJECTED":
		return attendanceUserFullName(data.Owner)
	case "APPROVED", "HR_REJECTED":
		return attendanceUserFullName(data.HR)
	default:
		return ""
	}
}

// compensationDecisionAt ...
func compensationDecisionAt(data CompensationMailData, status string) string {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "PENDING_HR", "OWNER_REJECTED":
		return attendanceDecisionTime(data.OwnerDecidedAt)
	case "APPROVED", "HR_REJECTED":
		return attendanceDecisionTime(data.HRDecidedAt)
	default:
		return ""
	}
}

// sendCompensationRequestTo ...
func (AttendanceMailer) sendCompensationRequestTo(to string, detailURL string, data CompensationMailData) {
	email := strings.TrimSpace(to)
	if email == "" {
		return
	}

	subject := "[HRIS] Compensation membutuhkan persetujuan Anda"

	payload := mailermodels.CompensationRequestEmailData{
		DetailURL:       detailURL,
		RequestLabel:    "Compensation",
		ApplicantName:   attendanceUserFullName(data.Applicant),
		ApplicantNIP:    data.Applicant.NIP,
		EventName:       data.EventName,
		OfficeName:      data.OfficeName,
		EventDatesLabel: compensationEventDatesLabel(data),
		MemberCount:     data.MemberCount,
		Note:            data.EventDescription,
	}

	var mailer mailermodels.MailerModel
	mailer.SendCompensationRequestNotificationAsync(subject, []string{email}, nil, payload)
}

// sendCompensationDecisionTo ...
func (AttendanceMailer) sendCompensationDecisionTo(to string, detailURL string, data CompensationMailData, status string, approverNote string) {
	email := strings.TrimSpace(to)
	if email == "" {
		return
	}

	statusLabel := compensationDecisionStatusLabel(status)
	subject := "[HRIS] Status Compensation diperbarui menjadi " + statusLabel

	payload := mailermodels.CompensationDecisionEmailData{
		DetailURL:       detailURL,
		RequestLabel:    "Compensation",
		ApplicantName:   attendanceUserFullName(data.Applicant),
		ApplicantNIP:    data.Applicant.NIP,
		EventName:       data.EventName,
		OfficeName:      data.OfficeName,
		EventDatesLabel: compensationEventDatesLabel(data),
		MemberCount:     data.MemberCount,
		StatusLabel:     statusLabel,
		DecidedBy:       compensationDecisionActorName(data, status),
		DecidedAt:       compensationDecisionAt(data, status),
		Note:            data.EventDescription,
		ApproverNote:    strings.TrimSpace(approverNote),
	}

	var mailer mailermodels.MailerModel
	mailer.SendCompensationDecisionNotificationAsync(subject, []string{email}, nil, payload)
}

// SendCompensationRequestMail ...
func (m AttendanceMailer) SendCompensationRequestMail(ctx context.Context, eventID uuid.UUID) {
	data, err := loadCompensationMailData(ctx, eventID)
	if err != nil {
		log.Printf("attendance compensation mailer: failed load event %s for request mail: %v", eventID.String(), err)
		return
	}

	urls, err := mailermodels.BuildCompensationDetailURLs(eventID.String())
	if err != nil {
		log.Printf("attendance compensation mailer: failed build detail URL for %s: %v", eventID.String(), err)
		return
	}

	switch strings.ToUpper(strings.TrimSpace(data.Status)) {
	case "PENDING_OWNER":
		if strings.TrimSpace(data.Owner.Email) == "" {
			log.Printf("attendance compensation mailer: owner email empty for event %s", eventID.String())
			return
		}
		m.sendCompensationRequestTo(data.Owner.Email, urls.OwnerURL, data)
	case "PENDING_HR":
		if strings.TrimSpace(data.HR.Email) == "" {
			log.Printf("attendance compensation mailer: hr email empty for event %s", eventID.String())
			return
		}
		m.sendCompensationRequestTo(data.HR.Email, urls.HRURL, data)
	}
}

// SendCompensationDecisionMailToEmployee ...
func (m AttendanceMailer) SendCompensationDecisionMailToEmployee(ctx context.Context, eventID uuid.UUID, status string, approverNote string) {
	data, err := loadCompensationMailData(ctx, eventID)
	if err != nil {
		log.Printf("attendance compensation mailer: failed load event %s for employee decision mail: %v", eventID.String(), err)
		return
	}

	email := strings.TrimSpace(data.Applicant.Email)
	if email == "" {
		log.Printf("attendance compensation mailer: applicant email empty for event %s", eventID.String())
		return
	}

	urls, err := mailermodels.BuildCompensationDetailURLs(eventID.String())
	if err != nil {
		log.Printf("attendance compensation mailer: failed build detail URL for %s: %v", eventID.String(), err)
		return
	}

	m.sendCompensationDecisionTo(email, urls.EmployeeURL, data, status, approverNote)
}

// SendCompensationDecisionMailToOwner ...
func (m AttendanceMailer) SendCompensationDecisionMailToOwner(ctx context.Context, eventID uuid.UUID, status string, approverNote string) {
	data, err := loadCompensationMailData(ctx, eventID)
	if err != nil {
		log.Printf("attendance compensation mailer: failed load event %s for owner decision mail: %v", eventID.String(), err)
		return
	}

	email := strings.TrimSpace(data.Owner.Email)
	if email == "" {
		log.Printf("attendance compensation mailer: owner email empty for event %s", eventID.String())
		return
	}

	urls, err := mailermodels.BuildCompensationDetailURLs(eventID.String())
	if err != nil {
		log.Printf("attendance compensation mailer: failed build detail URL for %s: %v", eventID.String(), err)
		return
	}

	m.sendCompensationDecisionTo(email, urls.OwnerURL, data, status, approverNote)
}
