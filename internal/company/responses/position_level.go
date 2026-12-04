package responses

import (
	"time"

	"github.com/google/uuid"
)

// PositionLevelQuery ...
type PositionLevelQuery struct {
	Search  string
	Sort    string
	Order   string
	Page    int
	PerPage int
}

// PositionLevel ...
type PositionLevel struct {
	ID          uuid.UUID `db:"id, primarykey" json:"id"`
	Name        string    `db:"name" json:"name"`
	Description *string   `db:"description" json:"description"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}
