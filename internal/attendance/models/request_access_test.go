package models

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alicebob/miniredis/v2"
	"github.com/go-gorp/gorp"
	"github.com/google/uuid"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
	"github.com/redis/go-redis/v9"
)

const accessQueryPattern = `(?s)SELECT EXISTS \(.*r.id = \$1 AND r.kind = \$2.*\$4 IN \('ADMIN', 'HR', 'OWNER'\).*r.requester_id = \$3.*ra.request_id = r.id AND ra.approver_id = \$3`

func TestDetailAuthorizationBeforeCache(t *testing.T) {
	ctx := context.Background()
	for _, kind := range []string{"PERMIT", "LEAVE"} {
		t.Run(kind, func(t *testing.T) {
			database, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = database.Close() })
			server := miniredis.RunT(t)
			client := redis.NewClient(&redis.Options{Addr: server.Addr()})
			t.Cleanup(func() { _ = client.Close() })
			cache := utils.Cache{R: client}
			id, owner, stranger := uuid.New(), uuid.New(), uuid.New()
			dbmap := &gorp.DbMap{Db: database, Dialect: gorp.PostgresDialect{}}
			prefix := PermitCachePrefixDetail
			var read func(uuid.UUID, string) (string, error)
			if kind == "PERMIT" {
				model := PermitModel{Cache: cache, detailDB: dbmap}
				read = func(actor uuid.UUID, role string) (string, error) {
					item, err := model.GetOneForActor(ctx, id, actor, role)
					return item.Note, err
				}
				if err := cache.SetJSON(ctx, utils.DetailKey(prefix, id), attresp.Permit{ID: id, RequesterID: owner, Note: "private note"}, time.Minute); err != nil {
					t.Fatal(err)
				}
			} else {
				prefix = LeaveCachePrefixDetail
				model := LeaveModel{Cache: cache, detailDB: dbmap}
				read = func(actor uuid.UUID, role string) (string, error) {
					item, err := model.GetOneForActor(ctx, id, actor, role)
					return item.Note, err
				}
				if err := cache.SetJSON(ctx, utils.DetailKey(prefix, id), attresp.Leave{ID: id, RequesterID: owner, Note: "private note"}, time.Minute); err != nil {
					t.Fatal(err)
				}
			}
			// Even a hot shared cache requires a fresh ACL query on every call.
			for _, tc := range []struct {
				name, role string
				actor      uuid.UUID
				allowed    bool
			}{
				{"owner", "EMPLOYEE", owner, true},
				{"unrelated employee", "EMPLOYEE", stranger, false},
				{"unrelated finance", "FINANCE", stranger, false},
				{"assigned approver", "EMPLOYEE", stranger, true},
				{"revoked approver", "EMPLOYEE", stranger, false},
				{"admin", "ADMIN", stranger, true},
				{"hr", "HR", stranger, true},
				{"owner role", "OWNER", stranger, true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					mock.ExpectQuery(accessQueryPattern).WithArgs(id, kind, tc.actor, tc.role).
						WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(tc.allowed))
					note, err := read(tc.actor, tc.role)
					if tc.allowed {
						if err != nil || note != "private note" {
							t.Fatalf("note=%q err=%v", note, err)
						}
					} else if !errors.Is(err, sql.ErrNoRows) || note != "" {
						t.Fatalf("inaccessible detail leaked: note=%q err=%v", note, err)
					}
				})
			}
			mock.ExpectQuery(accessQueryPattern).WillReturnError(errors.New("database unavailable"))
			if note, err := read(owner, "EMPLOYEE"); err == nil || note != "" {
				t.Fatal("database failure must fail closed")
			}
			for _, role := range []string{"", "UNKNOWN"} {
				if _, err := read(owner, role); !errors.Is(err, sql.ErrNoRows) {
					t.Fatalf("unknown role %q allowed", role)
				}
			}
			if _, err := read(uuid.Nil, "ADMIN"); !errors.Is(err, sql.ErrNoRows) {
				t.Fatal("nil actor allowed")
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAuthorizedDetailCacheMiss(t *testing.T) {
	for _, kind := range []string{"PERMIT", "LEAVE"} {
		t.Run(kind, func(t *testing.T) {
			database, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer database.Close()
			id, actor := uuid.New(), uuid.New()
			dbmap := &gorp.DbMap{Db: database, Dialect: gorp.PostgresDialect{}}
			mock.ExpectQuery(accessQueryPattern).WithArgs(id, kind, actor, "EMPLOYEE").
				WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
			mock.ExpectQuery(`(?s)SELECT.*FROM sc_attendance.requests r.*r.kind\s*=\s*'` + kind + `'`).WithArgs(id).
				WillReturnRows(sqlmock.NewRows([]string{"id", "requester_id", "note"}).AddRow(id, actor, "own note"))
			if kind == "PERMIT" {
				item, err := (PermitModel{detailDB: dbmap}).GetOneForActor(context.Background(), id, actor, "EMPLOYEE")
				if err != nil || item.Note != "own note" {
					t.Fatalf("item=%+v err=%v", item, err)
				}
			} else {
				item, err := (LeaveModel{detailDB: dbmap}).GetOneForActor(context.Background(), id, actor, "EMPLOYEE")
				if err != nil || item.Note != "own note" {
					t.Fatalf("item=%+v err=%v", item, err)
				}
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
