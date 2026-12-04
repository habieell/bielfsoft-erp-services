package responses

import (
	"time"

	"github.com/google/uuid"
)

// RequestTypeQuery ...
type RequestTypeQuery struct {
	Search  string
	Kind    string
	Sort    string
	Order   string
	Page    int
	PerPage int
}

// RequestType ...
type RequestType struct {
	ID         uuid.UUID `db:"id, primarykey" json:"id"`
	Kind       string    `db:"kind" json:"kind"`
	Code       string    `db:"code" json:"code"`
	Name       string    `db:"name" json:"name"`
	MaxDays    *int      `db:"max_days" json:"max_days"`
	MaxMinutes *int      `db:"max_minutes" json:"max_minutes"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
}
