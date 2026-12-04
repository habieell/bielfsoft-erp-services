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

// GetOneForHR ...
func (m CompensationEventModel) GetOneForHR(ctx context.Context, eventID uuid.UUID, actorID uuid.UUID) (attresp.CompensationEvent, error) {
	if eventID == uuid.Nil || actorID == uuid.Nil {
		return attresp.CompensationEvent{}, errors.New("invalid_id")
	}

	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.CompensationEvent{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := m.checkScope(ctx, tx, eventID, actorID, "hr"); err != nil {
		return attresp.CompensationEvent{}, err
	}
	if err := m.ensureHRCanView(ctx, tx, eventID); err != nil {
		return attresp.CompensationEvent{}, err
	}

	return m.GetOne(ctx, eventID)
}

// HRDecision ...
func (m CompensationEventModel) HRDecision(ctx context.Context, actorID, eventID uuid.UUID, p attpayload.CompensationHRDecisionForm) (attresp.CompensationEvent, error) {
	if eventID == uuid.Nil || actorID == uuid.Nil {
		return attresp.CompensationEvent{}, errors.New("invalid_id")
	}

	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.CompensationEvent{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := m.checkScope(ctx, tx, eventID, actorID, "hr"); err != nil {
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

	if status != "PENDING_HR" && status != "HR_REJECTED" {
		return attresp.CompensationEvent{}, errors.New("event_not_editable_in_current_status")
	}

	action := strings.ToUpper(strings.TrimSpace(p.Action))
	if action == "REJECT" {
		reason := strings.TrimSpace(utils.StringValue(p.RejectReason))
		if reason == "" {
			return attresp.CompensationEvent{}, errors.New("reject_reason_required")
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE sc_attendance.compensation_events
			SET status = 'HR_REJECTED'::sc_attendance.compensation_event_status,
				hr_decided_by = $2,
				hr_decided_at = NOW(),
				hr_reject_reason = $3,
				updated_at = NOW()
			WHERE id = $1
		`, eventID, actorID, reason); err != nil {
			return attresp.CompensationEvent{}, err
		}

		if err := m.clearAttendanceByEvent(ctx, tx, eventID); err != nil {
			return attresp.CompensationEvent{}, err
		}

		if err := tx.Commit(); err != nil {
			return attresp.CompensationEvent{}, err
		}

		utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(CompEventCachePrefixDetail, eventID))
		utils.InvalidateLists(m.Cache, ctx, CompEventCachePrefixList)
		return m.GetOne(ctx, eventID)
	}

	if !hasHRApprovalChanges(p) {
		if _, err := tx.ExecContext(ctx, `
			UPDATE sc_attendance.compensation_events
			SET status = 'APPROVED'::sc_attendance.compensation_event_status,
				hr_decided_by = $2,
				hr_decided_at = NOW(),
				hr_reject_reason = NULL,
				updated_at = NOW()
			WHERE id = $1
		`, eventID, actorID); err != nil {
			return attresp.CompensationEvent{}, err
		}

		if err := m.syncAttendanceApproved(ctx, tx, eventID); err != nil {
			return attresp.CompensationEvent{}, err
		}

		if err := tx.Commit(); err != nil {
			return attresp.CompensationEvent{}, err
		}

		utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(CompEventCachePrefixDetail, eventID))
		utils.InvalidateLists(m.Cache, ctx, CompEventCachePrefixList)
		return m.GetOne(ctx, eventID)
	}

	if p.OfficeID == uuid.Nil || strings.TrimSpace(p.Name) == "" || len(p.EventDates) == 0 || len(p.Members) == 0 {
		return attresp.CompensationEvent{}, errors.New("invalid_payload")
	}

	ownerID, hrID, err := m.resolveOffice(ctx, tx, p.OfficeID)
	if err != nil {
		return attresp.CompensationEvent{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE sc_attendance.compensation_events
		SET office_id = $2,
			owner_id = $3,
			hr_id = $4,
			name = $5,
			description = $6,
			status = 'APPROVED'::sc_attendance.compensation_event_status,
			hr_decided_by = $7,
			hr_decided_at = NOW(),
			hr_reject_reason = NULL,
			updated_at = NOW()
		WHERE id = $1
	`, eventID, p.OfficeID, ownerID, hrID, strings.TrimSpace(p.Name), p.Description, actorID); err != nil {
		return attresp.CompensationEvent{}, err
	}

	if err := m.replaceDecisionDraftData(ctx, tx, eventID, p.EventDates, p.Members); err != nil {
		return attresp.CompensationEvent{}, err
	}

	if err := m.syncAttendanceApproved(ctx, tx, eventID); err != nil {
		return attresp.CompensationEvent{}, err
	}

	if err := tx.Commit(); err != nil {
		return attresp.CompensationEvent{}, err
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(CompEventCachePrefixDetail, eventID))
	utils.InvalidateLists(m.Cache, ctx, CompEventCachePrefixList)
	return m.GetOne(ctx, eventID)
}
