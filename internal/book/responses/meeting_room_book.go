package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type BookingMonthlyQuery struct {
	MeetingRoomID *uuid.UUID
	UserID        *uuid.UUID
	Status        string
	Search        string
	Month         int
	Year          int
}

type Booking struct {
	ID           uuid.UUID        `db:"id" json:"id"`
	BookingDate  time.Time        `db:"booking_date" json:"booking_date"`
	StartAt      time.Time        `db:"start_at" json:"start_at"`
	EndAt        time.Time        `db:"end_at" json:"end_at"`
	Title        string           `db:"title" json:"title"`
	Agenda       *string          `db:"agenda" json:"agenda"`
	Status       string           `db:"status" json:"status"`
	CancelReason *string          `db:"cancel_reason" json:"cancel_reason"`
	CanceledAt   *time.Time       `db:"canceled_at" json:"canceled_at"`
	Room         *json.RawMessage `db:"room" json:"room"`
	Office       *json.RawMessage `db:"office" json:"office"`
	Company      *json.RawMessage `db:"company" json:"company"`
	User         *json.RawMessage `db:"user" json:"user"`
	CanceledBy   *json.RawMessage `db:"canceled_by" json:"canceled_by"`
	UpdatedAt    time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt    time.Time        `db:"created_at" json:"created_at"`
}

type MonthlyBookingItem struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Agenda    *string   `json:"agenda"`
	Status    string    `json:"status"`
	Room      string    `json:"room"`
	User      string    `json:"user"`
	StartAt   time.Time `json:"start_at"`
	EndAt     time.Time `json:"end_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MonthlyBookingDay struct {
	Date         string               `json:"date"`
	Day          string               `json:"day"`
	TotalBooking int                  `json:"total_booking"`
	Items        []MonthlyBookingItem `json:"items"`
}
