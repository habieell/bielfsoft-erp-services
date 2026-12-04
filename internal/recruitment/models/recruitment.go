package models

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"example.com/jkerp/erp/backend/db"
)

var (
	ErrNotFound            = errors.New("not_found")
	ErrDuplicateApply      = errors.New("duplicate_application")
	ErrJobClosed           = errors.New("job_not_open")
	ErrInvalidStage        = errors.New("invalid_stage")
	ErrValidation          = errors.New("validation_error")
	ErrChannelNotConnected = errors.New("channel_credentials_required")
)

type JobPosting struct {
	ID             uuid.UUID               `json:"id"`
	Slug           string                  `json:"slug"`
	Title          string                  `json:"title"`
	DepartmentName string                  `json:"department_name"`
	Location       string                  `json:"location"`
	EmploymentType string                  `json:"employment_type"`
	WorkMode       string                  `json:"work_mode"`
	SalaryMin      int64                   `json:"salary_min"`
	SalaryMax      int64                   `json:"salary_max"`
	Description    string                  `json:"description"`
	Requirements   string                  `json:"requirements"`
	Status         string                  `json:"status"`
	PublishedAt    *time.Time              `json:"published_at,omitempty"`
	Channels       []JobChannelPublication `json:"channels,omitempty"`
	ApplicantCount int                     `json:"applicant_count"`
	CreatedAt      time.Time               `json:"created_at"`
	UpdatedAt      time.Time               `json:"updated_at"`
}

type JobChannelPublication struct {
	ID            uuid.UUID  `json:"id"`
	JobID         uuid.UUID  `json:"job_id"`
	Channel       string     `json:"channel"`
	ExternalJobID *string    `json:"external_job_id,omitempty"`
	Status        string     `json:"status"`
	LastSyncedAt  *time.Time `json:"last_synced_at,omitempty"`
	LastError     *string    `json:"last_error,omitempty"`
}

type ApplicationView struct {
	ID                    uuid.UUID  `json:"id"`
	JobID                 uuid.UUID  `json:"job_id"`
	JobTitle              string     `json:"job_title"`
	JobSlug               string     `json:"job_slug"`
	CandidateID           uuid.UUID  `json:"candidate_id"`
	CandidateName         string     `json:"candidate_name"`
	CandidateEmail        string     `json:"candidate_email"`
	CandidatePhone        string     `json:"candidate_phone"`
	LinkedinURL           string     `json:"linkedin_url"`
	PortfolioURL          string     `json:"portfolio_url"`
	SourceChannel         string     `json:"source_channel"`
	ExternalApplicationID *string    `json:"external_application_id,omitempty"`
	Stage                 string     `json:"stage"`
	CVURL                 string     `json:"cv_url"`
	CVFilename            string     `json:"cv_filename"`
	CoverLetter           string     `json:"cover_letter"`
	Notes                 string     `json:"notes"`
	HiredUserID           *uuid.UUID `json:"hired_user_id,omitempty"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

// JobChannelAdapter decouples job board integrations (Career Portal, Glints, JobStreet/SEEK, future boards)
// from the core recruiter workflow.
type JobChannelAdapter interface {
	ChannelCode() string
	SupportsAutoPublish() bool
	Publish(ctx context.Context, job JobPosting) (externalID string, err error)
}

type CareerPortalAdapter struct{}

func (CareerPortalAdapter) ChannelCode() string       { return "CAREER_PORTAL" }
func (CareerPortalAdapter) SupportsAutoPublish() bool { return true }
func (CareerPortalAdapter) Publish(_ context.Context, job JobPosting) (string, error) {
	return "portal:" + job.Slug, nil
}

type JobStreetSEEKAdapter struct {
	PartnerToken string
}

func (JobStreetSEEKAdapter) ChannelCode() string       { return "JOBSTREET_SEEK" }
func (JobStreetSEEKAdapter) SupportsAutoPublish() bool { return true }
func (a JobStreetSEEKAdapter) Publish(_ context.Context, _ JobPosting) (string, error) {
	if strings.TrimSpace(a.PartnerToken) == "" {
		return "", ErrChannelNotConnected
	}
	return "", fmt.Errorf("seek_partner_api_sandbox_pending")
}

type GlintsCSVAdapter struct{}

func (GlintsCSVAdapter) ChannelCode() string       { return "GLINTS" }
func (GlintsCSVAdapter) SupportsAutoPublish() bool { return false }
func (GlintsCSVAdapter) Publish(_ context.Context, _ JobPosting) (string, error) {
	return "", fmt.Errorf("glints_manual_or_csv_channel")
}

type RecruitmentModel struct {
	sqlDB *sql.DB
}

func NewRecruitmentModel(customDB ...*sql.DB) *RecruitmentModel {
	var conn *sql.DB
	if len(customDB) > 0 && customDB[0] != nil {
		conn = customDB[0]
	}
	return &RecruitmentModel{sqlDB: conn}
}

func (m *RecruitmentModel) dbConn() *sql.DB {
	if m.sqlDB != nil {
		return m.sqlDB
	}
	return db.GetDB().Db
}

var slugCleanRe = regexp.MustCompile(`[^a-z0-9]+`)

func makeSlug(title string) string {
	base := strings.ToLower(strings.TrimSpace(title))
	base = slugCleanRe.ReplaceAllString(base, "-")
	base = strings.Trim(base, "-")
	if base == "" {
		base = "job"
	}
	return fmt.Sprintf("%s-%s", base, uuid.NewString()[:6])
}

type CreateJobInput struct {
	Title          string `json:"title" binding:"required,min=3,max=200"`
	DepartmentName string `json:"department_name"`
	Location       string `json:"location"`
	EmploymentType string `json:"employment_type"`
	WorkMode       string `json:"work_mode"`
	SalaryMin      int64  `json:"salary_min"`
	SalaryMax      int64  `json:"salary_max"`
	Description    string `json:"description"`
	Requirements   string `json:"requirements"`
	PublishNow     bool   `json:"publish_now"`
}

func (m *RecruitmentModel) CreateJob(ctx context.Context, in CreateJobInput, actorID uuid.UUID) (JobPosting, error) {
	if strings.TrimSpace(in.Title) == "" {
		return JobPosting{}, ErrValidation
	}
	empType := strings.ToUpper(strings.TrimSpace(in.EmploymentType))
	if empType == "" {
		empType = "FULL_TIME"
	}
	workMode := strings.ToUpper(strings.TrimSpace(in.WorkMode))
	if workMode == "" {
		workMode = "HYBRID"
	}
	status := "DRAFT"
	var pubAt *time.Time
	portalStatus := "UNPUBLISHED"
	if in.PublishNow {
		status = "PUBLISHED"
		now := time.Now().UTC()
		pubAt = &now
		portalStatus = "PUBLISHED"
	}

	tx, err := m.dbConn().BeginTx(ctx, nil)
	if err != nil {
		return JobPosting{}, err
	}
	defer func() { _ = tx.Rollback() }()

	slug := makeSlug(in.Title)
	var job JobPosting
	err = tx.QueryRowContext(ctx, `
		INSERT INTO sc_recruitment.job_postings
			(slug, title, department_name, location, employment_type, work_mode, salary_min, salary_max, description, requirements, status, published_at, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, slug, title, department_name, location, employment_type, work_mode, salary_min, salary_max, description, requirements, status, published_at, created_at, updated_at
	`, slug, strings.TrimSpace(in.Title), strings.TrimSpace(in.DepartmentName), strings.TrimSpace(in.Location),
		empType, workMode, in.SalaryMin, in.SalaryMax, strings.TrimSpace(in.Description), strings.TrimSpace(in.Requirements),
		status, pubAt, actorID).Scan(
		&job.ID, &job.Slug, &job.Title, &job.DepartmentName, &job.Location, &job.EmploymentType,
		&job.WorkMode, &job.SalaryMin, &job.SalaryMax, &job.Description, &job.Requirements,
		&job.Status, &job.PublishedAt, &job.CreatedAt, &job.UpdatedAt,
	)
	if err != nil {
		return JobPosting{}, err
	}

	// Initialize per-channel publication status for Career Portal, Glints, and JobStreet/SEEK
	channels := []struct {
		code   string
		status string
		extID  *string
		errMsg *string
	}{
		{"CAREER_PORTAL", portalStatus, strPtr("portal:" + job.Slug), nil},
		{"GLINTS", "PENDING", nil, strPtr("Gunakan impor CSV resmi Glints atau publikasikan manual di akun Glints")},
		{"JOBSTREET_SEEK", "PENDING", nil, strPtr("Menunggu kredensial API SEEK Partner resmi")},
	}
	for _, ch := range channels {
		var syncedAt *time.Time
		if ch.status == "PUBLISHED" {
			now := time.Now().UTC()
			syncedAt = &now
		}
		var pub JobChannelPublication
		err = tx.QueryRowContext(ctx, `
			INSERT INTO sc_recruitment.job_channel_publications (job_id, channel, external_job_id, status, last_synced_at, last_error)
			VALUES ($1,$2,$3,$4,$5,$6)
			RETURNING id, job_id, channel, external_job_id, status, last_synced_at, last_error
		`, job.ID, ch.code, ch.extID, ch.status, syncedAt, ch.errMsg).Scan(
			&pub.ID, &pub.JobID, &pub.Channel, &pub.ExternalJobID, &pub.Status, &pub.LastSyncedAt, &pub.LastError,
		)
		if err != nil {
			return JobPosting{}, err
		}
		job.Channels = append(job.Channels, pub)
	}

	if err := tx.Commit(); err != nil {
		return JobPosting{}, err
	}
	return job, nil
}

func (m *RecruitmentModel) ListJobs(ctx context.Context, publicOnly bool) ([]JobPosting, error) {
	where := ""
	if publicOnly {
		where = "WHERE jp.status = 'PUBLISHED'"
	}
	rows, err := m.dbConn().QueryContext(ctx, fmt.Sprintf(`
		SELECT jp.id, jp.slug, jp.title, jp.department_name, jp.location, jp.employment_type,
		       jp.work_mode, jp.salary_min, jp.salary_max, jp.description, jp.requirements,
		       jp.status, jp.published_at, jp.created_at, jp.updated_at,
		       (SELECT COUNT(*) FROM sc_recruitment.applications a WHERE a.job_id = jp.id) AS applicant_count
		FROM sc_recruitment.job_postings jp
		%s
		ORDER BY jp.created_at DESC
	`, where))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var list []JobPosting
	for rows.Next() {
		var j JobPosting
		if err := rows.Scan(
			&j.ID, &j.Slug, &j.Title, &j.DepartmentName, &j.Location, &j.EmploymentType,
			&j.WorkMode, &j.SalaryMin, &j.SalaryMax, &j.Description, &j.Requirements,
			&j.Status, &j.PublishedAt, &j.CreatedAt, &j.UpdatedAt, &j.ApplicantCount,
		); err != nil {
			return nil, err
		}
		if !publicOnly {
			chans, _ := m.getJobChannels(ctx, j.ID)
			j.Channels = chans
		}
		list = append(list, j)
	}
	return list, rows.Err()
}

func (m *RecruitmentModel) getJobChannels(ctx context.Context, jobID uuid.UUID) ([]JobChannelPublication, error) {
	rows, err := m.dbConn().QueryContext(ctx, `
		SELECT id, job_id, channel, external_job_id, status, last_synced_at, last_error
		FROM sc_recruitment.job_channel_publications
		WHERE job_id = $1
		ORDER BY channel ASC
	`, jobID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []JobChannelPublication
	for rows.Next() {
		var c JobChannelPublication
		if err := rows.Scan(&c.ID, &c.JobID, &c.Channel, &c.ExternalJobID, &c.Status, &c.LastSyncedAt, &c.LastError); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (m *RecruitmentModel) UpdateJobStatus(ctx context.Context, jobID uuid.UUID, status string) (JobPosting, error) {
	status = strings.ToUpper(strings.TrimSpace(status))
	if status != "DRAFT" && status != "PUBLISHED" && status != "CLOSED" {
		return JobPosting{}, ErrValidation
	}
	tx, err := m.dbConn().BeginTx(ctx, nil)
	if err != nil {
		return JobPosting{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var j JobPosting
	err = tx.QueryRowContext(ctx, `
		UPDATE sc_recruitment.job_postings
		SET status = $2,
		    published_at = CASE WHEN $2 = 'PUBLISHED' AND published_at IS NULL THEN NOW() ELSE published_at END,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING id, slug, title, department_name, location, employment_type, work_mode, salary_min, salary_max, description, requirements, status, published_at, created_at, updated_at
	`, jobID, status).Scan(
		&j.ID, &j.Slug, &j.Title, &j.DepartmentName, &j.Location, &j.EmploymentType,
		&j.WorkMode, &j.SalaryMin, &j.SalaryMax, &j.Description, &j.Requirements,
		&j.Status, &j.PublishedAt, &j.CreatedAt, &j.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return JobPosting{}, ErrNotFound
		}
		return JobPosting{}, err
	}

	portalStatus := "UNPUBLISHED"
	if status == "PUBLISHED" {
		portalStatus = "PUBLISHED"
	}
	_, _ = tx.ExecContext(ctx, `
		UPDATE sc_recruitment.job_channel_publications
		SET status = $2, last_synced_at = NOW(), last_error = NULL, updated_at = NOW()
		WHERE job_id = $1 AND channel = 'CAREER_PORTAL'
	`, jobID, portalStatus)

	if err := tx.Commit(); err != nil {
		return JobPosting{}, err
	}
	j.Channels, _ = m.getJobChannels(ctx, j.ID)
	return j, nil
}

type ApplyInput struct {
	FullName              string `json:"full_name" binding:"required,min=2,max=180"`
	Email                 string `json:"email" binding:"required,email"`
	Phone                 string `json:"phone"`
	LinkedinURL           string `json:"linkedin_url"`
	PortfolioURL          string `json:"portfolio_url"`
	CVURL                 string `json:"cv_url"`
	CVFilename            string `json:"cv_filename"`
	CoverLetter           string `json:"cover_letter"`
	SourceChannel         string `json:"source_channel"`
	ExternalApplicationID string `json:"external_application_id"`
}

func (m *RecruitmentModel) ApplyBySlug(ctx context.Context, slug string, in ApplyInput) (ApplicationView, error) {
	var jobID uuid.UUID
	var jobStatus string
	err := m.dbConn().QueryRowContext(ctx, `
		SELECT id, status FROM sc_recruitment.job_postings WHERE slug = $1
	`, strings.TrimSpace(slug)).Scan(&jobID, &jobStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ApplicationView{}, ErrNotFound
		}
		return ApplicationView{}, err
	}
	if jobStatus != "PUBLISHED" {
		return ApplicationView{}, ErrJobClosed
	}
	if strings.TrimSpace(in.SourceChannel) == "" {
		in.SourceChannel = "CAREER_PORTAL"
	}
	return m.CreateApplicationForJob(ctx, jobID, in)
}

func (m *RecruitmentModel) CreateApplicationForJob(ctx context.Context, jobID uuid.UUID, in ApplyInput) (ApplicationView, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	name := strings.TrimSpace(in.FullName)
	if email == "" || name == "" {
		return ApplicationView{}, ErrValidation
	}
	source := strings.ToUpper(strings.TrimSpace(in.SourceChannel))
	if source == "" {
		source = "CAREER_PORTAL"
	}

	tx, err := m.dbConn().BeginTx(ctx, nil)
	if err != nil {
		return ApplicationView{}, err
	}
	defer func() { _ = tx.Rollback() }()

	// Upsert candidate by email so the same candidate can apply to multiple jobs cleanly
	var candidateID uuid.UUID
	err = tx.QueryRowContext(ctx, `
		INSERT INTO sc_recruitment.candidates (email, full_name, phone, linkedin_url, portfolio_url)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (email) DO UPDATE
		SET full_name = EXCLUDED.full_name,
		    phone = CASE WHEN EXCLUDED.phone <> '' THEN EXCLUDED.phone ELSE sc_recruitment.candidates.phone END,
		    linkedin_url = CASE WHEN EXCLUDED.linkedin_url <> '' THEN EXCLUDED.linkedin_url ELSE sc_recruitment.candidates.linkedin_url END,
		    portfolio_url = CASE WHEN EXCLUDED.portfolio_url <> '' THEN EXCLUDED.portfolio_url ELSE sc_recruitment.candidates.portfolio_url END,
		    updated_at = NOW()
		RETURNING id
	`, email, name, strings.TrimSpace(in.Phone), strings.TrimSpace(in.LinkedinURL), strings.TrimSpace(in.PortfolioURL)).Scan(&candidateID)
	if err != nil {
		return ApplicationView{}, err
	}

	// Idempotent deduplication per (job_id, candidate_id)
	var existingID uuid.UUID
	if err := tx.QueryRowContext(ctx, `
		SELECT id FROM sc_recruitment.applications WHERE job_id = $1 AND candidate_id = $2
	`, jobID, candidateID).Scan(&existingID); err == nil {
		return ApplicationView{}, ErrDuplicateApply
	}

	var extAppID *string
	if v := strings.TrimSpace(in.ExternalApplicationID); v != "" {
		extAppID = &v
	}

	var appID uuid.UUID
	err = tx.QueryRowContext(ctx, `
		INSERT INTO sc_recruitment.applications
			(job_id, candidate_id, source_channel, external_application_id, stage, cv_url, cv_filename, cover_letter)
		VALUES ($1,$2,$3,$4,'APPLIED',$5,$6,$7)
		RETURNING id
	`, jobID, candidateID, source, extAppID, strings.TrimSpace(in.CVURL), strings.TrimSpace(in.CVFilename), strings.TrimSpace(in.CoverLetter)).Scan(&appID)
	if err != nil {
		return ApplicationView{}, err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO sc_recruitment.application_stage_logs (application_id, from_stage, to_stage, note)
		VALUES ($1, 'NEW', 'APPLIED', $2)
	`, appID, "Submitted via "+source)
	if err != nil {
		return ApplicationView{}, err
	}

	if err := tx.Commit(); err != nil {
		return ApplicationView{}, err
	}
	return m.GetApplicationByID(ctx, appID)
}

type CSVImportRowError struct {
	Row    int    `json:"row"`
	Email  string `json:"email"`
	Reason string `json:"reason"`
}

type CSVImportResult struct {
	Channel           string              `json:"channel"`
	TotalRows         int                 `json:"total_rows"`
	Imported          int                 `json:"imported"`
	DuplicatesSkipped int                 `json:"duplicates_skipped"`
	RowErrors         []CSVImportRowError `json:"row_errors"`
}

// ImportGlintsCSV imports candidate rows from an official Glints CSV export.
// Expected header columns (case-insensitive): full_name (or name), email, phone, cv_url, linkedin_url, external_id
func (m *RecruitmentModel) ImportGlintsCSV(ctx context.Context, jobID uuid.UUID, r io.Reader) (CSVImportResult, error) {
	res := CSVImportResult{Channel: "GLINTS", RowErrors: []CSVImportRowError{}}
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true

	headers, err := cr.Read()
	if err != nil {
		return res, fmt.Errorf("invalid_csv_header: %w", err)
	}
	col := make(map[string]int)
	for i, h := range headers {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	get := func(rec []string, keys ...string) string {
		for _, k := range keys {
			if idx, ok := col[k]; ok && idx < len(rec) {
				return strings.TrimSpace(rec[idx])
			}
		}
		return ""
	}

	rowNum := 1
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		rowNum++
		if err != nil {
			res.RowErrors = append(res.RowErrors, CSVImportRowError{Row: rowNum, Reason: err.Error()})
			continue
		}
		res.TotalRows++

		email := get(rec, "email", "candidate_email")
		name := get(rec, "full_name", "name", "candidate_name")
		if email == "" || !strings.Contains(email, "@") || name == "" {
			res.RowErrors = append(res.RowErrors, CSVImportRowError{Row: rowNum, Email: email, Reason: "full_name and valid email are required"})
			continue
		}

		_, applyErr := m.CreateApplicationForJob(ctx, jobID, ApplyInput{
			FullName:              name,
			Email:                 email,
			Phone:                 get(rec, "phone", "phone_number"),
			CVURL:                 get(rec, "cv_url", "resume_url"),
			CVFilename:            get(rec, "cv_filename"),
			LinkedinURL:           get(rec, "linkedin_url", "linkedin"),
			ExternalApplicationID: get(rec, "external_id", "application_id"),
			SourceChannel:         "GLINTS",
		})
		if errors.Is(applyErr, ErrDuplicateApply) {
			res.DuplicatesSkipped++
			continue
		}
		if applyErr != nil {
			res.RowErrors = append(res.RowErrors, CSVImportRowError{Row: rowNum, Email: email, Reason: applyErr.Error()})
			continue
		}
		res.Imported++
	}

	_, _ = m.dbConn().ExecContext(ctx, `
		UPDATE sc_recruitment.job_channel_publications
		SET status = 'PUBLISHED', last_synced_at = NOW(), last_error = NULL, updated_at = NOW()
		WHERE job_id = $1 AND channel = 'GLINTS'
	`, jobID)

	return res, nil
}

func (m *RecruitmentModel) ListApplications(ctx context.Context, jobID *uuid.UUID, stage string) ([]ApplicationView, error) {
	query := `
		SELECT a.id, a.job_id, j.title, j.slug, a.candidate_id, c.full_name, c.email, c.phone,
		       c.linkedin_url, c.portfolio_url, a.source_channel, a.external_application_id,
		       a.stage, a.cv_url, a.cv_filename, a.cover_letter, a.notes, a.hired_user_id,
		       a.created_at, a.updated_at
		FROM sc_recruitment.applications a
		JOIN sc_recruitment.job_postings j ON j.id = a.job_id
		JOIN sc_recruitment.candidates c ON c.id = a.candidate_id
		WHERE 1=1
	`
	var args []any
	idx := 1
	if jobID != nil && *jobID != uuid.Nil {
		query += fmt.Sprintf(" AND a.job_id = $%d", idx)
		args = append(args, *jobID)
		idx++
	}
	if s := strings.ToUpper(strings.TrimSpace(stage)); s != "" {
		query += fmt.Sprintf(" AND a.stage = $%d", idx)
		args = append(args, s)
	}
	query += " ORDER BY a.created_at DESC"

	rows, err := m.dbConn().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []ApplicationView
	for rows.Next() {
		var v ApplicationView
		if err := rows.Scan(
			&v.ID, &v.JobID, &v.JobTitle, &v.JobSlug, &v.CandidateID, &v.CandidateName, &v.CandidateEmail, &v.CandidatePhone,
			&v.LinkedinURL, &v.PortfolioURL, &v.SourceChannel, &v.ExternalApplicationID,
			&v.Stage, &v.CVURL, &v.CVFilename, &v.CoverLetter, &v.Notes, &v.HiredUserID,
			&v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (m *RecruitmentModel) GetApplicationByID(ctx context.Context, appID uuid.UUID) (ApplicationView, error) {
	var v ApplicationView
	err := m.dbConn().QueryRowContext(ctx, `
		SELECT a.id, a.job_id, j.title, j.slug, a.candidate_id, c.full_name, c.email, c.phone,
		       c.linkedin_url, c.portfolio_url, a.source_channel, a.external_application_id,
		       a.stage, a.cv_url, a.cv_filename, a.cover_letter, a.notes, a.hired_user_id,
		       a.created_at, a.updated_at
		FROM sc_recruitment.applications a
		JOIN sc_recruitment.job_postings j ON j.id = a.job_id
		JOIN sc_recruitment.candidates c ON c.id = a.candidate_id
		WHERE a.id = $1
	`, appID).Scan(
		&v.ID, &v.JobID, &v.JobTitle, &v.JobSlug, &v.CandidateID, &v.CandidateName, &v.CandidateEmail, &v.CandidatePhone,
		&v.LinkedinURL, &v.PortfolioURL, &v.SourceChannel, &v.ExternalApplicationID,
		&v.Stage, &v.CVURL, &v.CVFilename, &v.CoverLetter, &v.Notes, &v.HiredUserID,
		&v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ApplicationView{}, ErrNotFound
		}
		return ApplicationView{}, err
	}
	return v, nil
}

func (m *RecruitmentModel) MoveStage(ctx context.Context, appID, actorID uuid.UUID, toStage, note string) (ApplicationView, error) {
	toStage = strings.ToUpper(strings.TrimSpace(toStage))
	switch toStage {
	case "APPLIED", "SCREENING", "INTERVIEW", "OFFER", "HIRED", "REJECTED":
	default:
		return ApplicationView{}, ErrInvalidStage
	}

	tx, err := m.dbConn().BeginTx(ctx, nil)
	if err != nil {
		return ApplicationView{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var fromStage string
	if err := tx.QueryRowContext(ctx, `
		SELECT stage FROM sc_recruitment.applications WHERE id = $1 FOR UPDATE
	`, appID).Scan(&fromStage); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ApplicationView{}, ErrNotFound
		}
		return ApplicationView{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE sc_recruitment.applications SET stage = $2, notes = CASE WHEN $3 <> '' THEN $3 ELSE notes END, updated_at = NOW()
		WHERE id = $1
	`, appID, toStage, strings.TrimSpace(note)); err != nil {
		return ApplicationView{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sc_recruitment.application_stage_logs (application_id, from_stage, to_stage, actor_id, note)
		VALUES ($1,$2,$3,$4,$5)
	`, appID, fromStage, toStage, actorID, strings.TrimSpace(note)); err != nil {
		return ApplicationView{}, err
	}

	if err := tx.Commit(); err != nil {
		return ApplicationView{}, err
	}
	return m.GetApplicationByID(ctx, appID)
}

// HireToOnboarding atomically moves an application to HIRED and provisions the candidate
// into sc_auth.auth + sc_user.users so HR never re-types candidate details.
func (m *RecruitmentModel) HireToOnboarding(ctx context.Context, appID, actorID uuid.UUID) (ApplicationView, uuid.UUID, error) {
	tx, err := m.dbConn().BeginTx(ctx, nil)
	if err != nil {
		return ApplicationView{}, uuid.Nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		fromStage     string
		existingUser  uuid.NullUUID
		candName      string
		candEmail     string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT a.stage, a.hired_user_id, c.full_name, c.email
		FROM sc_recruitment.applications a
		JOIN sc_recruitment.candidates c ON c.id = a.candidate_id
		WHERE a.id = $1
		FOR UPDATE OF a
	`, appID).Scan(&fromStage, &existingUser, &candName, &candEmail)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ApplicationView{}, uuid.Nil, ErrNotFound
		}
		return ApplicationView{}, uuid.Nil, err
	}
	if existingUser.Valid {
		// Idempotent: already onboarded
		view, _ := m.GetApplicationByID(ctx, appID)
		return view, existingUser.UUID, nil
	}

	// Generate random secure temporary password (no hardcoded default password)
	rawPass := make([]byte, 16)
	_, _ = rand.Read(rawPass)
	hash, err := bcrypt.GenerateFromPassword([]byte(hex.EncodeToString(rawPass)), bcrypt.DefaultCost)
	if err != nil {
		return ApplicationView{}, uuid.Nil, err
	}

	authID := uuid.New()
	userID := uuid.New()
	parts := strings.Fields(candName)
	firstName := candName
	lastName := ""
	if len(parts) > 1 {
		firstName = parts[0]
		lastName = strings.Join(parts[1:], " ")
	}
	nip := "ONB-" + strings.ToUpper(userID.String()[:8])

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sc_auth.auth (id, email, password, role, is_active)
		VALUES ($1,$2,$3,'EMPLOYEE',TRUE)
		ON CONFLICT (email) DO NOTHING
	`, authID, candEmail, string(hash)); err != nil {
		return ApplicationView{}, uuid.Nil, err
	}
	if err := tx.QueryRowContext(ctx, `SELECT id FROM sc_auth.auth WHERE email = $1`, candEmail).Scan(&authID); err != nil {
		return ApplicationView{}, uuid.Nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sc_user.users (id, auth_id, nip, first_name, last_name)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (auth_id) DO NOTHING
	`, userID, authID, nip, firstName, lastName); err != nil {
		return ApplicationView{}, uuid.Nil, err
	}
	if err := tx.QueryRowContext(ctx, `SELECT id FROM sc_user.users WHERE auth_id = $1`, authID).Scan(&userID); err != nil {
		return ApplicationView{}, uuid.Nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE sc_recruitment.applications
		SET stage = 'HIRED', hired_user_id = $2, updated_at = NOW()
		WHERE id = $1
	`, appID, userID); err != nil {
		return ApplicationView{}, uuid.Nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sc_recruitment.application_stage_logs (application_id, from_stage, to_stage, actor_id, note)
		VALUES ($1,$2,'HIRED',$3,$4)
	`, appID, fromStage, actorID, "Auto-provisioned employee onboarding record ("+nip+")"); err != nil {
		return ApplicationView{}, uuid.Nil, err
	}

	if err := tx.Commit(); err != nil {
		return ApplicationView{}, uuid.Nil, err
	}
	view, err := m.GetApplicationByID(ctx, appID)
	return view, userID, err
}

func strPtr(s string) *string { return &s }
