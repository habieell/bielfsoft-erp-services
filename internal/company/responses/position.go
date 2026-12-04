package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// PositionQuery ...
type PositionQuery struct {
	Search          string
	DepartmentID    *uuid.UUID
	PositionLevelID *uuid.UUID
	Sort            string
	Order           string
	Page            int
	PerPage         int
}

// Position ...
type Position struct {
	ID              uuid.UUID        `db:"id, primarykey" json:"id"`
	Name            string           `db:"name" json:"name"`
	DepartmentID    uuid.UUID        `db:"department_id" json:"-"`
	PositionLevelID uuid.UUID        `db:"position_level_id" json:"-"`
	Department      *json.RawMessage `db:"department" json:"department"`
	PositionLevel   *json.RawMessage `db:"position_level" json:"position_level"`
	Jobdesk         *json.RawMessage `db:"jobdesk" json:"jobdesk"`
	Description     *string          `db:"description" json:"description"`
	UpdatedAt       time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt       time.Time        `db:"created_at" json:"created_at"`
}
