package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// FamilyQuery ...
type FamilyQuery struct {
	Search             string
	UserID             *uuid.UUID
	Relation           string
	IsDependent        *bool
	BirthFrom          *string
	BirthTo            *string
	Gender             string
	LastEducationLevel string
	LastEducationMajor string
	Occupation         string
	Position           string
	Sort               string
	Order              string
	Page               int
	PerPage            int
}

// Family ...
type Family struct {
	ID                 uuid.UUID        `db:"id, primarykey" json:"id"`
	UserID             uuid.UUID        `db:"user_id" json:"-"`
	User               *json.RawMessage `db:"user" json:"user"`
	OrderNo            int              `db:"order_no" json:"order_no"`
	Relation           string           `db:"relation" json:"relation"`
	Name               string           `db:"name" json:"name"`
	BirthDate          *time.Time       `db:"birth_date" json:"birth_date"`
	MaritalDate        *time.Time       `db:"marital_date" json:"marital_date"`
	Gender             *string          `db:"gender" json:"gender"`
	Phone              *string          `db:"phone" json:"phone"`
	LastEducationLevel *string          `db:"last_education_level" json:"last_education_level"`
	LastEducationMajor *string          `db:"last_education_major" json:"last_education_major"`
	Occupation         *string          `db:"occupation" json:"occupation"`
	Position           *string          `db:"position" json:"position"`
	IsDependent        bool             `db:"is_dependent" json:"is_dependent"`
	UpdatedAt          time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt          time.Time        `db:"created_at" json:"created_at"`
}
