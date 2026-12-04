package models

import (
	"context"
	"database/sql"
	"strings"

	"github.com/go-gorp/gorp"
	"github.com/google/uuid"
	"example.com/jkerp/erp/backend/db"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
)

// Check the current ACL before GetOne, including when the detail is cached.
// Returning ErrNoRows for both absent and inaccessible records hides existence.
func requestDetailDB(configured *gorp.DbMap) *gorp.DbMap {
	if configured != nil {
		return configured
	}
	return db.GetDB()
}

func authorizeRequestDetail(ctx context.Context, database *sql.DB, id, actorID uuid.UUID, role, kind string) error {
	role = strings.ToUpper(strings.TrimSpace(role))
	if actorID == uuid.Nil {
		return sql.ErrNoRows
	}
	switch role {
	case "ADMIN", "HR", "OWNER", "EMPLOYEE", "FINANCE":
	default:
		return sql.ErrNoRows
	}
	var allowed bool
	err := database.QueryRowContext(ctx, `
SELECT EXISTS (
  SELECT 1 FROM sc_attendance.requests r
  WHERE r.id = $1 AND r.kind = $2
    AND ($4 IN ('ADMIN', 'HR', 'OWNER') OR r.requester_id = $3 OR EXISTS (
      SELECT 1 FROM sc_attendance.request_approvals ra
      WHERE ra.request_id = r.id AND ra.approver_id = $3
    ))
)`, id, kind, actorID, role).Scan(&allowed)
	if err != nil {
		return err
	}
	if !allowed {
		return sql.ErrNoRows
	}
	return nil
}

func (m PermitModel) GetOneForActor(ctx context.Context, id, actorID uuid.UUID, role string) (attresp.Permit, error) {
	if err := authorizeRequestDetail(ctx, requestDetailDB(m.detailDB).Db, id, actorID, role, "PERMIT"); err != nil {
		return attresp.Permit{}, err
	}
	return m.GetOne(ctx, id)
}

func (m LeaveModel) GetOneForActor(ctx context.Context, id, actorID uuid.UUID, role string) (attresp.Leave, error) {
	if err := authorizeRequestDetail(ctx, requestDetailDB(m.detailDB).Db, id, actorID, role, "LEAVE"); err != nil {
		return attresp.Leave{}, err
	}
	return m.GetOne(ctx, id)
}
