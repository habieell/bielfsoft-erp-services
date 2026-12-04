package models

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
)

// PublicApprovalModel ...
type PublicApprovalModel struct{}

// PublicApprovalFilter ...
type PublicApprovalFilter struct {
	ApprovalID  *uuid.UUID
	RequesterID *uuid.UUID
}

const publicApprovalBaseQuery = `
	SELECT
		ra.id,
		json_build_object(
			'status', ra.status,
			'level', ra.approver_level,
			'note', '',
			'decided_at', ra.decided_at,
			'created_at', ra.created_at,
			'updated_at', ra.updated_at,
			'approver', (
				SELECT row_to_json(au)
				FROM (
					SELECT u.id, u.first_name, u.last_name
					FROM sc_user.users u
					WHERE u.id = ra.approver_id
					LIMIT 1
				) au
			)
		) AS approval,
		json_build_object(
			'id', r.id,
			'kind', r.kind,
			'status', r.status,
			'note', '',
			'start_date', r.start_date,
			'end_date', r.end_date,
			'minutes', r.minutes,
			'is_canceled', r.is_canceled,
			'cancel_reason', '',
			'created_at', r.created_at,
			'updated_at', r.updated_at,
			'requester', (
				SELECT row_to_json(ru)
				FROM (
					SELECT u2.id, u2.first_name, u2.last_name
					FROM sc_user.users u2
					WHERE u2.id = r.requester_id
					LIMIT 1
				) ru
			),
			'type', (
				SELECT row_to_json(rt)
				FROM (
					SELECT t.id, t.kind, t.code, t.name
					FROM sc_attendance.request_types t
					WHERE t.id = r.type_id
					LIMIT 1
				) rt
			)
		) AS request
	FROM sc_attendance.request_approvals ra
	JOIN sc_attendance.requests r ON r.id = ra.request_id
`

const publicApprovalByRequestQuery = `
	SELECT
		r.id,
		json_build_object(
			'status', r.status,
			'level',
				CASE
					WHEN EXISTS (
						SELECT 1
						FROM sc_company.departments d
						WHERE d.supervisor_id = r.requester_id
					) THEN 'SUPERVISOR'
					WHEN EXISTS (
						SELECT 1
						FROM sc_company.departments d
						WHERE d.manager_id = r.requester_id
					) THEN 'MANAGER'
					WHEN EXISTS (
						SELECT 1
						FROM sc_company.departments d
						WHERE d.director_id = r.requester_id
					) THEN 'DIRECTOR'
					ELSE 'EMPLOYEE'
				END,
			'note', '',
			'decided_at', NULL,
			'created_at', r.created_at,
			'updated_at', r.updated_at,
			'approver', (
				SELECT row_to_json(au)
				FROM (
					SELECT u.id, u.first_name, u.last_name
					FROM sc_user.users u
					WHERE u.id = r.requester_id
					LIMIT 1
				) au
			)
		) AS approval,
		json_build_object(
			'id', r.id,
			'kind', r.kind,
			'status', r.status,
			'note', '',
			'start_date', r.start_date,
			'end_date', r.end_date,
			'minutes', r.minutes,
			'is_canceled', r.is_canceled,
			'cancel_reason', '',
			'created_at', r.created_at,
			'updated_at', r.updated_at,
			'requester', (
				SELECT row_to_json(ru)
				FROM (
					SELECT u2.id, u2.first_name, u2.last_name
					FROM sc_user.users u2
					WHERE u2.id = r.requester_id
					LIMIT 1
				) ru
			),
			'type', (
				SELECT row_to_json(rt)
				FROM (
					SELECT t.id, t.kind, t.code, t.name
					FROM sc_attendance.request_types t
					WHERE t.id = r.type_id
					LIMIT 1
				) rt
			)
		) AS request
	FROM sc_attendance.requests r
	WHERE r.id = $1
	LIMIT 1
`

// GetPublicApprovals ...
func (m PublicApprovalModel) GetPublicApprovals(ctx context.Context, filter PublicApprovalFilter) ([]attresp.PublicApproval, error) {
	var results []attresp.PublicApproval

	if filter.ApprovalID == nil && filter.RequesterID == nil {
		return nil, errors.New("no_filter")
	}

	var (
		cacheKey string
		args     []any
	)

	if filter.ApprovalID != nil {
		cacheKey = "public:approval:v2:" + filter.ApprovalID.String()
	} else {
		cacheKey = "public:approval:v2:requester:" + filter.RequesterID.String()
	}

	if rc := db.GetRedis(); rc != nil {
		if cached, err := rc.Get(ctx, cacheKey).Result(); err == nil && cached != "" {
			if err := json.Unmarshal([]byte(cached), &results); err == nil {
				return results, nil
			}
		}
	}

	query := publicApprovalBaseQuery

	if filter.ApprovalID != nil {
		query += " WHERE ra.id = $1"
		args = append(args, *filter.ApprovalID)
	} else {
		query += " WHERE r.requester_id = $1"
		args = append(args, *filter.RequesterID)
	}

	query += " ORDER BY r.created_at DESC, ra.step_order ASC"

	rows, err := db.GetDB().Db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			id           uuid.UUID
			approvalJSON []byte
			requestJSON  []byte
		)

		if err := rows.Scan(&id, &approvalJSON, &requestJSON); err != nil {
			return nil, err
		}

		var item attresp.PublicApproval
		item.ApprovalID = id

		if err := json.Unmarshal(approvalJSON, &item.Approval); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(requestJSON, &item.Request); err != nil {
			return nil, err
		}

		results = append(results, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, errors.New("not_found")
	}

	if rc := db.GetRedis(); rc != nil {
		if b, err := json.Marshal(results); err == nil {
			_ = rc.Set(ctx, cacheKey, b, 10*time.Minute).Err()
		}
	}

	return results, nil
}

// GetPublicApprovalByID ...
func (m PublicApprovalModel) GetPublicApprovalByID(ctx context.Context, id uuid.UUID) (*attresp.PublicApproval, error) {
	var (
		result       attresp.PublicApproval
		approvalJSON []byte
		requestJSON  []byte
	)

	row := db.GetDB().Db.QueryRowContext(ctx, publicApprovalByRequestQuery, id)
	err := row.Scan(&result.ApprovalID, &approvalJSON, &requestJSON)
	if err == nil {
		if err := json.Unmarshal(approvalJSON, &result.Approval); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(requestJSON, &result.Request); err != nil {
			return nil, err
		}
		return &result, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	filter := PublicApprovalFilter{
		ApprovalID: &id,
	}
	list, err := m.GetPublicApprovals(ctx, filter)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, errors.New("not_found")
	}
	return &list[0], nil
}
