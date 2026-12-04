package controllers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/middlewares"
)

type detailStub struct {
	err       error
	calls     int
	id, actor uuid.UUID
	role      string
}

type permitStub struct{ *detailStub }

func (s permitStub) GetOneForActor(_ context.Context, id, actor uuid.UUID, role string) (attresp.Permit, error) {
	s.calls++
	s.id, s.actor, s.role = id, actor, role
	if s.err != nil {
		return attresp.Permit{}, s.err
	}
	return attresp.Permit{ID: id, Note: "private detail"}, nil
}

type leaveStub struct{ *detailStub }

func (s leaveStub) GetOneForActor(_ context.Context, id, actor uuid.UUID, role string) (attresp.Leave, error) {
	s.calls++
	s.id, s.actor, s.role = id, actor, role
	if s.err != nil {
		return attresp.Leave{}, s.err
	}
	return attresp.Leave{ID: id, Note: "private detail"}, nil
}

func TestRequestDetailHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("ACCESS_SECRET", "unit-test-access-secret-only")
	id, actor, spoof := uuid.New(), uuid.New(), uuid.New()
	for _, kind := range []string{"permit", "leave"} {
		for _, tc := range []struct {
			name, role, user, path string
			err                    error
			status, calls          int
		}{
			{"unauthenticated", "", "", id.String(), nil, 401, 0},
			{"missing user claim", "ADMIN", "", id.String(), nil, 401, 0},
			{"nil user claim", "HR", uuid.Nil.String(), id.String(), nil, 401, 0},
			{"invalid id", "EMPLOYEE", actor.String(), "invalid", nil, 400, 0},
			{"unknown role", "GUEST", actor.String(), id.String(), nil, 403, 0},
			{"owner or approver", "EMPLOYEE", actor.String(), id.String(), nil, 200, 1},
			{"admin", "ADMIN", actor.String(), id.String(), nil, 200, 1},
			{"hr", "HR", actor.String(), id.String(), nil, 200, 1},
			{"owner role", "OWNER", actor.String(), id.String(), nil, 200, 1},
			{"unrelated or absent", "EMPLOYEE", actor.String(), id.String(), sql.ErrNoRows, 404, 1},
			{"database error", "FINANCE", actor.String(), id.String(), errors.New("private database error"), 500, 1},
		} {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				stub := &detailStub{err: tc.err}
				router := gin.New()
				var handler gin.HandlerFunc
				if kind == "permit" {
					handler = (PermitController{detailReader: permitStub{stub}}).GetOne
				} else {
					handler = (LeaveController{detailReader: leaveStub{stub}}).GetOne
				}
				router.GET("/"+kind+"/:id", (middlewares.TokenAuthMiddleware{}).ValidateAll(), handler)
				req := httptest.NewRequest(http.MethodGet, "/"+kind+"/"+tc.path+"?user_id="+spoof.String()+"&role=ADMIN", nil)
				if tc.role != "" {
					claims := jwt.MapClaims{"role": tc.role, "user_id": tc.user, "exp": time.Now().Add(time.Minute).Unix()}
					token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("unit-test-access-secret-only"))
					if err != nil {
						t.Fatal(err)
					}
					req.Header.Set("Authorization", "Bearer "+token)
				}
				recorder := httptest.NewRecorder()
				router.ServeHTTP(recorder, req)
				if recorder.Code != tc.status {
					t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
				}
				if stub.calls != tc.calls {
					t.Fatalf("calls=%d want=%d", stub.calls, tc.calls)
				}
				if stub.calls > 0 && (stub.id != id || stub.actor != actor || stub.role != tc.role) {
					t.Fatalf("identity was not taken from validated token: %+v", stub)
				}
				if tc.status != 200 && strings.Contains(recorder.Body.String(), "private") {
					t.Fatal("private detail leaked in error")
				}
			})
		}
	}
}
