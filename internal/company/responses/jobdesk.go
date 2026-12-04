package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// JobdeskQuery ...
type JobdeskQuery struct {
	Search     string
	PositionID *uuid.UUID
	Sort       string
	Order      string
	Page       int
	PerPage    int
}

// Jobdesk ...
type Jobdesk struct {
	ID         uuid.UUID        `db:"id, primarykey" json:"id"`
	PositionID uuid.UUID        `db:"position_id" json:"-"`
	Position   *json.RawMessage `db:"position" json:"position"`
	Task       string           `db:"task" json:"task"`
	UpdatedAt  time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt  time.Time        `db:"created_at" json:"created_at"`
}
