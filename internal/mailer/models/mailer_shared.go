package models

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/uuid"
	gomail "gopkg.in/gomail.v2"
)

// MailerModel ...
type MailerModel struct{}

// smtpConfig ...
type smtpConfig struct {
	Host     string
	Port     int
	User     string
	Pass     string
	From     string
	FromName string
}

// CompensationDetailURLs ...
type CompensationDetailURLs struct {
	EmployeeURL string
	OwnerURL    string
	HRURL       string
}

// EncodeID ...
func EncodeID(id string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strings.TrimSpace(id)))
}

// SendTest ...
func (m MailerModel) SendTest(templateType string, subject string, to []string, cc []string) error {
	html, err := renderTemplate(templateType, map[string]any{})
	if err != nil {
		return err
	}
	return sendHTMLMail(subject, to, cc, html)
}

// readSMTPConfig ...
func readSMTPConfig() (smtpConfig, error) {
	host := strings.TrimSpace(os.Getenv("SMTP_HOST"))
	portRaw := strings.TrimSpace(os.Getenv("SMTP_PORT"))
	user := strings.TrimSpace(os.Getenv("SMTP_USER"))
	pass := os.Getenv("SMTP_PASS")
	fromName := strings.TrimSpace(os.Getenv("SMTP_FROM_NAME"))
	from := strings.TrimSpace(os.Getenv("SMTP_FROM"))

	if host == "" {
		return smtpConfig{}, fmt.Errorf("SMTP_HOST is required")
	}
	// Allow local Mailpit/SMTP relays (127.0.0.1 / localhost / mailpit) without SMTP_USER auth
	isLocalRelay := host == "127.0.0.1" || host == "localhost" || host == "mailpit"
	if user == "" && !isLocalRelay {
		return smtpConfig{}, fmt.Errorf("SMTP_USER is required")
	}
	if fromName == "" {
		fromName = "Bielsoft ERP"
	}
	if from == "" {
		if user != "" {
			from = user
		} else {
			from = "noreply@bielsoft.local"
		}
	}

	port := 587
	if portRaw != "" {
		if p, err := strconv.Atoi(portRaw); err == nil && p > 0 {
			port = p
		}
	}

	return smtpConfig{
		Host:     host,
		Port:     port,
		User:     user,
		Pass:     pass,
		From:     from,
		FromName: fromName,
	}, nil
}

// renderTemplate ...
func renderTemplate(templateType string, data any) (string, error) {
	name := fmt.Sprintf("%s.html", strings.TrimSpace(templateType))
	if name == ".html" {
		return "", fmt.Errorf("invalid template type")
	}

	fp := filepath.Join("internal", "mailer", "templates", name)
	if _, err := os.Stat(fp); err != nil {
		return "", fmt.Errorf("template not found: %s", fp)
	}

	tpl, err := template.New(name).ParseFiles(fp)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// sendHTMLMail ...
func sendHTMLMail(subject string, to []string, cc []string, html string) error {
	cfg, err := readSMTPConfig()
	if err != nil {
		return err
	}

	msg := gomail.NewMessage()
	msg.SetAddressHeader("From", cfg.From, cfg.FromName)
	msg.SetHeader("To", to...)
	if len(cc) > 0 {
		msg.SetHeader("Cc", cc...)
	}
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", html)

	d := gomail.NewDialer(cfg.Host, cfg.Port, cfg.User, cfg.Pass)
	d.TLSConfig = &tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12}
	if cfg.Port == 465 {
		d.SSL = true
	}

	return d.DialAndSend(msg)
}

// BuildDetailURL ...
func BuildDetailURL(kind string, submissionID string) (string, error) {
	base := strings.TrimSpace(os.Getenv("NOTIF_URL_FE"))
	if base == "" {
		base = "http://localhost:3000"
	}
	base = strings.TrimRight(base, "/")

	rawID := strings.TrimSpace(submissionID)
	if rawID == "" {
		return "", fmt.Errorf("submission_id is required")
	}
	if _, err := uuid.Parse(rawID); err != nil {
		return "", fmt.Errorf("invalid submission_id: %w", err)
	}

	encodedID := EncodeID(rawID)
	kindUpper := strings.ToUpper(strings.TrimSpace(kind))

	switch kindUpper {
	case "PERMIT":
		return base + "/absensi/izin/" + encodedID, nil
	case "LEAVE":
		return base + "/absensi/cuti/" + encodedID, nil
	case "BUSINESS_TRIP":
		return base + "/dinas/pengajuan/" + encodedID, nil
	default:
		return "", fmt.Errorf("unsupported kind: %s", kind)
	}
}

// BuildCompensationDetailURLs ...
func BuildCompensationDetailURLs(submissionID string) (CompensationDetailURLs, error) {
	base := strings.TrimSpace(os.Getenv("NOTIF_URL_FE"))
	if base == "" {
		base = "http://localhost:3000"
	}
	base = strings.TrimRight(base, "/")

	rawID := strings.TrimSpace(submissionID)
	if rawID == "" {
		return CompensationDetailURLs{}, fmt.Errorf("submission_id is required")
	}
	if _, err := uuid.Parse(rawID); err != nil {
		return CompensationDetailURLs{}, fmt.Errorf("invalid submission_id: %w", err)
	}

	encodedID := EncodeID(rawID)

	defaultURL := base + "/absensi/compensation/" + encodedID

	employeeURL := strings.TrimSpace(os.Getenv("NOTIF_URL_FE_COMPENSATION_EMPLOYEE"))
	ownerURL := strings.TrimSpace(os.Getenv("NOTIF_URL_FE_COMPENSATION_OWNER"))
	hrURL := strings.TrimSpace(os.Getenv("NOTIF_URL_FE_COMPENSATION_HR"))

	if employeeURL == "" {
		employeeURL = defaultURL
	}
	if ownerURL == "" {
		ownerURL = defaultURL
	}
	if hrURL == "" {
		hrURL = defaultURL
	}

	return CompensationDetailURLs{
		EmployeeURL: employeeURL,
		OwnerURL:    ownerURL,
		HRURL:       hrURL,
	}, nil
}
