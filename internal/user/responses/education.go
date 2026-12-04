package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// EducationQuery ...
type EducationQuery struct {
	Search  string
	UserID  *uuid.UUID
	Level   string
	Sort    string
	Order   string
	Page    int
	PerPage int
}

// Education ...
type Education struct {
	ID             uuid.UUID        `db:"id, primarykey" json:"id"`
	UserID         uuid.UUID        `db:"user_id" json:"-"`
	User           *json.RawMessage `db:"user" json:"user"`
	Level          string           `db:"level" json:"level"`
	Institution    string           `db:"institution_name" json:"institution"`
	Location       *string          `db:"location" json:"location"`
	Major          *string          `db:"major" json:"major"`
	Title          *string          `db:"title" json:"title"`
	EntryYear      *time.Time       `db:"entry_year" json:"entry_year"`
	GraduationYear *time.Time       `db:"graduation_year" json:"graduation_year"`
	GPA            *string          `db:"grade" json:"gpa"`
	UpdatedAt      time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt      time.Time        `db:"created_at" json:"created_at"`
}
