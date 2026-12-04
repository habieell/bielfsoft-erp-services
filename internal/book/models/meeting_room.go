package models

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/book/payloads"
	"example.com/jkerp/erp/backend/internal/book/responses"
	"example.com/jkerp/erp/backend/utils"
)

type MeetingRoomModel struct{ Cache utils.Cache }

func NewMeetingRoomModel(cache utils.Cache) *MeetingRoomModel {
	return &MeetingRoomModel{Cache: cache}
}

const (
	MeetingRoomPrefixDetail = "meeting_room"
	MeetingRoomPrefixList   = "meeting_rooms"
)

var sortMeetingRoomCols = map[string]string{
	"code":       "mr.code",
	"name":       "mr.name",
	"status":     "mr.status",
	"created_at": "mr.created_at",
	"updated_at": "mr.updated_at",
}

func (m MeetingRoomModel) GetOneRoom(ctx context.Context, id uuid.UUID) (responses.MeetingRoom, error) {
	key := utils.DetailKey(MeetingRoomPrefixDetail, id)
	var one responses.MeetingRoom
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
	SELECT
		mr.id,
		mr.code,
		mr.name,
		mr.description,
		mr.capacity,
		mr.floor,
		mr.status::text AS status,
		CASE
			WHEN o.id IS NULL THEN NULL
			ELSE json_build_object('id', o.id, 'name', o.name)
		END AS office,
		CASE
			WHEN c.id IS NULL THEN NULL
			ELSE json_build_object('id', c.id, 'name', c.name)
		END AS company,
		mr.updated_at,
		mr.created_at
	FROM sc_book.meeting_rooms mr
	LEFT JOIN sc_company.offices o ON o.id = mr.office_id
	LEFT JOIN sc_company.companies c ON c.id = o.company_id
	WHERE mr.id = $1
	LIMIT 1
	`

	var items []responses.MeetingRoom
	if _, err := db.GetDB().Select(&items, q, id); err != nil {
		return responses.MeetingRoom{}, err
	}
	if len(items) == 0 {
		return responses.MeetingRoom{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, items[0], utils.WithJitter(120*time.Second, 20))
	return items[0], nil
}

func (m MeetingRoomModel) GetAllRooms(ctx context.Context, qy responses.MeetingRoomQuery) (items []responses.MeetingRoom, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(qy.Search); s != "" {
		add(
			fmt.Sprintf("(mr.code ILIKE $%d OR mr.name ILIKE $%d)", len(args)+1, len(args)+2),
			"%"+s+"%", "%"+s+"%",
		)
	}
	if qy.OfficeID != nil {
		add(fmt.Sprintf("mr.office_id = $%d", len(args)+1), *qy.OfficeID)
	}
	if s := strings.TrimSpace(qy.Status); s != "" {
		add(fmt.Sprintf("mr.status = $%d", len(args)+1), strings.ToUpper(s))
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	kList := utils.ListKey(
		MeetingRoomPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.OfficeID),
		strings.ToUpper(strings.TrimSpace(qy.Status)),
		strings.ToLower(strings.TrimSpace(qy.Sort)),
		strings.ToLower(strings.TrimSpace(qy.Order)),
		strconv.Itoa(qy.Page),
		strconv.Itoa(qy.PerPage),
	)
	kCount := utils.CountListKey(
		MeetingRoomPrefixList,
		strings.TrimSpace(qy.Search),
		utils.UUIDOrNil(qy.OfficeID),
		strings.ToUpper(strings.TrimSpace(qy.Status)),
	)

	baseFrom := `
	FROM sc_book.meeting_rooms mr
	LEFT JOIN sc_company.offices o ON o.id = mr.office_id
	LEFT JOIN sc_company.companies c ON c.id = o.company_id
	`

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := "SELECT COUNT(1) FROM (SELECT mr.id " + baseFrom + ws + ") x"
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	noPagination := qy.Page <= 0 && qy.PerPage <= 0
	page := qy.Page
	perPage := qy.PerPage
	if noPagination {
		page = 1
		if total > 0 {
			perPage = int(total)
		} else {
			perPage = 1
		}
	}

	limit, offset, meta := utils.Paginate(
		total,
		utils.PageParams{
			Page:    page,
			PerPage: perPage,
			Sort:    qy.Sort,
			Order:   qy.Order,
		},
	)

	col, dir := utils.NormalizeSort(qy.Sort, qy.Order, sortMeetingRoomCols, "mr.created_at")

	var cached struct {
		Items []responses.MeetingRoom
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	selectCols := `
		mr.id,
		mr.code,
		mr.name,
		mr.description,
		mr.capacity,
		mr.floor,
		mr.status::text AS status,
		CASE
			WHEN o.id IS NULL THEN NULL
			ELSE json_build_object('id', o.id, 'name', o.name)
		END AS office,
		CASE
			WHEN c.id IS NULL THEN NULL
			ELSE json_build_object('id', c.id, 'name', c.name)
		END AS company,
		mr.updated_at,
		mr.created_at
	`

	sqlList := "SELECT " + selectCols + baseFrom + ws + " ORDER BY " + col + " " + dir
	if !noPagination {
		sqlList += " LIMIT " + fmt.Sprint(limit) + " OFFSET " + fmt.Sprint(offset)
	}

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []responses.MeetingRoom
		Meta  utils.PageMeta
	}{Items: items, Meta: meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}

func (m MeetingRoomModel) CreateRoom(ctx context.Context, form payloads.CreateMeetingRoomForm) (uuid.UUID, error) {
	var officeID *uuid.UUID
	if form.OfficeID != nil && strings.TrimSpace(*form.OfficeID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(*form.OfficeID))
		if err != nil {
			return uuid.Nil, err
		}
		officeID = &id
	}

	status := "ACTIVE"
	if form.Status != nil && strings.TrimSpace(*form.Status) != "" {
		status = strings.ToUpper(strings.TrimSpace(*form.Status))
	}

	var id uuid.UUID
	if err := db.GetDB().Db.QueryRowContext(
		ctx,
		`
		INSERT INTO sc_book.meeting_rooms (
			id, office_id, code, name, description, capacity, floor, status, created_at, updated_at
		) VALUES (
			gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, NOW(), NOW()
		)
		RETURNING id
		`,
		officeID,
		strings.TrimSpace(form.Code),
		strings.TrimSpace(form.Name),
		utils.StrPtrTrim(form.Description),
		form.Capacity,
		utils.StrPtrTrim(form.Floor),
		status,
	).Scan(&id); err != nil {
		return uuid.Nil, err
	}

	utils.InvalidateLists(m.Cache, ctx, MeetingRoomPrefixList)
	return id, nil
}

func (m MeetingRoomModel) UpdateRoom(ctx context.Context, id uuid.UUID, form payloads.UpdateMeetingRoomForm) (int64, error) {
	var officeID interface{}

	if form.OfficeID == nil {
		officeID = nil
	} else {
		raw := strings.TrimSpace(*form.OfficeID)
		if raw == "" {
			officeID = nil
		} else {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				return 0, fmt.Errorf("invalid office_id")
			}
			officeID = parsed
		}
	}

	res, err := db.GetDB().Db.ExecContext(
		ctx,
		`
		UPDATE sc_book.meeting_rooms
		SET office_id = $1,
			code = $2,
			name = $3,
			description = $4,
			capacity = $5,
			floor = $6,
			status = $7,
			updated_at = NOW()
		WHERE id = $8
		`,
		officeID,
		strings.TrimSpace(form.Code),
		strings.TrimSpace(form.Name),
		utils.StrPtrTrim(form.Description),
		form.Capacity,
		utils.StrPtrTrim(form.Floor),
		strings.ToUpper(strings.TrimSpace(form.Status)),
		id,
	)
	if err != nil {
		return 0, err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return 0, sql.ErrNoRows
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(MeetingRoomPrefixDetail, id))
	utils.InvalidateLists(m.Cache, ctx, MeetingRoomPrefixList)
	return rows, nil
}

func (m MeetingRoomModel) DeleteRoom(ctx context.Context, id uuid.UUID) (int64, error) {
	res, err := db.GetDB().Db.ExecContext(ctx, `DELETE FROM sc_book.meeting_rooms WHERE id = $1`, id)
	if err != nil {
		return 0, err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return 0, sql.ErrNoRows
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(MeetingRoomPrefixDetail, id))
	utils.InvalidateLists(m.Cache, ctx, MeetingRoomPrefixList)
	return rows, nil
}
