package models

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
)

func TestRecruitmentEndToEnd_PostgreSQL(t *testing.T) {
	if os.Getenv("ERP_INTEGRATION") != "1" {
		t.Skip("set ERP_INTEGRATION=1 after running 0020 migration on local erp_test")
	}

	dsn, err := db.LocalConnectionString("erp_test")
	if err != nil {
		t.Fatal(err)
	}
	dbmap, err := db.ConnectDB(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dbmap.Db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)

	m := NewRecruitmentModel(dbmap.Db)
	hrActor := uuid.New()

	// 1. HR creates and publishes two distinct open jobs
	job1, err := m.CreateJob(ctx, CreateJobInput{
		Title:          "Senior Backend Engineer (Go)",
		DepartmentName: "Engineering",
		Location:       "Tangerang / Hybrid",
		SalaryMin:      15_000_000,
		SalaryMax:      25_000_000,
		PublishNow:     true,
	}, hrActor)
	if err != nil {
		t.Fatalf("CreateJob 1 failed: %v", err)
	}
	job2, err := m.CreateJob(ctx, CreateJobInput{
		Title:          "Fullstack Engineer (Next.js + Go)",
		DepartmentName: "Engineering",
		Location:       "Jakarta / Remote",
		PublishNow:     true,
	}, hrActor)
	if err != nil {
		t.Fatalf("CreateJob 2 failed: %v", err)
	}

	var candEmails []string
	var hiredAuthEmail string
	t.Cleanup(func() {
		_, _ = dbmap.Db.Exec(`DELETE FROM sc_recruitment.job_postings WHERE id IN ($1,$2)`, job1.ID, job2.ID)
		for _, em := range candEmails {
			_, _ = dbmap.Db.Exec(`DELETE FROM sc_recruitment.candidates WHERE email=$1`, em)
		}
		if hiredAuthEmail != "" {
			_, _ = dbmap.Db.Exec(`DELETE FROM sc_auth.auth WHERE email=$1`, hiredAuthEmail)
		}
	})

	// 2. Candidate applies via public Career Portal to Job 1 -> succeeds
	candEmail := "candidate-" + uuid.NewString()[:8] + "@erp-test.invalid"
	candEmails = append(candEmails, candEmail)
	app1, err := m.ApplyBySlug(ctx, job1.Slug, ApplyInput{
		FullName:      "Nadia Kusuma",
		Email:         candEmail,
		Phone:         "+628123456789",
		CVURL:         "https://storage.local/cv/nadia-kusuma.pdf",
		CVFilename:    "nadia-kusuma.pdf",
		SourceChannel: "CAREER_PORTAL",
	})
	if err != nil {
		t.Fatalf("ApplyBySlug job1 failed: %v", err)
	}
	if app1.SourceChannel != "CAREER_PORTAL" || app1.Stage != "APPLIED" {
		t.Fatalf("unexpected app1: %+v", app1)
	}

	// 3. Re-applying to the SAME job is rejected as duplicate
	if _, err := m.ApplyBySlug(ctx, job1.Slug, ApplyInput{FullName: "Nadia Kusuma", Email: candEmail}); !errors.Is(err, ErrDuplicateApply) {
		t.Fatalf("expected ErrDuplicateApply on duplicate apply to same job, got %v", err)
	}

	// 4. Same candidate applying to a SECOND distinct job succeeds with a separate application
	app2, err := m.ApplyBySlug(ctx, job2.Slug, ApplyInput{
		FullName: "Nadia Kusuma",
		Email:    candEmail,
	})
	if err != nil {
		t.Fatalf("expected same candidate to apply to second job, got %v", err)
	}
	if app2.ID == app1.ID {
		t.Fatalf("expected distinct application IDs for two different jobs")
	}

	// 5. Glints CSV import (importing the exact same CSV twice prevents duplicates)
	glintsEmail := "glints-" + uuid.NewString()[:8] + "@erp-test.invalid"
	candEmails = append(candEmails, glintsEmail)
	csvPayload := "full_name,email,phone,cv_url,external_id\nDimas Pratama," + glintsEmail + ",08129999888,https://glints.com/cv/dimas.pdf,GL-901\nBad Row,not-an-email,,,\n"

	imp1, err := m.ImportGlintsCSV(ctx, job1.ID, strings.NewReader(csvPayload))
	if err != nil {
		t.Fatalf("ImportGlintsCSV 1 failed: %v", err)
	}
	if imp1.Imported != 1 || imp1.DuplicatesSkipped != 0 || len(imp1.RowErrors) != 1 {
		t.Fatalf("unexpected first import result: %+v", imp1)
	}

	imp2, err := m.ImportGlintsCSV(ctx, job1.ID, strings.NewReader(csvPayload))
	if err != nil {
		t.Fatalf("ImportGlintsCSV 2 failed: %v", err)
	}
	if imp2.Imported != 0 || imp2.DuplicatesSkipped != 1 {
		t.Fatalf("expected second identical CSV import to skip duplicate, got %+v", imp2)
	}

	// 6. Recruiter moves stage & hires candidate -> auto-provisions Employee Onboarding record
	if _, err := m.MoveStage(ctx, app1.ID, hrActor, "OFFER", "Passed technical interview"); err != nil {
		t.Fatalf("MoveStage failed: %v", err)
	}
	hiredAuthEmail = candEmail
	hiredApp, userID, err := m.HireToOnboarding(ctx, app1.ID, hrActor)
	if err != nil {
		t.Fatalf("HireToOnboarding failed: %v", err)
	}
	if hiredApp.Stage != "HIRED" || userID == uuid.Nil {
		t.Fatalf("expected HIRED stage and provisioned userID, got stage=%s uid=%s", hiredApp.Stage, userID)
	}
}
