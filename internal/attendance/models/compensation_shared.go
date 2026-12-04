package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

// CompensationEventModel ...
type CompensationEventModel struct{ Cache utils.Cache }

// NewCompensationEventModel ...
func NewCompensationEventModel(cache utils.Cache) *CompensationEventModel {
	return &CompensationEventModel{Cache: cache}
}

const (
	CompEventCachePrefixDetail = "comp_event"
	CompEventCachePrefixList   = "comp_events"
)

// LockedEventError ...
type LockedEventError struct{}

// Error ...
func (e LockedEventError) Error() string { return "locked_event" }

// UnauthorizedCompensationEventError ...
type UnauthorizedCompensationEventError struct{}

// Error ...
func (e UnauthorizedCompensationEventError) Error() string { return "unauthorized_compensation_event" }

// UserNotFoundError ...
type UserNotFoundError struct {
	UserID uuid.UUID
}

// Error ...
func (e UserNotFoundError) Error() string { return "user_not_found" }

// DateNotUsableError ...
type DateNotUsableError struct {
	UserID uuid.UUID
	Date   time.Time
	Reason string
}

// Error ...
func (e DateNotUsableError) Error() string { return "date_not_usable" }

// normalizeDate ...
func normalizeDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// compensationBaseSelect ...
func compensationBaseSelect() string {
	return `
	SELECT
		e.id,
		e.office_id,
		e.name,
		e.description,
		e.status::text AS status,
		e.created_at,
		e.updated_at,

		(
			SELECT row_to_json(o.*)
			FROM (
				SELECT id, name, office_type
				FROM sc_company.offices
				WHERE id = e.office_id
				LIMIT 1
			) o
		) AS office,

		(
			SELECT row_to_json(c.*)
			FROM (
				SELECT c.id, c.name
				FROM sc_company.companies c
				JOIN sc_company.offices o ON o.company_id = c.id
				WHERE o.id = e.office_id
				LIMIT 1
			) c
		) AS company,

		(
			SELECT row_to_json(u.*)
			FROM (
				SELECT id, nip, first_name, last_name
				FROM sc_user.users
				WHERE id = e.submitted_by_id
				LIMIT 1
			) u
		) AS submitted_by,

		(
			SELECT json_build_object(
				'id', u.id,
				'name', TRIM(CONCAT_WS(' ', u.first_name, u.last_name)),
				'role', 'OWNER',
				'status',
					CASE
						WHEN e.status = 'PENDING_OWNER' THEN 'PENDING'
						WHEN e.status = 'OWNER_REJECTED' THEN 'REJECTED'
						WHEN e.status IN ('PENDING_HR', 'HR_REJECTED', 'APPROVED') THEN 'APPROVED'
						ELSE NULL
					END
			)
			FROM sc_user.users u
			WHERE u.id = e.owner_id
			LIMIT 1
		) AS owner,

		(
			SELECT json_build_object(
				'id', u.id,
				'name', TRIM(CONCAT_WS(' ', u.first_name, u.last_name)),
				'role', 'HR',
				'status',
					CASE
						WHEN e.status IN ('PENDING_OWNER', 'OWNER_REJECTED') THEN 'WAITING_OWNER'
						WHEN e.status = 'PENDING_HR' THEN 'PENDING'
						WHEN e.status = 'HR_REJECTED' THEN 'REJECTED'
						WHEN e.status = 'APPROVED' THEN 'APPROVED'
						ELSE NULL
					END
			)
			FROM sc_user.users u
			WHERE u.id = e.hr_id
			LIMIT 1
		) AS hr,

		json_build_object(
			'owner', json_build_object(
				'reason', e.owner_reject_reason,
				'decided_at', e.owner_decided_at
			),
			'hr', json_build_object(
				'reason', e.hr_reject_reason,
				'decided_at', e.hr_decided_at
			)
		) AS reject,

		(
			SELECT COALESCE(json_agg(d.* ORDER BY d.event_date), '[]'::json)
			FROM (
				SELECT id, event_date
				FROM sc_attendance.compensation_event_dates
				WHERE event_id = e.id
				ORDER BY event_date
			) d
		) AS dates,

		(
			SELECT COALESCE(json_agg(mm.obj ORDER BY mm.sort_order), '[]'::json)
			FROM (
				SELECT
					mem.sort_order,
					json_build_object(
						'id', mem.id,
						'user', (
							SELECT row_to_json(u.*)
							FROM (
								SELECT id, nip, first_name, last_name
								FROM sc_user.users
								WHERE id = mem.user_id
								LIMIT 1
							) u
						),
						'job_text', mem.job_text,
						'dates', COALESCE(
							(
								SELECT json_agg(
									json_build_object(
										'id', md.id,
										'event_date_id', ed.id,
										'event_date', ed.event_date,
										'event_basis', md.event_basis,
										'event_start_time', md.event_start_time,
										'event_end_time', md.event_end_time,
										'note', md.note,
										'compensation_dates', COALESCE(
											(
												SELECT json_agg(
													json_build_object(
														'id', cd.id,
														'compensation_date', cd.compensation_date,
														'note', cd.note
													)
													ORDER BY cd.compensation_date
												)
												FROM sc_attendance.compensation_event_comp_dates cd
												WHERE cd.member_date_id = md.id
											),
											'[]'::json
										)
									)
									ORDER BY md.sort_order, ed.event_date
								)
								FROM sc_attendance.compensation_event_member_dates md
								JOIN sc_attendance.compensation_event_dates ed ON ed.id = md.event_date_id
								WHERE md.member_id = mem.id
							),
							'[]'::json
						)
					) AS obj
				FROM sc_attendance.compensation_event_members mem
				WHERE mem.event_id = e.id
			) mm
		) AS members,

		(
			SELECT COUNT(1)
			FROM sc_attendance.compensation_event_members mem2
			WHERE mem2.event_id = e.id
		) AS member_count
	FROM sc_attendance.compensation_events e
	`
}

// resolveOffice ...
func (m CompensationEventModel) resolveOffice(ctx context.Context, tx *sql.Tx, officeID uuid.UUID) (ownerID *uuid.UUID, hrID *uuid.UUID, err error) {
	var oID, hID sql.NullString

	err = tx.QueryRowContext(ctx, `
		SELECT
			COALESCE(c.owner_id::text, ''),
			COALESCE(o.hr_id::text, '')
		FROM sc_company.offices o
		JOIN sc_company.companies c ON c.id = o.company_id
		WHERE o.id = $1
		LIMIT 1
	`, officeID).Scan(&oID, &hID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, errors.New("office_not_found")
		}
		return nil, nil, err
	}

	if strings.TrimSpace(oID.String) != "" {
		id, _ := uuid.Parse(oID.String)
		if id != uuid.Nil {
			ownerID = &id
		}
	}

	if strings.TrimSpace(hID.String) != "" {
		id, _ := uuid.Parse(hID.String)
		if id != uuid.Nil {
			hrID = &id
		}
	}

	return ownerID, hrID, nil
}

// resolveUser ...
func (m CompensationEventModel) resolveUser(ctx context.Context, tx *sql.Tx, userID uuid.UUID) error {
	var x int
	err := tx.QueryRowContext(ctx, `
		SELECT 1
		FROM sc_user.users
		WHERE id = $1
		LIMIT 1
	`, userID).Scan(&x)
	if err != nil {
		if err == sql.ErrNoRows {
			return UserNotFoundError{UserID: userID}
		}
		return err
	}
	return nil
}

// ensureEditable ...
func (m CompensationEventModel) ensureEditable(ctx context.Context, tx *sql.Tx, eventID uuid.UUID) error {
	var maxDate time.Time
	err := tx.QueryRowContext(ctx, `
		SELECT MAX(event_date)
		FROM sc_attendance.compensation_event_dates
		WHERE event_id = $1
	`, eventID).Scan(&maxDate)
	if err != nil {
		return err
	}

	if maxDate.IsZero() {
		return nil
	}

	if normalizeDate(maxDate).Before(normalizeDate(time.Now().UTC())) {
		return LockedEventError{}
	}

	return nil
}

// checkScope ...
func (m CompensationEventModel) checkScope(ctx context.Context, tx *sql.Tx, eventID, actorID uuid.UUID, scope string) error {
	var submittedBy, ownerID, hrID sql.NullString

	err := tx.QueryRowContext(ctx, `
		SELECT
			COALESCE(submitted_by_id::text, ''),
			COALESCE(owner_id::text, ''),
			COALESCE(hr_id::text, '')
		FROM sc_attendance.compensation_events
		WHERE id = $1
		LIMIT 1
	`, eventID).Scan(&submittedBy, &ownerID, &hrID)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("not_found")
		}
		return err
	}

	switch scope {
	case "employee":
		id, _ := uuid.Parse(submittedBy.String)
		if id != actorID {
			return UnauthorizedCompensationEventError{}
		}
	case "owner":
		id, _ := uuid.Parse(ownerID.String)
		if id != actorID {
			return UnauthorizedCompensationEventError{}
		}
	case "hr":
		id, _ := uuid.Parse(hrID.String)
		if id != actorID {
			return UnauthorizedCompensationEventError{}
		}
	}

	return nil
}

// applyScopeVisibility ...
func (m CompensationEventModel) applyScopeVisibility(qy attresp.CompensationEventQuery, wheres *[]string, args *[]interface{}) {
	add := func(expr string, vals ...interface{}) {
		*wheres = append(*wheres, expr)
		*args = append(*args, vals...)
	}

	switch strings.TrimSpace(qy.Scope) {
	case "owner":
		if strings.TrimSpace(qy.Status) == "" {
			add(`e.status::text = 'PENDING_OWNER'`)
		} else {
			add(`e.status::text IN ('PENDING_OWNER','OWNER_REJECTED','PENDING_HR','HR_REJECTED','APPROVED','CANCELED')`)
		}
	case "hr":
		add(`e.status::text IN ('PENDING_HR','HR_REJECTED','APPROVED','CANCELED')`)
	}
}

// ensureHRCanView ...
func (m CompensationEventModel) ensureHRCanView(ctx context.Context, tx *sql.Tx, eventID uuid.UUID) error {
	var status string
	err := tx.QueryRowContext(ctx, `
		SELECT status::text
		FROM sc_attendance.compensation_events
		WHERE id = $1
		LIMIT 1
	`, eventID).Scan(&status)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("not_found")
		}
		return err
	}

	switch status {
	case "PENDING_HR", "HR_REJECTED", "APPROVED", "CANCELED":
		return nil
	default:
		return UnauthorizedCompensationEventError{}
	}
}

// clearAttendanceByEvent ...
func (m CompensationEventModel) clearAttendanceByEvent(ctx context.Context, tx *sql.Tx, eventID uuid.UUID) error {
	_, err := tx.ExecContext(ctx, `
		DELETE FROM sc_attendance.attendances a
		USING sc_attendance.compensation_event_comp_dates cd,
		      sc_attendance.compensation_event_member_dates md,
		      sc_attendance.compensation_event_members mem
		WHERE a.compensation_comp_date_id = cd.id
		  AND cd.member_date_id = md.id
		  AND md.member_id = mem.id
		  AND mem.event_id = $1
	`, eventID)
	return err
}

// dateUsable ...
func (m CompensationEventModel) dateUsable(ctx context.Context, tx *sql.Tx, userID uuid.UUID, d time.Time, excludeCompDateID *uuid.UUID) (bool, string, error) {
	var hasCheckin int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM sc_attendance.attendances a
		JOIN sc_attendance.attendance_checkins ci ON ci.attendance_id = a.id
		WHERE a.user_id = $1
		  AND a.date = $2::date
	`, userID, d).Scan(&hasCheckin); err != nil {
		return false, "", err
	}
	if hasCheckin > 0 {
		return false, "already_checked_in", nil
	}

	var n int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM sc_attendance.attendances a
		WHERE a.user_id = $1
		  AND a.date = $2::date
		  AND (
		    a.day_status <> 'COMPENSATION'::sc_attendance.day_tag
		    OR a.compensation_comp_date_id IS NULL
		  )
	`, userID, d).Scan(&n); err != nil {
		return false, "", err
	}
	if n > 0 {
		return false, "already_used_by_other_type", nil
	}

	args := []interface{}{userID, d}
	q := `
		SELECT COUNT(1)
		FROM sc_attendance.attendances a
		WHERE a.user_id = $1
		  AND a.date = $2::date
		  AND a.day_status = 'COMPENSATION'::sc_attendance.day_tag
		  AND a.compensation_comp_date_id IS NOT NULL
	`
	if excludeCompDateID != nil && *excludeCompDateID != uuid.Nil {
		q += fmt.Sprintf(" AND a.compensation_comp_date_id <> $%d", len(args)+1)
		args = append(args, *excludeCompDateID)
	}

	var n2 int
	if err := tx.QueryRowContext(ctx, q, args...).Scan(&n2); err != nil {
		return false, "", err
	}
	if n2 > 0 {
		return false, "already_used_by_other_compensation", nil
	}

	return true, "", nil
}

// syncAttendanceApproved ...
func (m CompensationEventModel) syncAttendanceApproved(ctx context.Context, tx *sql.Tx, eventID uuid.UUID) error {
	if err := m.clearAttendanceByEvent(ctx, tx, eventID); err != nil {
		return err
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT
			cd.id,
			mem.user_id,
			e.name,
			ed.event_date,
			cd.compensation_date
		FROM sc_attendance.compensation_event_comp_dates cd
		JOIN sc_attendance.compensation_event_member_dates md ON md.id = cd.member_date_id
		JOIN sc_attendance.compensation_event_dates ed ON ed.id = md.event_date_id
		JOIN sc_attendance.compensation_event_members mem ON mem.id = md.member_id
		JOIN sc_attendance.compensation_events e ON e.id = mem.event_id
		WHERE mem.event_id = $1
		ORDER BY cd.compensation_date
	`, eventID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	type item struct {
		CompDateID       uuid.UUID
		UserID           uuid.UUID
		EventName        string
		EventDate        time.Time
		CompensationDate time.Time
	}

	var items []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.CompDateID, &it.UserID, &it.EventName, &it.EventDate, &it.CompensationDate); err != nil {
			return err
		}
		items = append(items, it)
	}

	for _, it := range items {
		compDate := normalizeDate(it.CompensationDate)

		ok, reason, err := m.dateUsable(ctx, tx, it.UserID, compDate, &it.CompDateID)
		if err != nil {
			return err
		}
		if !ok {
			return DateNotUsableError{
				UserID: it.UserID,
				Date:   compDate,
				Reason: reason,
			}
		}

		var maxSess int
		if err := tx.QueryRowContext(ctx, `
			SELECT COALESCE(MAX(session_no), 0)
			FROM sc_attendance.attendances
			WHERE user_id = $1 AND date = $2::date
		`, it.UserID, compDate).Scan(&maxSess); err != nil {
			return err
		}

		nextSess := 1
		if maxSess > 0 {
			nextSess = maxSess + 1
		}

		note := fmt.Sprintf("%s %s -> %s",
			strings.TrimSpace(it.EventName),
			normalizeDate(it.EventDate).Format("2006-01-02"),
			compDate.Format("2006-01-02"),
		)

		_, err = tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.attendances (
				id,
				user_id,
				date,
				session_no,
				punch_status,
				day_status,
				note,
				compensation_comp_date_id,
				penalty_category,
				penalty_percent,
				created_at,
				updated_at
			)
			VALUES (
				gen_random_uuid(),
				$1,
				$2::date,
				$3,
				'COMPENSATION'::sc_attendance.punch_status,
				'COMPENSATION'::sc_attendance.day_tag,
				$4,
				$5,
				'NONE'::sc_attendance.penalty_category,
				0.00,
				NOW(),
				NOW()
			)
		`, it.UserID, compDate, nextSess, note, it.CompDateID)
		if err != nil {
			return err
		}
	}

	return nil
}

// insertNestedCompensationDates ...
func (m CompensationEventModel) insertNestedCompensationDates(
	ctx context.Context,
	tx *sql.Tx,
	memberDateID uuid.UUID,
	compDates []attpayload.Date,
	note *string,
) error {
	dates := normalizeDates(attpayload.DatesToTimes(compDates))

	for _, d := range dates {
		if d.IsZero() {
			continue
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO sc_attendance.compensation_event_comp_dates (
				id, member_date_id, compensation_date, note, created_at, updated_at
			)
			VALUES (
				gen_random_uuid(),
				$1,
				$2::date,
				$3,
				NOW(),
				NOW()
			)
		`, memberDateID, d, note); err != nil {
			return err
		}
	}

	return nil
}

// replaceEmployeeDraftData ...
func (m CompensationEventModel) replaceEmployeeDraftData(ctx context.Context, tx *sql.Tx, eventID uuid.UUID, form attpayload.CompensationEmployeeCreateForm) error {
	eventDates := normalizeDates(attpayload.DatesToTimes(form.EventDates))
	if len(eventDates) == 0 {
		return errors.New("invalid_payload")
	}

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM sc_attendance.compensation_event_comp_dates
		WHERE member_date_id IN (
			SELECT md.id
			FROM sc_attendance.compensation_event_member_dates md
			JOIN sc_attendance.compensation_event_members mem ON mem.id = md.member_id
			WHERE mem.event_id = $1
		)
	`, eventID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM sc_attendance.compensation_event_members WHERE event_id = $1`, eventID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM sc_attendance.compensation_event_dates WHERE event_id = $1`, eventID); err != nil {
		return err
	}

	dateIDMap := map[string]uuid.UUID{}
	for _, d := range eventDates {
		var eventDateID uuid.UUID
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO sc_attendance.compensation_event_dates (
				id, event_id, event_date, created_at, updated_at
			)
			VALUES (gen_random_uuid(), $1, $2::date, NOW(), NOW())
			RETURNING id
		`, eventID, d).Scan(&eventDateID); err != nil {
			return err
		}
		dateIDMap[normalizeDate(d).Format("2006-01-02")] = eventDateID
	}

	for memberIdx, mem := range form.Members {
		if mem.UserID == uuid.Nil {
			return errors.New("invalid_payload")
		}

		if err := m.resolveUser(ctx, tx, mem.UserID); err != nil {
			return err
		}

		var memberID uuid.UUID
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO sc_attendance.compensation_event_members (
				id, event_id, user_id, job_text, sort_order, created_at, updated_at
			)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, NOW(), NOW())
			RETURNING id
		`, eventID, mem.UserID, mem.JobText, memberIdx+1).Scan(&memberID); err != nil {
			return err
		}

		for dateIdx, dt := range mem.Dates {
			ed := normalizeDate(dt.EventDate.Time)
			if ed.IsZero() {
				return errors.New("invalid_payload")
			}

			eventDateID, ok := dateIDMap[ed.Format("2006-01-02")]
			if !ok {
				return errors.New("event_date_not_found")
			}

			eventBasis := strings.ToUpper(strings.TrimSpace(dt.EventBasis))
			if eventBasis != "DAY" && eventBasis != "HOUR" {
				return errors.New("invalid_event_basis")
			}

			if eventBasis == "HOUR" &&
				(dt.EventStartTime == nil || dt.EventEndTime == nil ||
					strings.TrimSpace(*dt.EventStartTime) == "" ||
					strings.TrimSpace(*dt.EventEndTime) == "") {
				return errors.New("invalid_event_time")
			}

			var startTime *string
			var endTime *string
			if eventBasis == "HOUR" {
				startTime = dt.EventStartTime
				endTime = dt.EventEndTime
			}

			if _, err := tx.ExecContext(ctx, `
				INSERT INTO sc_attendance.compensation_event_member_dates (
					id, member_id, event_date_id,
					event_basis, event_start_time, event_end_time,
					note, sort_order, created_at, updated_at
				)
				VALUES (
					gen_random_uuid(), $1, $2,
					$3::sc_attendance.compensation_basis, $4::time, $5::time,
					$6, $7, NOW(), NOW()
				)
			`, memberID, eventDateID, eventBasis, startTime, endTime, dt.Note, dateIdx+1); err != nil {
				return err
			}
		}
	}

	return nil
}

// replaceDecisionDraftData ...
func (m CompensationEventModel) replaceDecisionDraftData(
	ctx context.Context,
	tx *sql.Tx,
	eventID uuid.UUID,
	eventDates []attpayload.Date,
	members []attpayload.CompensationDecisionMemberItem,
) error {
	normalizedEventDates := normalizeDates(attpayload.DatesToTimes(eventDates))
	if len(normalizedEventDates) == 0 {
		return errors.New("invalid_payload")
	}

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM sc_attendance.compensation_event_comp_dates
		WHERE member_date_id IN (
			SELECT md.id
			FROM sc_attendance.compensation_event_member_dates md
			JOIN sc_attendance.compensation_event_members mem ON mem.id = md.member_id
			WHERE mem.event_id = $1
		)
	`, eventID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM sc_attendance.compensation_event_members WHERE event_id = $1`, eventID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM sc_attendance.compensation_event_dates WHERE event_id = $1`, eventID); err != nil {
		return err
	}

	dateIDMap := map[string]uuid.UUID{}
	for _, d := range normalizedEventDates {
		var eventDateID uuid.UUID
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO sc_attendance.compensation_event_dates (
				id, event_id, event_date, created_at, updated_at
			)
			VALUES (gen_random_uuid(), $1, $2::date, NOW(), NOW())
			RETURNING id
		`, eventID, d).Scan(&eventDateID); err != nil {
			return err
		}
		dateIDMap[normalizeDate(d).Format("2006-01-02")] = eventDateID
	}

	for memberIdx, mem := range members {
		if mem.UserID == uuid.Nil {
			return errors.New("invalid_payload")
		}

		if err := m.resolveUser(ctx, tx, mem.UserID); err != nil {
			return err
		}

		var memberID uuid.UUID
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO sc_attendance.compensation_event_members (
				id, event_id, user_id, job_text, sort_order, created_at, updated_at
			)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, NOW(), NOW())
			RETURNING id
		`, eventID, mem.UserID, mem.JobText, memberIdx+1).Scan(&memberID); err != nil {
			return err
		}

		for dateIdx, dt := range mem.Dates {
			ed := normalizeDate(dt.EventDate.Time)
			if ed.IsZero() {
				return errors.New("invalid_payload")
			}

			eventDateID, ok := dateIDMap[ed.Format("2006-01-02")]
			if !ok {
				return errors.New("event_date_not_found")
			}

			eventBasis := strings.ToUpper(strings.TrimSpace(dt.EventBasis))
			if eventBasis != "DAY" && eventBasis != "HOUR" {
				return errors.New("invalid_event_basis")
			}

			if eventBasis == "HOUR" &&
				(dt.EventStartTime == nil || dt.EventEndTime == nil ||
					strings.TrimSpace(*dt.EventStartTime) == "" ||
					strings.TrimSpace(*dt.EventEndTime) == "") {
				return errors.New("invalid_event_time")
			}

			var startTime *string
			var endTime *string
			if eventBasis == "HOUR" {
				startTime = dt.EventStartTime
				endTime = dt.EventEndTime
			}

			var memberDateID uuid.UUID
			if err := tx.QueryRowContext(ctx, `
				INSERT INTO sc_attendance.compensation_event_member_dates (
					id, member_id, event_date_id,
					event_basis, event_start_time, event_end_time,
					note, sort_order, created_at, updated_at
				)
				VALUES (
					gen_random_uuid(),
					$1,
					$2,
					$3::sc_attendance.compensation_basis,
					$4::time,
					$5::time,
					$6,
					$7,
					NOW(),
					NOW()
				)
				RETURNING id
			`, memberID, eventDateID, eventBasis, startTime, endTime, dt.Note, dateIdx+1).Scan(&memberDateID); err != nil {
				return err
			}

			if err := m.insertNestedCompensationDates(ctx, tx, memberDateID, dt.CompensationDates, dt.CompensationNote); err != nil {
				return err
			}
		}
	}

	return nil
}

// hasOwnerApprovalChanges ...
func hasOwnerApprovalChanges(p attpayload.CompensationOwnerDecisionForm) bool {
	if p.OfficeID != uuid.Nil {
		return true
	}
	if strings.TrimSpace(p.Name) != "" {
		return true
	}
	if p.Description != nil {
		return true
	}
	if len(p.EventDates) > 0 {
		return true
	}
	if len(p.Members) > 0 {
		return true
	}
	return false
}

// hasHRApprovalChanges ...
func hasHRApprovalChanges(p attpayload.CompensationHRDecisionForm) bool {
	if p.OfficeID != uuid.Nil {
		return true
	}
	if strings.TrimSpace(p.Name) != "" {
		return true
	}
	if p.Description != nil {
		return true
	}
	if len(p.EventDates) > 0 {
		return true
	}
	if len(p.Members) > 0 {
		return true
	}
	return false
}

// GetOne ...
func (m CompensationEventModel) GetOne(ctx context.Context, id uuid.UUID) (attresp.CompensationEvent, error) {
	key := utils.DetailKey(CompEventCachePrefixDetail, id)

	var one attresp.CompensationEvent
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := compensationBaseSelect() + `
	WHERE e.id = $1
	LIMIT 1
	`

	var list []attresp.CompensationEvent
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return attresp.CompensationEvent{}, err
	}
	if len(list) == 0 {
		return attresp.CompensationEvent{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m CompensationEventModel) GetAll(ctx context.Context, qy attresp.CompensationEventQuery) (items []attresp.CompensationEventListItem, meta utils.PageMeta, err error) {
	wheres := []string{"1=1"}
	args := []interface{}{}

	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(fmt.Sprintf("e.name ILIKE $%d", len(args)+1), "%"+s+"%")
	}
	if qy.OfficeID != nil && *qy.OfficeID != uuid.Nil {
		add(fmt.Sprintf("e.office_id = $%d", len(args)+1), *qy.OfficeID)
	}
	if qy.FromDate != nil {
		add(fmt.Sprintf("EXISTS (SELECT 1 FROM sc_attendance.compensation_event_dates d WHERE d.event_id=e.id AND d.event_date >= $%d)", len(args)+1), *qy.FromDate)
	}
	if qy.ToDate != nil {
		add(fmt.Sprintf("EXISTS (SELECT 1 FROM sc_attendance.compensation_event_dates d WHERE d.event_id=e.id AND d.event_date <= $%d)", len(args)+1), *qy.ToDate)
	}
	if qy.ActorID != nil && *qy.ActorID != uuid.Nil {
		switch strings.TrimSpace(qy.Scope) {
		case "employee":
			add(fmt.Sprintf("e.submitted_by_id = $%d", len(args)+1), *qy.ActorID)
		case "owner":
			add(fmt.Sprintf("e.owner_id = $%d", len(args)+1), *qy.ActorID)
		case "hr":
			add(fmt.Sprintf("e.hr_id = $%d", len(args)+1), *qy.ActorID)
		}
	}

	m.applyScopeVisibility(qy, &wheres, &args)

	if s := strings.TrimSpace(qy.Status); s != "" {
		add(fmt.Sprintf("e.status::text = $%d", len(args)+1), s)
	}

	ws := " WHERE " + strings.Join(wheres, " AND ")

	listKeyParts := []string{
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.OfficeID),
		utils.TimeOrNil(qy.FromDate),
		utils.TimeOrNil(qy.ToDate),
		strings.TrimSpace(qy.Status),
		strings.TrimSpace(qy.Scope),
		utils.UUIDOrNil(qy.ActorID),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		fmt.Sprint(qy.Page),
		fmt.Sprint(qy.PerPage),
	}

	kList := utils.ListKey(CompEventCachePrefixList, listKeyParts...)
	kCount := utils.CountListKey(CompEventCachePrefixList, listKeyParts...)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `SELECT COUNT(1) FROM sc_attendance.compensation_events e` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page:    qy.Page,
		PerPage: qy.PerPage,
		Sort:    qy.Sort,
		Order:   qy.Order,
	})

	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, map[string]string{
		"name":       "e.name",
		"status":     "e.status",
		"created_at": "e.created_at",
		"updated_at": "e.updated_at",
	}, "e.created_at")

	var cached struct {
		Items []attresp.CompensationEventListItem
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := compensationBaseSelect() + ws + `
	ORDER BY ` + col + ` ` + dir + `
	LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []attresp.CompensationEventListItem
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}
