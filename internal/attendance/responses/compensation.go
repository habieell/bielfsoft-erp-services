package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// CompensationEventQuery ...
type CompensationEventQuery struct {
	Search   string
	OfficeID *uuid.UUID
	FromDate *time.Time
	ToDate   *time.Time
	Status   string
	Scope    string
	ActorID  *uuid.UUID
	Sort     string
	Order    string
	Page     int
	PerPage  int
}

// CompensationEventListItem ...
type CompensationEventListItem struct {
	ID          uuid.UUID `db:"id" json:"id"`
	OfficeID    uuid.UUID `db:"office_id" json:"office_id"`
	Name        string    `db:"name" json:"name"`
	Description *string   `db:"description" json:"description"`
	Status      string    `db:"status" json:"status"`

	Office      *json.RawMessage `db:"office" json:"office"`
	Company     *json.RawMessage `db:"company" json:"company"`
	SubmittedBy *json.RawMessage `db:"submitted_by" json:"submitted_by"`
	Owner       *json.RawMessage `db:"owner" json:"owner"`
	HR          *json.RawMessage `db:"hr" json:"hr"`
	Reject      *json.RawMessage `db:"reject" json:"reject"`
	Dates       *json.RawMessage `db:"dates" json:"dates"`
	Members     *json.RawMessage `db:"members" json:"members"`

	MemberCount int       `db:"member_count" json:"member_count"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

// CompensationEvent ...
type CompensationEvent = CompensationEventListItem
