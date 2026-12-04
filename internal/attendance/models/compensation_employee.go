package models

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

// GetOneForEmployee ...
func (m CompensationEventModel) GetOneForEmployee(ctx context.Context, eventID uuid.UUID, actorID uuid.UUID) (attresp.CompensationEvent, error) {
	if eventID == uuid.Nil || actorID == uuid.Nil {
		return attresp.CompensationEvent{}, errors.New("invalid_id")
	}

	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.CompensationEvent{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := m.checkScope(ctx, tx, eventID, actorID, "employee"); err != nil {
		return attresp.CompensationEvent{}, err
	}

	return m.GetOne(ctx, eventID)
}

// CreateByEmployee ...
func (m CompensationEventModel) CreateByEmployee(ctx context.Context, actorID uuid.UUID, p attpayload.CompensationEmployeeCreateForm) (attresp.CompensationEvent, error) {
	if actorID == uuid.Nil || p.OfficeID == uuid.Nil || strings.TrimSpace(p.Name) == "" {
		return attresp.CompensationEvent{}, errors.New("invalid_payload")
	}

	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.CompensationEvent{}, err
	}
	defer func() { _ = tx.Rollback() }()

	ownerID, hrID, err := m.resolveOffice(ctx, tx, p.OfficeID)
	if err != nil {
		return attresp.CompensationEvent{}, err
	}

	eventID := uuid.New()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.compensation_events (
			id, office_id, submitted_by_id, owner_id, hr_id,
			name, description, status, created_at, updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, 'PENDING_OWNER'::sc_attendance.compensation_event_status, NOW(), NOW()
		)
	`, eventID, p.OfficeID, actorID, ownerID, hrID, strings.TrimSpace(p.Name), p.Description)
	if err != nil {
		return attresp.CompensationEvent{}, err
	}

	if err := m.replaceEmployeeDraftData(ctx, tx, eventID, p); err != nil {
		return attresp.CompensationEvent{}, err
	}

	if err := tx.Commit(); err != nil {
		return attresp.CompensationEvent{}, err
	}

	utils.InvalidateLists(m.Cache, ctx, CompEventCachePrefixList)
	return m.GetOne(ctx, eventID)
}

// UpdateByEmployee ...
func (m CompensationEventModel) UpdateByEmployee(ctx context.Context, actorID, eventID uuid.UUID, p attpayload.CompensationEmployeeUpdateForm) (attresp.CompensationEvent, error) {
	if eventID == uuid.Nil || actorID == uuid.Nil {
		return attresp.CompensationEvent{}, errors.New("invalid_id")
	}

	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.CompensationEvent{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := m.checkScope(ctx, tx, eventID, actorID, "employee"); err != nil {
		return attresp.CompensationEvent{}, err
	}
	if err := m.ensureEditable(ctx, tx, eventID); err != nil {
		return attresp.CompensationEvent{}, err
	}

	var status string
	if err := tx.QueryRowContext(ctx, `
		SELECT status::text
		FROM sc_attendance.compensation_events
		WHERE id = $1
		LIMIT 1
	`, eventID).Scan(&status); err != nil {
		return attresp.CompensationEvent{}, err
	}

	if status != "PENDING_OWNER" &&
		status != "OWNER_REJECTED" &&
		status != "PENDING_HR" &&
		status != "HR_REJECTED" &&
		status != "APPROVED" {
		return attresp.CompensationEvent{}, errors.New("event_not_editable_in_current_status")
	}

	ownerID, hrID, err := m.resolveOffice(ctx, tx, p.OfficeID)
	if err != nil {
		return attresp.CompensationEvent{}, err
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE sc_attendance.compensation_events
		SET office_id = $2,
			owner_id = $3,
			hr_id = $4,
			name = $5,
			description = $6,
			status = 'PENDING_OWNER'::sc_attendance.compensation_event_status,
			owner_decided_by = NULL,
			owner_decided_at = NULL,
			owner_reject_reason = NULL,
			hr_decided_by = NULL,
			hr_decided_at = NULL,
			hr_reject_reason = NULL,
			updated_at = NOW()
		WHERE id = $1
	`, eventID, p.OfficeID, ownerID, hrID, strings.TrimSpace(p.Name), p.Description)
	if err != nil {
		return attresp.CompensationEvent{}, err
	}

	if err := m.clearAttendanceByEvent(ctx, tx, eventID); err != nil {
		return attresp.CompensationEvent{}, err
	}

	if err := m.replaceEmployeeDraftData(ctx, tx, eventID, attpayload.CompensationEmployeeCreateForm(p)); err != nil {
		return attresp.CompensationEvent{}, err
	}

	if err := tx.Commit(); err != nil {
		return attresp.CompensationEvent{}, err
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(CompEventCachePrefixDetail, eventID))
	utils.InvalidateLists(m.Cache, ctx, CompEventCachePrefixList)
	return m.GetOne(ctx, eventID)
}

// DeleteByEmployee ...
func (m CompensationEventModel) DeleteByEmployee(ctx context.Context, actorID, eventID uuid.UUID) error {
	if eventID == uuid.Nil || actorID == uuid.Nil {
		return errors.New("invalid_id")
	}

	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if err := m.checkScope(ctx, tx, eventID, actorID, "employee"); err != nil {
		return err
	}
	if err := m.ensureEditable(ctx, tx, eventID); err != nil {
		return err
	}
	if err := m.clearAttendanceByEvent(ctx, tx, eventID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM sc_attendance.compensation_events WHERE id = $1`, eventID); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(CompEventCachePrefixDetail, eventID))
	utils.InvalidateLists(m.Cache, ctx, CompEventCachePrefixList)
	return nil
}
