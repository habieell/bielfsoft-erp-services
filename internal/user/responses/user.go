package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// UserQuery ...
type UserQuery struct {
	Search        string
	CompanyID     *uuid.UUID
	OfficeID      *uuid.UUID
	DepartmentID  *uuid.UUID
	PositionID    *uuid.UUID
	Gender        string
	BloodType     string
	MaritalStatus string
	Sort          string
	Order         string
	Page          int
	PerPage       int
}

// User ...
type User struct {
	ID            uuid.UUID  `db:"id, primarykey" json:"id"`
	NIP           string     `db:"nip" json:"nip"`
	FirstName     string     `db:"first_name" json:"first_name"`
	LastName      *string    `db:"last_name" json:"last_name"`
	Nickname      *string    `db:"nickname" json:"nickname"`
	Gender        *string    `db:"gender" json:"gender"`
	BirthPlace    *string    `db:"birth_place" json:"birth_place"`
	BirthDate     *time.Time `db:"birth_date" json:"birth_date"`
	BloodType     *string    `db:"blood_type" json:"blood_type"`
	Height        *int       `db:"height" json:"height"`
	Weight        *int       `db:"weight" json:"weight"`
	PhotoURL      *string    `db:"photo_url" json:"photo_url"`
	MaritalStatus string     `db:"marital_status" json:"marital_status"`

	Auth          *json.RawMessage `db:"auth" json:"auth"`
	Contract      *json.RawMessage `db:"contract" json:"contract"`
	Company       *json.RawMessage `db:"company" json:"company"`
	Office        *json.RawMessage `db:"office" json:"office"`
	Department    *json.RawMessage `db:"department" json:"department"`
	Position      *json.RawMessage `db:"position" json:"position"`
	PositionLevel *json.RawMessage `db:"position_level" json:"position_level"`
	WorkSchedule  *json.RawMessage `db:"work_schedule" json:"work_schedule"`

	Contacts   *json.RawMessage `db:"contacts" json:"contacts"`
	Addresses  *json.RawMessage `db:"addresses" json:"addresses"`
	Educations *json.RawMessage `db:"educations" json:"educations"`
	Documents  *json.RawMessage `db:"documents" json:"documents"`
	Families   *json.RawMessage `db:"families" json:"families"`

	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// UserByEmployee ...
type UserByEmployee struct {
	ID        uuid.UUID `db:"id, primarykey" json:"id"`
	NIP       string    `db:"nip" json:"nip"`
	FirstName string    `db:"first_name" json:"first_name"`
	LastName  *string   `db:"last_name" json:"last_name"`
	Nickname  *string   `db:"nickname" json:"nickname"`
	Gender    *string   `db:"gender" json:"gender"`
	PhotoURL  *string   `db:"photo_url" json:"photo_url"`
	Role      *string   `db:"role" json:"role"`

	Company       *json.RawMessage `db:"company" json:"company"`
	Office        *json.RawMessage `db:"office" json:"office"`
	Department    *json.RawMessage `db:"department" json:"department"`
	Position      *json.RawMessage `db:"position" json:"position"`
	PositionLevel *json.RawMessage `db:"position_level" json:"position_level"`

	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}
