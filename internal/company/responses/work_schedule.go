package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// WorkScheduleQuery ...
type WorkScheduleQuery struct {
	Search  string
	Sort    string
	Order   string
	Page    int
	PerPage int
}

// WorkSchedule ...
type WorkSchedule struct {
	ID        uuid.UUID        `db:"id, primarykey" json:"id"`
	Name      string           `db:"name" json:"name"`
	Days      *json.RawMessage `db:"days" json:"days"`
	UpdatedAt time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt time.Time        `db:"created_at" json:"created_at"`
}
