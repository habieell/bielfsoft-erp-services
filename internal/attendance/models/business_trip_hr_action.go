package models

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
)

// HRApprove ...
func (m *BusinessTripHRModel) HRApprove(ctx context.Context, reqID, hrID uuid.UUID, note, driverUserIDStr, vehiclePlate string) (attresp.BusinessTrip, error) {
	d := db.GetDB()

	tx, err := d.Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var requiresCompanyVehicle sql.NullBool
	err = tx.QueryRowContext(ctx, `
		SELECT requires_company_vehicle
		FROM sc_attendance.business_trip_details
		WHERE request_id = $1
		LIMIT 1
	`, reqID).Scan(&requiresCompanyVehicle)
	if err != nil && err != sql.ErrNoRows {
		return attresp.BusinessTrip{}, err
	}

	if requiresCompanyVehicle.Valid && requiresCompanyVehicle.Bool {
		driverUserIDStr = strings.TrimSpace(driverUserIDStr)
		vehiclePlate = strings.TrimSpace(vehiclePlate)

		if driverUserIDStr == "" || vehiclePlate == "" {
			return attresp.BusinessTrip{}, errors.New("vehicle_info_required")
		}

		driverID, errParse := uuid.Parse(driverUserIDStr)
		if errParse != nil || driverID == uuid.Nil {
			return attresp.BusinessTrip{}, errors.New("invalid_driver_user")
		}

		var exists bool
		if err = tx.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM sc_user.users
				WHERE id = $1
			)
		`, driverID).Scan(&exists); err != nil {
			return attresp.BusinessTrip{}, err
		}
		if !exists {
			return attresp.BusinessTrip{}, errors.New("invalid_driver_user")
		}

		if _, err = tx.ExecContext(ctx, `
			UPDATE sc_attendance.business_trip_details
			SET driver_user_id = $2,
			    vehicle_plate = $3,
			    updated_at = NOW()
			WHERE request_id = $1
		`, reqID, driverID, vehiclePlate); err != nil {
			return attresp.BusinessTrip{}, err
		}
	}

	var (
		status     string
		isCanceled bool
		kind       string
	)

	err = tx.QueryRowContext(ctx, `
		SELECT status, is_canceled, kind
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&status, &isCanceled, &kind)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}
	if kind != "BUSINESS_TRIP" {
		return attresp.BusinessTrip{}, errors.New("not_found")
	}
	if isCanceled || status == "CANCELED" || status == "REJECTED" {
		return attresp.BusinessTrip{}, errors.New("already_final")
	}

	var (
		rapprovalID uuid.UUID
		raStatus    string
		stepOrder   int
	)

	err = tx.QueryRowContext(ctx, `
		SELECT id, status, step_order
		FROM sc_attendance.request_approvals
		WHERE request_id = $1
		  AND approver_id = $2
		ORDER BY step_order
		LIMIT 1
	`, reqID, hrID).Scan(&rapprovalID, &raStatus, &stepOrder)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("forbidden")
		}
		return attresp.BusinessTrip{}, err
	}

	var hasPrevPending bool
	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM sc_attendance.request_approvals
			WHERE request_id = $1
			  AND step_order < $2
			  AND status = 'PENDING'
		)
	`, reqID, stepOrder).Scan(&hasPrevPending)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if raStatus != "PENDING" || hasPrevPending {
		return attresp.BusinessTrip{}, errors.New("not_pending")
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE sc_attendance.request_approvals
		SET status = 'APPROVE',
			note = $2,
			decided_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`, rapprovalID, strings.TrimSpace(note))
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err = mbt.syncRequestStatusAfterApproval(ctx, tx, reqID); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err = tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// HRReject ...
func (m *BusinessTripHRModel) HRReject(ctx context.Context, reqID, hrID uuid.UUID, note string) (attresp.BusinessTrip, error) {
	d := db.GetDB()

	tx, err := d.Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var (
		status     string
		isCanceled bool
		kind       string
	)

	err = tx.QueryRowContext(ctx, `
		SELECT status, is_canceled, kind
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&status, &isCanceled, &kind)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}
	if kind != "BUSINESS_TRIP" {
		return attresp.BusinessTrip{}, errors.New("not_found")
	}
	if isCanceled || status == "CANCELED" || status == "REJECTED" {
		return attresp.BusinessTrip{}, errors.New("already_final")
	}

	var (
		rapprovalID uuid.UUID
		raStatus    string
		stepOrder   int
	)

	err = tx.QueryRowContext(ctx, `
		SELECT id, status, step_order
		FROM sc_attendance.request_approvals
		WHERE request_id = $1
		  AND approver_id = $2
		ORDER BY step_order
		LIMIT 1
	`, reqID, hrID).Scan(&rapprovalID, &raStatus, &stepOrder)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("forbidden")
		}
		return attresp.BusinessTrip{}, err
	}

	var hasPrevPending bool
	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM sc_attendance.request_approvals
			WHERE request_id = $1
			  AND step_order < $2
			  AND status = 'PENDING'
		)
	`, reqID, stepOrder).Scan(&hasPrevPending)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	if raStatus != "PENDING" || hasPrevPending {
		return attresp.BusinessTrip{}, errors.New("not_pending")
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE sc_attendance.request_approvals
		SET status = 'REJECT',
			note = $2,
			decided_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`, rapprovalID, strings.TrimSpace(note))
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err = mbt.syncRequestStatusAfterApproval(ctx, tx, reqID); err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err = tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}

// UpdateDestination ...
func (m *BusinessTripHRModel) UpdateDestination(ctx context.Context, reqID uuid.UUID, destination, tripNote string) (attresp.BusinessTrip, error) {
	d := db.GetDB()

	tx, err := d.Db.BeginTx(ctx, nil)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	destination = strings.TrimSpace(destination)
	tripNote = strings.TrimSpace(tripNote)

	if destination == "" {
		return attresp.BusinessTrip{}, errors.New("destination_required")
	}

	var (
		status     string
		isCanceled bool
		kind       string
		startDate  time.Time
		endDate    time.Time
	)

	err = tx.QueryRowContext(ctx, `
		SELECT status, is_canceled, kind, start_date, end_date
		FROM sc_attendance.requests
		WHERE id = $1
		LIMIT 1
	`, reqID).Scan(&status, &isCanceled, &kind, &startDate, &endDate)
	if err != nil {
		if err == sql.ErrNoRows {
			return attresp.BusinessTrip{}, errors.New("not_found")
		}
		return attresp.BusinessTrip{}, err
	}
	if kind != "BUSINESS_TRIP" {
		return attresp.BusinessTrip{}, errors.New("not_found")
	}
	if isCanceled || status == "CANCELED" || status == "REJECTED" {
		return attresp.BusinessTrip{}, errors.New("already_final")
	}

	today := time.Now().Truncate(24 * time.Hour)
	tripEnd := endDate.Truncate(24 * time.Hour)
	if tripEnd.Before(today) {
		return attresp.BusinessTrip{}, errors.New("trip_already_finished")
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO sc_attendance.business_trip_details
			(id, request_id, trip_destination, note, created_at, updated_at)
		VALUES
			(gen_random_uuid(), $1, $2, $3, NOW(), NOW())
		ON CONFLICT (request_id) DO UPDATE SET
			trip_destination = EXCLUDED.trip_destination,
			note = EXCLUDED.note,
			updated_at = NOW()
	`, reqID, destination, tripNote)
	if err != nil {
		return attresp.BusinessTrip{}, err
	}

	if err = tx.Commit(); err != nil {
		return attresp.BusinessTrip{}, err
	}

	return m.GetOne(ctx, reqID)
}
