package models

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/book/payloads"
	"example.com/jkerp/erp/backend/internal/book/responses"
	"example.com/jkerp/erp/backend/utils"
)

type MeetingRoomBookModel struct{ Cache utils.Cache }

func NewMeetingRoomBookModel(cache utils.Cache) *MeetingRoomBookModel {
	return &MeetingRoomBookModel{Cache: cache}
}

const (
	MeetingRoomBookPrefixDetail = "meeting_room_booking"
	MeetingRoomBookPrefixList   = "meeting_room_bookings"
)

func parseMeetingRoomDateAndTime(dateStr, timeStr string) (time.Time, error) {
	return time.ParseInLocation(
		"2006-01-02 15:04",
		strings.TrimSpace(dateStr)+" "+strings.TrimSpace(timeStr),
		meetingRoomJakartaLoc(),
	)
}

func (m MeetingRoomBookModel) validateNoOverlap(
	ctx context.Context,
	meetingRoomID uuid.UUID,
	startAt time.Time,
	endAt time.Time,
	excludeID *uuid.UUID,
) error {
	q := `
	SELECT COUNT(1)
	FROM sc_book.meeting_room_bookings b
	WHERE b.meeting_room_id = $1
	  AND b.status = 'BOOKED'
	  AND ($4::uuid IS NULL OR b.id <> $4)
	  AND $2 < b.end_at
	  AND $3 > b.start_at
	`

	var total int
	if err := db.GetDB().Db.QueryRowContext(ctx, q, meetingRoomID, startAt, endAt, excludeID).Scan(&total); err != nil {
		return err
	}
	if total > 0 {
		return fmt.Errorf("booking room overlaps with another booking")
	}
	return nil
}

func (m MeetingRoomBookModel) GetOneBooking(ctx context.Context, id uuid.UUID) (responses.Booking, error) {
	key := utils.DetailKey(MeetingRoomBookPrefixDetail, id)
	var one responses.Booking
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
	SELECT
		b.id,
		b.booking_date,
		b.start_at,
		b.end_at,
		b.title,
		b.agenda,
		b.status::text AS status,
		b.cancel_reason,
		b.canceled_at,
		json_build_object('id', mr.id, 'code', mr.code, 'name', mr.name) AS room,
		CASE
			WHEN o.id IS NULL THEN NULL
			ELSE json_build_object('id', o.id, 'name', o.name)
		END AS office,
		CASE
			WHEN c.id IS NULL THEN NULL
			ELSE json_build_object('id', c.id, 'name', c.name)
		END AS company,
		json_build_object('id', u.id, 'nip', u.nip, 'first_name', u.first_name, 'last_name', u.last_name) AS user,
		CASE
			WHEN cb.id IS NULL THEN NULL
			ELSE json_build_object('id', cb.id, 'nip', cb.nip, 'first_name', cb.first_name, 'last_name', cb.last_name)
		END AS canceled_by,
		b.updated_at,
		b.created_at
	FROM sc_book.meeting_room_bookings b
	JOIN sc_book.meeting_rooms mr ON mr.id = b.meeting_room_id
	LEFT JOIN sc_company.offices o ON o.id = mr.office_id
	LEFT JOIN sc_company.companies c ON c.id = o.company_id
	JOIN sc_user.users u ON u.id = b.user_id
	LEFT JOIN sc_user.users cb ON cb.id = b.canceled_by
	WHERE b.id = $1
	LIMIT 1
	`

	var items []responses.Booking
	if _, err := db.GetDB().Select(&items, q, id); err != nil {
		return responses.Booking{}, err
	}
	if len(items) == 0 {
		return responses.Booking{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, items[0], utils.WithJitter(120*time.Second, 20))
	return items[0], nil
}

func (m MeetingRoomBookModel) GetMonthlyBookings(ctx context.Context, qy responses.BookingMonthlyQuery) ([]responses.MonthlyBookingDay, error) {
	if qy.Month < 1 || qy.Month > 12 {
		return nil, fmt.Errorf("invalid month")
	}
	if qy.Year < 1 {
		return nil, fmt.Errorf("invalid year")
	}

	loc := meetingRoomJakartaLoc()
	start := time.Date(qy.Year, time.Month(qy.Month), 1, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 1, 0)

	wheres := []string{
		"b.booking_date >= $1",
		"b.booking_date < $2",
	}
	args := []interface{}{start, end}

	if qy.MeetingRoomID != nil {
		wheres = append(wheres, fmt.Sprintf("b.meeting_room_id = $%d", len(args)+1))
		args = append(args, *qy.MeetingRoomID)
	}
	if qy.UserID != nil {
		wheres = append(wheres, fmt.Sprintf("b.user_id = $%d", len(args)+1))
		args = append(args, *qy.UserID)
	}
	if s := strings.TrimSpace(qy.Status); s != "" {
		wheres = append(wheres, fmt.Sprintf("b.status = $%d", len(args)+1))
		args = append(args, strings.ToUpper(s))
	}
	if s := strings.TrimSpace(qy.Search); s != "" {
		wheres = append(wheres,
			fmt.Sprintf("(b.title ILIKE $%d OR b.agenda ILIKE $%d OR mr.name ILIKE $%d OR u.first_name ILIKE $%d OR u.last_name ILIKE $%d)",
				len(args)+1, len(args)+2, len(args)+3, len(args)+4, len(args)+5))
		args = append(args, "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%")
	}

	q := `
	SELECT
		b.id,
		b.booking_date,
		b.start_at,
		b.end_at,
		b.title,
		b.agenda,
		b.status::text AS status,
		mr.name AS room_name,
		TRIM(CONCAT(COALESCE(u.first_name, ''), ' ', COALESCE(u.last_name, ''))) AS user_name,
		b.created_at,
		b.updated_at
	FROM sc_book.meeting_room_bookings b
	JOIN sc_book.meeting_rooms mr ON mr.id = b.meeting_room_id
	JOIN sc_user.users u ON u.id = b.user_id
	WHERE ` + strings.Join(wheres, " AND ") + `
	ORDER BY b.booking_date ASC, b.start_at ASC, b.created_at ASC
	`

	type row struct {
		ID          uuid.UUID `db:"id"`
		BookingDate time.Time `db:"booking_date"`
		StartAt     time.Time `db:"start_at"`
		EndAt       time.Time `db:"end_at"`
		Title       string    `db:"title"`
		Agenda      *string   `db:"agenda"`
		Status      string    `db:"status"`
		RoomName    string    `db:"room_name"`
		UserName    string    `db:"user_name"`
		CreatedAt   time.Time `db:"created_at"`
		UpdatedAt   time.Time `db:"updated_at"`
	}

	var rows []row
	if _, err := db.GetDB().Select(&rows, q, args...); err != nil {
		return nil, err
	}

	grouped := map[string][]responses.MonthlyBookingItem{}
	for _, r := range rows {
		key := r.BookingDate.In(loc).Format("2006-01-02")
		grouped[key] = append(grouped[key], responses.MonthlyBookingItem{
			ID:        r.ID,
			Title:     r.Title,
			Agenda:    r.Agenda,
			Status:    r.Status,
			Room:      r.RoomName,
			User:      strings.TrimSpace(r.UserName),
			StartAt:   r.StartAt,
			EndAt:     r.EndAt,
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
		})
	}

	result := make([]responses.MonthlyBookingDay, 0)
	for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		items := grouped[key]
		if items == nil {
			items = []responses.MonthlyBookingItem{}
		}

		result = append(result, responses.MonthlyBookingDay{
			Date:         key,
			Day:          d.Format("Monday"),
			TotalBooking: len(items),
			Items:        items,
		})
	}

	return result, nil
}

func (m MeetingRoomBookModel) CreateBooking(ctx context.Context, userID uuid.UUID, form payloads.CreateMeetingRoomBookForm) (uuid.UUID, error) {
	meetingRoomID, err := uuid.Parse(strings.TrimSpace(form.MeetingRoomID))
	if err != nil {
		return uuid.Nil, err
	}

	bookingDate, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(form.BookingDate), meetingRoomJakartaLoc())
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid booking_date (expect YYYY-MM-DD): %w", err)
	}

	startAt, err := parseMeetingRoomDateAndTime(form.BookingDate, form.StartTime)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid start_time (expect HH:MM): %w", err)
	}

	endAt, err := parseMeetingRoomDateAndTime(form.BookingDate, form.EndTime)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid end_time (expect HH:MM): %w", err)
	}

	if !endAt.After(startAt) {
		return uuid.Nil, fmt.Errorf("end_time must be greater than start_time")
	}

	if err := m.validateNoOverlap(ctx, meetingRoomID, startAt, endAt, nil); err != nil {
		return uuid.Nil, err
	}

	var id uuid.UUID
	if err := db.GetDB().Db.QueryRowContext(
		ctx,
		`
		INSERT INTO sc_book.meeting_room_bookings (
			id, meeting_room_id, user_id, title, agenda, booking_date, start_at, end_at, status, created_at, updated_at
		) VALUES (
			gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, 'BOOKED', NOW(), NOW()
		)
		RETURNING id
		`,
		meetingRoomID,
		userID,
		strings.TrimSpace(form.Title),
		utils.StrPtrTrim(form.Agenda),
		bookingDate.Format("2006-01-02"),
		startAt,
		endAt,
	).Scan(&id); err != nil {
		return uuid.Nil, err
	}

	utils.InvalidateLists(m.Cache, ctx, MeetingRoomBookPrefixList)
	return id, nil
}

func (m MeetingRoomBookModel) UpdateBooking(ctx context.Context, id uuid.UUID, actorUserID uuid.UUID, actorRole string, form payloads.UpdateMeetingRoomBookForm) (int64, error) {
	q := `
	SELECT
		b.id,
		b.meeting_room_id,
		b.user_id,
		b.title,
		b.agenda,
		b.booking_date,
		b.start_at,
		b.end_at
	FROM sc_book.meeting_room_bookings b
	WHERE b.id = $1
	LIMIT 1
	`

	type existingBooking struct {
		ID            uuid.UUID `db:"id"`
		MeetingRoomID uuid.UUID `db:"meeting_room_id"`
		UserID        uuid.UUID `db:"user_id"`
		Title         string    `db:"title"`
		Agenda        *string   `db:"agenda"`
		BookingDate   time.Time `db:"booking_date"`
		StartAt       time.Time `db:"start_at"`
		EndAt         time.Time `db:"end_at"`
	}

	var existing []existingBooking
	if _, err := db.GetDB().Select(&existing, q, id); err != nil {
		return 0, err
	}
	if len(existing) == 0 {
		return 0, sql.ErrNoRows
	}

	item := existing[0]

	role := strings.ToUpper(strings.TrimSpace(actorRole))
	if role != "ADMIN" && role != "HR" && item.UserID != actorUserID {
		return 0, fmt.Errorf("you are not allowed to update this booking")
	}

	meetingRoomID := item.MeetingRoomID
	if form.MeetingRoomID != nil && strings.TrimSpace(*form.MeetingRoomID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*form.MeetingRoomID))
		if err != nil {
			return 0, err
		}
		meetingRoomID = parsed
	}

	bookingDateStr := item.BookingDate.In(meetingRoomJakartaLoc()).Format("2006-01-02")
	if form.BookingDate != nil && strings.TrimSpace(*form.BookingDate) != "" {
		bookingDateStr = strings.TrimSpace(*form.BookingDate)
	}

	startTimeStr := item.StartAt.In(meetingRoomJakartaLoc()).Format("15:04")
	if form.StartTime != nil && strings.TrimSpace(*form.StartTime) != "" {
		startTimeStr = strings.TrimSpace(*form.StartTime)
	}

	endTimeStr := item.EndAt.In(meetingRoomJakartaLoc()).Format("15:04")
	if form.EndTime != nil && strings.TrimSpace(*form.EndTime) != "" {
		endTimeStr = strings.TrimSpace(*form.EndTime)
	}

	bookingDate, err := time.ParseInLocation("2006-01-02", bookingDateStr, meetingRoomJakartaLoc())
	if err != nil {
		return 0, fmt.Errorf("invalid booking_date (expect YYYY-MM-DD): %w", err)
	}

	startAt, err := parseMeetingRoomDateAndTime(bookingDateStr, startTimeStr)
	if err != nil {
		return 0, fmt.Errorf("invalid start_time (expect HH:MM): %w", err)
	}

	endAt, err := parseMeetingRoomDateAndTime(bookingDateStr, endTimeStr)
	if err != nil {
		return 0, fmt.Errorf("invalid end_time (expect HH:MM): %w", err)
	}

	if !endAt.After(startAt) {
		return 0, fmt.Errorf("end_time must be greater than start_time")
	}

	if err := m.validateNoOverlap(ctx, meetingRoomID, startAt, endAt, &id); err != nil {
		return 0, err
	}

	title := item.Title
	if form.Title != nil {
		title = strings.TrimSpace(*form.Title)
	}

	agenda := item.Agenda
	if form.Agenda != nil {
		agenda = utils.StrPtrTrim(form.Agenda)
	}

	res, err := db.GetDB().Db.ExecContext(
		ctx,
		`
		UPDATE sc_book.meeting_room_bookings
		SET meeting_room_id = $1,
			title = $2,
			agenda = $3,
			booking_date = $4,
			start_at = $5,
			end_at = $6,
			updated_at = NOW()
		WHERE id = $7
		`,
		meetingRoomID,
		title,
		agenda,
		bookingDate.Format("2006-01-02"),
		startAt,
		endAt,
		id,
	)
	if err != nil {
		return 0, err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return 0, sql.ErrNoRows
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(MeetingRoomBookPrefixDetail, id))
	utils.InvalidateLists(m.Cache, ctx, MeetingRoomBookPrefixList)
	return rows, nil
}

func (m MeetingRoomBookModel) DeleteBooking(ctx context.Context, id uuid.UUID, actorUserID uuid.UUID, actorRole string) (int64, error) {
	q := `
	SELECT
		b.id,
		b.user_id,
		b.booking_date,
		b.start_at
	FROM sc_book.meeting_room_bookings b
	WHERE b.id = $1
	LIMIT 1
	`

	type existingBooking struct {
		ID          uuid.UUID `db:"id"`
		UserID      uuid.UUID `db:"user_id"`
		BookingDate time.Time `db:"booking_date"`
		StartAt     time.Time `db:"start_at"`
	}

	var existing []existingBooking
	if _, err := db.GetDB().Select(&existing, q, id); err != nil {
		return 0, err
	}
	if len(existing) == 0 {
		return 0, sql.ErrNoRows
	}

	item := existing[0]

	role := strings.ToUpper(strings.TrimSpace(actorRole))
	if role != "ADMIN" && role != "HR" && item.UserID != actorUserID {
		return 0, fmt.Errorf("you are not allowed to delete this booking")
	}

	loc := meetingRoomJakartaLoc()
	now := time.Now().In(loc)

	y, mth, d := item.BookingDate.In(loc).Date()
	h, min, sec := item.StartAt.In(loc).Clock()

	startAtLocal := time.Date(y, mth, d, h, min, sec, item.StartAt.In(loc).Nanosecond(), loc)

	if !now.Before(startAtLocal) {
		return 0, fmt.Errorf("booking cannot be deleted after booking period starts")
	}

	res, err := db.GetDB().Db.ExecContext(
		ctx,
		`DELETE FROM sc_book.meeting_room_bookings WHERE id = $1`,
		id,
	)
	if err != nil {
		return 0, err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return 0, sql.ErrNoRows
	}

	utils.InvalidateDetail(m.Cache, ctx, utils.DetailKey(MeetingRoomBookPrefixDetail, id))
	utils.InvalidateLists(m.Cache, ctx, MeetingRoomBookPrefixList)
	return rows, nil
}
