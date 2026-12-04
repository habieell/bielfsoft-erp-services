// Diagnostic for known legacy defects; this is not a passing regression suite.
// It calls the actual model methods with synthetic data on local erp_test only.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/attendance/models"
	"example.com/jkerp/erp/backend/internal/attendance/payloads"
	"example.com/jkerp/erp/backend/utils"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	password := os.Getenv("ERP_LOCAL_DB_PASSWORD")
	if password == "" {
		password = "erp_local_only"
	}
	for key, value := range map[string]string{"ENV": "LOCAL", "DB_HOST": "127.0.0.1", "DB_PORT": "55432", "DB_USER": "erp_dev", "DB_PASS": password, "DB_NAME": "erp_test", "DB_SSLMODE": "disable"} {
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	db.Init()
	database := db.GetDB().Db
	defer database.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	owner, actor, authOwner, authActor := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	trip, leave, tripType, leaveType, advance, approval := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	defer func() {
		for _, id := range []uuid.UUID{trip, leave} {
			if _, err := database.Exec(`DELETE FROM sc_attendance.requests WHERE id=$1`, id); err != nil {
				log.Printf("fixture cleanup: %v", err)
			}
		}
		for _, id := range []uuid.UUID{tripType, leaveType} {
			if _, err := database.Exec(`DELETE FROM sc_attendance.request_types WHERE id=$1`, id); err != nil {
				log.Printf("fixture cleanup: %v", err)
			}
		}
		for _, id := range []uuid.UUID{authOwner, authActor} {
			if _, err := database.Exec(`DELETE FROM sc_auth.auth WHERE id=$1`, id); err != nil {
				log.Printf("fixture cleanup: %v", err)
			}
		}
	}()
	statements := []struct {
		query string
		args  []any
	}{
		{`INSERT INTO sc_auth.auth(id,email,password) VALUES ($1,$2,'not-a-login-hash'),($3,$4,'not-a-login-hash')`, []any{authOwner, authOwner.String() + "@erp-test.invalid", authActor, authActor.String() + "@erp-test.invalid"}},
		{`INSERT INTO sc_user.users(id,auth_id,nip,first_name) VALUES ($1,$2,$3,'Synthetic'),($4,$5,$6,'Synthetic')`, []any{owner, authOwner, owner.String(), actor, authActor, actor.String()}},
		{`INSERT INTO sc_attendance.request_types(id,kind,code,name) VALUES ($1,'BUSINESS_TRIP',$2,'Synthetic trip'),($3,'LEAVE',$4,'Synthetic leave')`, []any{tripType, tripType.String(), leaveType, leaveType.String()}},
		{`INSERT INTO sc_attendance.requests(id,kind,type_id,requester_id,start_date,end_date,note) VALUES ($1,'BUSINESS_TRIP',$2,$3,'2099-01-05','2099-01-05','Synthetic race'),($4,'LEAVE',$5,$3,NULL,NULL,'Synthetic private note')`, []any{trip, tripType, owner, leave, leaveType}},
		{`INSERT INTO sc_attendance.business_trip_advances(id,request_id,requested_by,amount,approved_amount,status) VALUES ($1,$2,$3,100000,100000,'APPROVED')`, []any{advance, trip, owner}},
		{`INSERT INTO sc_attendance.request_approvals(id,request_id,approver_id,approver_level,step_order) VALUES ($1,$2,$3,'MANAGER',1)`, []any{approval, leave, actor}},
		{`INSERT INTO sc_attendance.request_dates(request_id,date) VALUES ($1,'2099-01-05')`, []any{leave}},
		{`INSERT INTO sc_attendance.annual_leave_balances(user_id,year,valid_from,valid_until,quota_days,remaining_days) VALUES ($1,2099,'2099-01-01','2099-12-31',12,12)`, []any{owner}},
	}
	for _, s := range statements {
		if _, err := database.ExecContext(ctx, s.query, s.args...); err != nil {
			return err
		}
	}
	result, err := database.ExecContext(ctx, `INSERT INTO sc_calendar.days(date,year,month,day,day_of_week,is_working_day) VALUES ('2099-01-05',2099,1,5,EXTRACT(DOW FROM DATE '2099-01-05'),TRUE) ON CONFLICT DO NOTHING`)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 1 {
		defer func() { _, _ = database.Exec(`DELETE FROM sc_calendar.days WHERE date='2099-01-05'`) }()
	}

	finance := models.NewBusinessTripFinanceModel(utils.Cache{})
	paymentErrors, err := overlap(ctx, database, "business_trip_advances", advance, func() error {
		_, err := finance.FinancePayAdvance(ctx, advance, actor, payloads.BusinessTripFinancePaymentCreateParams{Amount: 100000, PaymentMethod: "TRANSFER", Attachments: []payloads.BusinessTripFinancePaymentAttachmentParam{{URL: "synthetic-proof", Filename: "proof.txt"}}})
		return err
	})
	if err != nil {
		return err
	}
	var payments int
	if err := database.QueryRowContext(ctx, `SELECT count(*) FROM sc_attendance.business_trip_finance_payments WHERE advance_id=$1`, advance).Scan(&payments); err != nil {
		return err
	}
	fmt.Printf("Advance: two concurrent actual model calls; errors=%v; committed payment rows=%d (expected safe behavior: 1)\n", paymentErrors, payments)

	leaveModel := models.NewLeaveModel(utils.Cache{})
	approvalErrors, err := overlap(ctx, database, "request_approvals", approval, func() error {
		_, err := leaveModel.Approve(ctx, leave, actor, "Synthetic concurrent approval")
		return err
	})
	if err != nil {
		return err
	}
	var remaining int
	if err := database.QueryRowContext(ctx, `SELECT remaining_days FROM sc_attendance.annual_leave_balances WHERE user_id=$1`, owner).Scan(&remaining); err != nil {
		return err
	}
	fmt.Printf("Leave: two concurrent actual model calls; errors=%v; balance 12 -> %d for one date (expected safe behavior: 11)\n", approvalErrors, remaining)

	public, err := (models.PublicApprovalModel{}).GetPublicApprovalByID(ctx, leave)
	if err != nil {
		return err
	}
	fmt.Printf("Public verification without actor: request note empty=%t, approval note empty=%t\n", public.Request.Note == "", public.Approval.Note == "")
	fmt.Println("Diagnostic complete; compare results with the safe expectations above. Synthetic fixtures are removed on exit.")
	return nil
}

// Hold the mutation row so both legacy calls finish their unlocked validation
// reads before either can mutate it. Wait on PostgreSQL lock state, not timing.
func overlap(ctx context.Context, database *sql.DB, table string, id uuid.UUID, action func() error) ([]error, error) {
	if table != "business_trip_advances" && table != "request_approvals" {
		return nil, fmt.Errorf("unsupported diagnostic table")
	}
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var locked uuid.UUID
	if err := tx.QueryRowContext(ctx, `SELECT id FROM sc_attendance.`+table+` WHERE id=$1 FOR NO KEY UPDATE`, id).Scan(&locked); err != nil {
		return nil, err
	}
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { results <- action() }()
	}
	received := 0
	defer func() {
		// Release the barrier and finish model calls before fixture cleanup,
		// including if a future fix changes the expected lock pattern.
		_ = tx.Rollback()
		for received < 2 {
			select {
			case <-results:
				received++
			case <-ctx.Done():
				return
			}
		}
	}()
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		var waiting int
		if err := database.QueryRowContext(ctx, `SELECT count(*) FROM pg_stat_activity WHERE datname='erp_test' AND pid<>pg_backend_pid() AND wait_event_type='Lock' AND query ILIKE $1`, "%UPDATE sc_attendance."+table+"%").Scan(&waiting); err != nil {
			return nil, err
		}
		if waiting >= 2 {
			break
		}
		select {
		case <-tick.C:
		case <-deadline.C:
			return nil, fmt.Errorf("two model calls did not reach the mutation barrier")
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	var errors []error
	for received < 2 {
		select {
		case err := <-results:
			received++
			errors = append(errors, err)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return errors, nil
}
