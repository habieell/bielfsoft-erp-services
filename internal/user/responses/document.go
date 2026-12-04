package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// DocumentQuery ...
type DocumentQuery struct {
	Search       string
	UserID       *uuid.UUID
	DocumentType string
	Sort         string
	Order        string
	Page         int
	PerPage      int
}

// Document ...
type Document struct {
	ID             uuid.UUID        `db:"id, primarykey" json:"id"`
	UserID         uuid.UUID        `db:"user_id" json:"user_id"`
	User           *json.RawMessage `db:"user" json:"user"`
	DocumentType   string           `db:"document_type" json:"document_type"`
	DocumentNumber string           `db:"document_number" json:"document_number"`
	FileURL        *string          `db:"file_url" json:"file_url"`
	UpdatedAt      time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt      time.Time        `db:"created_at" json:"created_at"`
}
