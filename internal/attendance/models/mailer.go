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

// AttendanceMailUser ...
type AttendanceMailUser struct {
	ID        uuid.UUID
	NIP       string
	FirstName string
	LastName  string
	Email     string
}

// AttendanceMailApproval ...
type AttendanceMailApproval struct {
	ApproverID uuid.UUID
	Level      string
	Status     string
	StepOrder  int
	DecidedAt  *time.Time
	User       AttendanceMailUser
}

// AttendanceMailRequest ...
type AttendanceMailRequest struct {
	ID           uuid.UUID
	Kind         string
	RequestLabel string
	TypeLabel    string
	Note         string
	Status       string
	Requester    AttendanceMailUser
	Approvals    []AttendanceMailApproval
}

// AttendanceMailer ...
type AttendanceMailer struct{}

var attendanceMailer *AttendanceMailer

// GetAttendanceMailer ...
func GetAttendanceMailer() *AttendanceMailer {
	if attendanceMailer == nil {
		attendanceMailer = &AttendanceMailer{}
	}
	return attendanceMailer
}

func attendanceRequestLabel(kind string) string {
	switch strings.ToUpper(strings.TrimSpace(kind)) {
	case "PERMIT":
		return "Izin"
	case "LEAVE":
		return "Cuti"
	case "BUSINESS_TRIP":
		return "Dinas"
	default:
		return "Pengajuan"
	}
}

func attendanceUserFullName(u AttendanceMailUser) string {
	first := strings.TrimSpace(u.FirstName)
	last := strings.TrimSpace(u.LastName)

	if first != "" && last != "" {
		return strings.TrimSpace(first + " " + last)
	}
	if first != "" {
		return first
	}
	if last != "" {
		return last
	}
	return ""
}

func attendanceDecisionTime(t *time.Time) string {
	if t == nil {
		return ""
	}

	loc := permitJakartaLoc()

	y, m, d := t.Date()
	hh, mm, ss := t.Clock()

	tt := time.Date(y, m, d, hh, mm, ss, t.Nanosecond(), loc)

	return tt.Format("2006-01-02 15:04 WIB")
}

func loadAttendanceMailUser(ctx context.Context, userID uuid.UUID) (AttendanceMailUser, error) {
	var u AttendanceMailUser
	q := `
	SELECT u.id,
				u.nip,
				u.first_name,
				COALESCE(u.last_name, '') AS last_name,
				COALESCE(c.primary_mail, '') AS email
	FROM sc_user.users u
	LEFT JOIN sc_user.contacts c ON c.user_id = u.id
	WHERE u.id = $1
	LIMIT 1
	`
	err := db.GetDB().Db.QueryRowContext(ctx, q, userID).Scan(
		&u.ID,
		&u.NIP,
		&u.FirstName,
		&u.LastName,
		&u.Email,
	)
	return u, err
}

func loadAttendanceMailRequest(ctx context.Context, requestID uuid.UUID) (AttendanceMailRequest, error) {
	var res AttendanceMailRequest
	res.ID = requestID

	var kind, note, status, typeName string
	var requesterID uuid.UUID

	qReq := `
SELECT r.kind,
       r.requester_id,
       r.note,
       r.status,
       t.name
FROM sc_attendance.requests r
JOIN sc_attendance.request_types t ON t.id = r.type_id
WHERE r.id = $1
LIMIT 1
`
	if err := db.GetDB().Db.QueryRowContext(ctx, qReq, requestID).Scan(
		&kind,
		&requesterID,
		&note,
		&status,
		&typeName,
	); err != nil {
		return res, err
	}

	res.Kind = kind
	res.RequestLabel = attendanceRequestLabel(kind)
	res.TypeLabel = typeName
	res.Note = note
	res.Status = status

	requester, err := loadAttendanceMailUser(ctx, requesterID)
	if err != nil {
		return res, err
	}
	res.Requester = requester

	qAp := `
SELECT ra.approver_id,
       ra.approver_level,
       ra.status,
       ra.step_order,
       ra.decided_at
FROM sc_attendance.request_approvals ra
WHERE ra.request_id = $1
ORDER BY ra.step_order
`
	rows, err := db.GetDB().Db.QueryContext(ctx, qAp, requestID)
	if err != nil {
		return res, err
	}

	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var ap AttendanceMailApproval
		var decidedAt sql.NullTime

		if err := rows.Scan(
			&ap.ApproverID,
			&ap.Level,
			&ap.Status,
			&ap.StepOrder,
			&decidedAt,
		); err != nil {
			return res, err
		}

		if decidedAt.Valid {
			t := decidedAt.Time
			ap.DecidedAt = &t
		}

		u, err := loadAttendanceMailUser(ctx, ap.ApproverID)
		if err != nil {
			return res, err
		}
		ap.User = u

		res.Approvals = append(res.Approvals, ap)
	}

	return res, nil
}

func attendanceStatusLabel(status string) string {
	s := strings.ToUpper(strings.TrimSpace(status))
	switch s {
	case "APPROVED":
		return "Disetujui"
	case "REJECTED":
		return "Ditolak"
	default:
		return s
	}
}

func attendanceNextPendingApproval(req AttendanceMailRequest) *AttendanceMailApproval {
	for i := range req.Approvals {
		if strings.EqualFold(strings.TrimSpace(req.Approvals[i].Status), "PENDING") {
			return &req.Approvals[i]
		}
	}
	return nil
}

// SendRequestMail ...
func (AttendanceMailer) SendRequestMail(ctx context.Context, requestID uuid.UUID) {
	req, err := loadAttendanceMailRequest(ctx, requestID)
	if err != nil {
		log.Printf("attendance mailer: failed load request %s for request mail: %v", requestID.String(), err)
		return
	}

	if len(req.Approvals) == 0 {
		return
	}

	target := attendanceNextPendingApproval(req)
	if target == nil {
		return
	}

	email := strings.TrimSpace(target.User.Email)
	if email == "" {
		return
	}

	detailURL, err := mailermodels.BuildDetailURL(req.Kind, req.ID.String())
	if err != nil {
		log.Printf("attendance mailer: failed build detail URL for %s: %v", req.ID.String(), err)
		return
	}

	applicantName := attendanceUserFullName(req.Requester)

	data := mailermodels.RequestEmailData{
		DetailURL:     detailURL,
		RequestLabel:  req.RequestLabel,
		TypeLabel:     req.TypeLabel,
		ApplicantName: applicantName,
		ApplicantNIP:  req.Requester.NIP,
		Note:          req.Note,
	}

	subject := "[HRIS] " + req.RequestLabel + " membutuhkan persetujuan Anda"

	to := []string{email}
	cc := []string{}

	var mailer mailermodels.MailerModel
	mailer.SendRequestNotificationAsync(subject, to, cc, data)
}

// SendDecisionMail ...
func (AttendanceMailer) SendDecisionMail(ctx context.Context, requestID, actorID uuid.UUID, status, approverNote string) {
	req, err := loadAttendanceMailRequest(ctx, requestID)
	if err != nil {
		log.Printf("attendance mailer: failed load request %s for decision mail: %v", requestID.String(), err)
		return
	}

	applicantEmail := strings.TrimSpace(req.Requester.Email)
	if applicantEmail == "" {
		return
	}

	var actorAp *AttendanceMailApproval
	for i := range req.Approvals {
		if req.Approvals[i].ApproverID == actorID {
			actorAp = &req.Approvals[i]
			break
		}
	}
	if actorAp == nil {
		return
	}

	detailURL, err := mailermodels.BuildDetailURL(req.Kind, req.ID.String())
	if err != nil {
		log.Printf("attendance mailer: failed build detail URL for %s: %v", req.ID.String(), err)
		return
	}

	applicantName := attendanceUserFullName(req.Requester)
	approverName := attendanceUserFullName(actorAp.User)
	decidedAtStr := attendanceDecisionTime(actorAp.DecidedAt)
	statusLabel := attendanceStatusLabel(status)

	data := mailermodels.DecisionEmailData{
		DetailURL:     detailURL,
		RequestLabel:  req.RequestLabel,
		TypeLabel:     req.TypeLabel,
		ApplicantName: applicantName,
		ApplicantNIP:  req.Requester.NIP,
		StatusLabel:   statusLabel,
		DecidedBy:     approverName,
		DecidedAt:     decidedAtStr,
		Note:          req.Note,
		ApproverNote:  strings.TrimSpace(approverNote),
	}

	subject := "[HRIS] Status " + req.RequestLabel + " diperbarui menjadi " + statusLabel

	to := []string{applicantEmail}
	cc := []string{}

	if len(req.Approvals) > 1 && strings.EqualFold(strings.TrimSpace(actorAp.Level), "HR") {
		first := req.Approvals[0]
		firstEmail := strings.TrimSpace(first.User.Email)
		if firstEmail != "" && first.ApproverID != req.Requester.ID {
			cc = append(cc, firstEmail)
		}
	}

	var mailer mailermodels.MailerModel
	mailer.SendDecisionNotificationAsync(subject, to, cc, data)

	if strings.EqualFold(strings.TrimSpace(status), "APPROVED") {
		next := attendanceNextPendingApproval(req)
		if next != nil {
			GetAttendanceMailer().SendRequestMail(ctx, requestID)
		}
	}
}
