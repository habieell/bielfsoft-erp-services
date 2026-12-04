package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ContactQuery ...
type ContactQuery struct {
	Search  string
	UserID  *uuid.UUID
	Sort    string
	Order   string
	Page    int
	PerPage int
}

// Contact ...
type Contact struct {
	ID                uuid.UUID        `db:"id, primarykey" json:"id"`
	UserID            uuid.UUID        `db:"user_id" json:"-"`
	User              *json.RawMessage `db:"user" json:"user"`
	PrimaryMail       *string          `db:"primary_mail" json:"primary_mail"`
	SecondaryMail     *string          `db:"secondary_mail" json:"secondary_mail"`
	PrimaryPhone      *string          `db:"primary_phone" json:"primary_phone"`
	SecondaryPhone    *string          `db:"secondary_phone" json:"secondary_phone"`
	HomePhone         *string          `db:"home_phone" json:"home_phone"`
	EmergencyContact1 *string          `db:"emergency_contact_1" json:"emergency_contact_1"`
	EmergencyContact2 *string          `db:"emergency_contact_2" json:"emergency_contact_2"`
	EmergencyContact3 *string          `db:"emergency_contact_3" json:"emergency_contact_3"`
	UpdatedAt         time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt         time.Time        `db:"created_at" json:"created_at"`
}
