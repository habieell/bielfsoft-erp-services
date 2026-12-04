package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type MeetingRoomQuery struct {
	Search   string
	OfficeID *uuid.UUID
	Status   string
	Sort     string
	Order    string
	Page     int
	PerPage  int
}

type MeetingRoom struct {
	ID          uuid.UUID        `db:"id" json:"id"`
	Code        string           `db:"code" json:"code"`
	Name        string           `db:"name" json:"name"`
	Description *string          `db:"description" json:"description"`
	Capacity    *int             `db:"capacity" json:"capacity"`
	Floor       *string          `db:"floor" json:"floor"`
	Status      string           `db:"status" json:"status"`
	Office      *json.RawMessage `db:"office" json:"office"`
	Company     *json.RawMessage `db:"company" json:"company"`
	UpdatedAt   time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt   time.Time        `db:"created_at" json:"created_at"`
}
