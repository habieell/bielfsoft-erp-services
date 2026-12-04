package models

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/utils"
	"github.com/redis/go-redis/v9"
)

// Opt-in integration tests always use erp_test on the dedicated loopback port.
func TestRequestDetailPostgreSQL(t *testing.T) {
	if os.Getenv("ERP_INTEGRATION") != "1" {
		t.Skip("set ERP_INTEGRATION=1 after local erp_test migrations")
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
	var requestIDs, typeIDs, authIDs []uuid.UUID
	t.Cleanup(func() {
		for _, id := range requestIDs {
			if _, err := dbmap.Db.Exec(`DELETE FROM sc_attendance.requests WHERE id=$1`, id); err != nil {
				t.Error(err)
			}
		}
		for _, id := range typeIDs {
			if _, err := dbmap.Db.Exec(`DELETE FROM sc_attendance.request_types WHERE id=$1`, id); err != nil {
				t.Error(err)
			}
		}
		for _, id := range authIDs {
			if _, err := dbmap.Db.Exec(`DELETE FROM sc_auth.auth WHERE id=$1`, id); err != nil {
				t.Error(err)
			}
		}
	})
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := dbmap.Db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	user := func() uuid.UUID {
		t.Helper()
		authID, userID := uuid.New(), uuid.New()
		authIDs = append(authIDs, authID)
		exec(`INSERT INTO sc_auth.auth(id,email,password,role) VALUES ($1,$2,'not-a-login-hash','EMPLOYEE')`, authID, authID.String()+"@erp-test.invalid")
		exec(`INSERT INTO sc_user.users(id,auth_id,nip,first_name,last_name) VALUES ($1,$2,$3,'Synthetic','Fixture')`, userID, authID, userID.String())
		return userID
	}
	owner, approver, stranger := user(), user(), user()
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := utils.Cache{R: client}
	for _, kind := range []string{"PERMIT", "LEAVE"} {
		t.Run(kind, func(t *testing.T) {
			id, typeID, approvalID := uuid.New(), uuid.New(), uuid.New()
			requestIDs = append(requestIDs, id)
			typeIDs = append(typeIDs, typeID)
			exec(`INSERT INTO sc_attendance.request_types(id,kind,code,name) VALUES ($1,$2,$3,'Synthetic type')`, typeID, kind, typeID.String())
			exec(`INSERT INTO sc_attendance.requests(id,kind,type_id,requester_id,note,start_date,end_date) VALUES ($1,$2,$3,$4,'private synthetic note',CURRENT_DATE,CURRENT_DATE)`, id, kind, typeID, owner)
			exec(`INSERT INTO sc_attendance.request_approvals(id,request_id,approver_id,approver_level,step_order) VALUES ($1,$2,$3,'MANAGER',1)`, approvalID, id, approver)
			permit, leave := PermitModel{Cache: cache, detailDB: dbmap}, LeaveModel{Cache: cache, detailDB: dbmap}
			read := func(record, actor uuid.UUID, role string) (string, error) {
				if kind == "PERMIT" {
					item, err := permit.GetOneForActor(ctx, record, actor, role)
					return item.Note, err
				}
				item, err := leave.GetOneForActor(ctx, record, actor, role)
				return item.Note, err
			}
			for _, tc := range []struct {
				name, role string
				actor      uuid.UUID
				allowed    bool
			}{
				{"owner", "EMPLOYEE", owner, true},
				{"unrelated employee", "EMPLOYEE", stranger, false},
				{"assigned approver", "EMPLOYEE", approver, true},
				{"assigned finance approver", "FINANCE", approver, true},
				{"unrelated finance", "FINANCE", stranger, false},
				{"admin", "ADMIN", stranger, true},
				{"hr", "HR", stranger, true},
				{"owner role", "OWNER", stranger, true},
				{"unknown role", "GUEST", owner, false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					note, err := read(id, tc.actor, tc.role)
					if tc.allowed {
						if err != nil || note != "private synthetic note" {
							t.Fatalf("note=%q err=%v", note, err)
						}
					} else if !errors.Is(err, sql.ErrNoRows) || note != "" {
						t.Fatalf("denied record leaked: note=%q err=%v", note, err)
					}
				})
			}
			// Authorization remains valid for approval history; it is record membership.
			exec(`UPDATE sc_attendance.request_approvals SET status='APPROVE' WHERE id=$1`, approvalID)
			if _, err := read(id, approver, "EMPLOYEE"); err != nil {
				t.Fatalf("historical approver: %v", err)
			}
			// Revoke membership after the detail has been cached by authorized readers.
			exec(`DELETE FROM sc_attendance.request_approvals WHERE id=$1`, approvalID)
			if note, err := read(id, approver, "EMPLOYEE"); !errors.Is(err, sql.ErrNoRows) || note != "" {
				t.Fatal("cached detail bypassed revoked membership")
			}
			if _, err := read(uuid.New(), stranger, "ADMIN"); !errors.Is(err, sql.ErrNoRows) {
				t.Fatalf("absent record: %v", err)
			}
			if kind == "PERMIT" {
				if _, err := leave.GetOneForActor(ctx, id, stranger, "ADMIN"); !errors.Is(err, sql.ErrNoRows) {
					t.Fatal("permit exposed through leave endpoint")
				}
			} else {
				if _, err := permit.GetOneForActor(ctx, id, stranger, "ADMIN"); !errors.Is(err, sql.ErrNoRows) {
					t.Fatal("leave exposed through permit endpoint")
				}
			}
		})
	}
}
