package models

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	"example.com/jkerp/erp/backend/utils"
)

// Opt-in concurrency regression suite on local erp_test PostgreSQL.
// Run via: $env:ERP_INTEGRATION='1'; go test ./internal/attendance/models -run TestConcurrencyRegressionPostgreSQL -count=1 -v
func TestConcurrencyRegressionPostgreSQL(t *testing.T) {
	if os.Getenv("ERP_INTEGRATION") != "1" {
		t.Skip("set ERP_INTEGRATION=1 after local erp_test migrations")
	}

	password := os.Getenv("ERP_LOCAL_DB_PASSWORD")
	if password == "" {
		password = "erp_local_only"
	}
	for k, v := range map[string]string{
		"ENV":        "LOCAL",
		"DB_HOST":    "127.0.0.1",
		"DB_PORT":    "55432",
		"DB_USER":    "erp_dev",
		"DB_PASS":    password,
		"DB_NAME":    "erp_test",
		"DB_SSLMODE": "disable",
	} {
		t.Setenv(k, v)
	}

	db.Init()
	sqlDB := db.GetDB().Db
	t.Cleanup(func() { _ = sqlDB.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	var reqIDs, typeIDs, authIDs []uuid.UUID
	t.Cleanup(func() {
		for _, id := range reqIDs {
			_, _ = sqlDB.Exec(`DELETE FROM sc_attendance.requests WHERE id=$1`, id)
		}
		for _, id := range typeIDs {
			_, _ = sqlDB.Exec(`DELETE FROM sc_attendance.request_types WHERE id=$1`, id)
		}
		for _, id := range authIDs {
			_, _ = sqlDB.Exec(`DELETE FROM sc_auth.auth WHERE id=$1`, id)
		}
	})

	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := sqlDB.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("exec failed: %v\nquery: %s", err, q)
		}
	}

	makeUser := func(role string) uuid.UUID {
		t.Helper()
		authID, userID := uuid.New(), uuid.New()
		authIDs = append(authIDs, authID)
		exec(`INSERT INTO sc_auth.auth(id,email,password,role) VALUES ($1,$2,'not-a-login-hash',$3)`, authID, authID.String()+"@erp-test.invalid", role)
		exec(`INSERT INTO sc_user.users(id,auth_id,nip,first_name,last_name) VALUES ($1,$2,$3,'Synthetic','Concurrency')`, userID, authID, userID.String())
		return userID
	}

	requester := makeUser("EMPLOYEE")
	actor := makeUser("FINANCE")

	// Ensure synthetic working day exists for leave deduction test
	_, _ = sqlDB.ExecContext(ctx, `
		INSERT INTO sc_calendar.days(date,year,month,day,day_of_week,is_working_day)
		VALUES ('2099-01-05',2099,1,5,EXTRACT(DOW FROM DATE '2099-01-05'),TRUE)
		ON CONFLICT DO NOTHING
	`)

	t.Run("FinancePayAdvance_NoDoublePayment", func(t *testing.T) {
		tripType, tripID, advID := uuid.New(), uuid.New(), uuid.New()
		typeIDs = append(typeIDs, tripType)
		reqIDs = append(reqIDs, tripID)

		exec(`INSERT INTO sc_attendance.request_types(id,kind,code,name) VALUES ($1,'BUSINESS_TRIP',$2,'Trip')`, tripType, tripType.String())
		exec(`INSERT INTO sc_attendance.requests(id,kind,type_id,requester_id,start_date,end_date,note) VALUES ($1,'BUSINESS_TRIP',$2,$3,'2099-01-05','2099-01-05','race')`, tripID, tripType, requester)
		exec(`INSERT INTO sc_attendance.business_trip_advances(id,request_id,requested_by,amount,approved_amount,status) VALUES ($1,$2,$3,100000,100000,'APPROVED')`, advID, tripID, requester)

		finance := NewBusinessTripFinanceModel(utils.Cache{})
		var okCount, errCount int32
		var wg sync.WaitGroup
		for i := 0; i < 4; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, err := finance.FinancePayAdvance(ctx, advID, actor, attpayload.BusinessTripFinancePaymentCreateParams{
					Amount:        100000,
					PaymentMethod: "TRANSFER",
					Attachments:   []attpayload.BusinessTripFinancePaymentAttachmentParam{{URL: "synthetic-proof", Filename: "proof.txt"}},
				})
				if err == nil {
					atomic.AddInt32(&okCount, 1)
				} else {
					atomic.AddInt32(&errCount, 1)
				}
			}()
		}
		wg.Wait()

		var paymentRows int
		if err := sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM sc_attendance.business_trip_finance_payments WHERE advance_id=$1`, advID).Scan(&paymentRows); err != nil {
			t.Fatal(err)
		}
		if okCount != 1 || paymentRows != 1 {
			t.Fatalf("expected exactly 1 success and 1 payment row, got ok=%d err=%d rows=%d", okCount, errCount, paymentRows)
		}
	})

	t.Run("FinanceCreatePayment_Reimbursement_NoDoublePayment", func(t *testing.T) {
		tripType, tripID, reimbID := uuid.New(), uuid.New(), uuid.New()
		typeIDs = append(typeIDs, tripType)
		reqIDs = append(reqIDs, tripID)

		exec(`INSERT INTO sc_attendance.request_types(id,kind,code,name) VALUES ($1,'BUSINESS_TRIP',$2,'TripReimb')`, tripType, tripType.String())
		exec(`INSERT INTO sc_attendance.requests(id,kind,type_id,requester_id,start_date,end_date,note) VALUES ($1,'BUSINESS_TRIP',$2,$3,'2099-01-05','2099-01-05','reimb race')`, tripID, tripType, requester)
		exec(`INSERT INTO sc_attendance.business_trip_reimbursements(id,request_id,total_amount,approved_amount,status,created_by,requested_by) VALUES ($1,$2,250000,250000,'APPROVED',$3,$3)`, reimbID, tripID, requester)

		finance := NewBusinessTripFinanceModel(utils.Cache{})
		var okCount, errCount int32
		var wg sync.WaitGroup
		for i := 0; i < 4; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, err := finance.FinanceCreatePayment(ctx, tripID, actor, attpayload.BusinessTripFinancePaymentCreateParams{
					Kind:          "REIMBURSEMENT",
					Amount:        250000,
					PaymentMethod: "TRANSFER",
					Attachments:   []attpayload.BusinessTripFinancePaymentAttachmentParam{{URL: "reimb-proof", Filename: "reimb.txt"}},
				})
				if err == nil {
					atomic.AddInt32(&okCount, 1)
				} else {
					atomic.AddInt32(&errCount, 1)
				}
			}()
		}
		wg.Wait()

		var paymentRows int
		if err := sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM sc_attendance.business_trip_finance_payments WHERE request_id=$1 AND kind='REIMBURSEMENT'`, tripID).Scan(&paymentRows); err != nil {
			t.Fatal(err)
		}
		if okCount != 1 || paymentRows != 1 {
			t.Fatalf("expected exactly 1 reimbursement payment, got ok=%d err=%d rows=%d", okCount, errCount, paymentRows)
		}
	})

	t.Run("LeaveModel_Approve_NoDoubleQuotaDeduction", func(t *testing.T) {
		leaveOwner := makeUser("EMPLOYEE")
		leaveType, leaveID, approvalID := uuid.New(), uuid.New(), uuid.New()
		typeIDs = append(typeIDs, leaveType)
		reqIDs = append(reqIDs, leaveID)

		exec(`INSERT INTO sc_attendance.request_types(id,kind,code,name) VALUES ($1,'LEAVE',$2,'AnnualLeave')`, leaveType, leaveType.String())
		exec(`INSERT INTO sc_attendance.requests(id,kind,type_id,requester_id,note) VALUES ($1,'LEAVE',$2,$3,'leave race')`, leaveID, leaveType, leaveOwner)
		exec(`INSERT INTO sc_attendance.request_approvals(id,request_id,approver_id,approver_level,step_order) VALUES ($1,$2,$3,'MANAGER',1)`, approvalID, leaveID, actor)
		exec(`INSERT INTO sc_attendance.request_dates(request_id,date) VALUES ($1,'2099-01-05')`, leaveID)
		exec(`INSERT INTO sc_attendance.annual_leave_balances(user_id,year,valid_from,valid_until,quota_days,remaining_days) VALUES ($1,2099,'2099-01-01','2099-12-31',12,12)`, leaveOwner)

		leaveModel := NewLeaveModel(utils.Cache{})
		var okCount int32
		var wg sync.WaitGroup
		for i := 0; i < 4; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := leaveModel.Approve(ctx, leaveID, actor, "concurrent approve"); err == nil {
					atomic.AddInt32(&okCount, 1)
				}
			}()
		}
		wg.Wait()

		var remaining int
		if err := sqlDB.QueryRowContext(ctx, `SELECT remaining_days FROM sc_attendance.annual_leave_balances WHERE user_id=$1`, leaveOwner).Scan(&remaining); err != nil {
			t.Fatal(err)
		}
		if okCount != 1 || remaining != 11 {
			t.Fatalf("expected 1 approval and remaining_days=11, got ok=%d remaining=%d", okCount, remaining)
		}
	})

	t.Run("PermitModel_ApproveVsReject_SingleWinner", func(t *testing.T) {
		permitType, permitID, approvalID := uuid.New(), uuid.New(), uuid.New()
		typeIDs = append(typeIDs, permitType)
		reqIDs = append(reqIDs, permitID)

		exec(`INSERT INTO sc_attendance.request_types(id,kind,code,name) VALUES ($1,'PERMIT',$2,'LatePermit')`, permitType, permitType.String())
		exec(`INSERT INTO sc_attendance.requests(id,kind,type_id,requester_id,start_date,end_date,note) VALUES ($1,'PERMIT',$2,$3,'2099-01-05','2099-01-05','permit race')`, permitID, permitType, requester)
		exec(`INSERT INTO sc_attendance.request_approvals(id,request_id,approver_id,approver_level,step_order) VALUES ($1,$2,$3,'MANAGER',1)`, approvalID, permitID, actor)

		permitModel := NewPermitModel(utils.Cache{})
		var okCount int32
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := permitModel.Approve(ctx, permitID, actor, "approve"); err == nil {
				atomic.AddInt32(&okCount, 1)
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := permitModel.Reject(ctx, permitID, actor, "reject"); err == nil {
				atomic.AddInt32(&okCount, 1)
			}
		}()
		wg.Wait()

		if okCount != 1 {
			t.Fatalf("expected exactly 1 winner between concurrent Approve and Reject, got %d", okCount)
		}
	})
}
