package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AssetAssignmentQuery ...
type AssetAssignmentQuery struct {
	Search     string
	AssetID    *uuid.UUID
	UserID     *uuid.UUID
	Status     string
	CompanyID  *uuid.UUID
	OfficeID   *uuid.UUID
	CategoryID *uuid.UUID
	AssignedTo string
	Sort       string
	Order      string
	Page       int
	PerPage    int
}

// AssetAssignment ...
type AssetAssignment struct {
	ID                 uuid.UUID        `db:"id" json:"id"`
	AssetID            uuid.UUID        `db:"asset_id" json:"-"`
	Asset              *json.RawMessage `db:"asset" json:"asset"`
	AssigneeUserID     *uuid.UUID       `db:"assignee_user_id" json:"-"`
	AssigneeUser       *json.RawMessage `db:"assignee_user" json:"assignee_user"`
	AssignedPlace      *string          `db:"assigned_place" json:"assigned_place"`
	AssignedDate       time.Time        `db:"assigned_date" json:"assigned_date"`
	ExpectedReturnDate *time.Time       `db:"expected_return_date" json:"expected_return_date"`
	ReturnedDate       *time.Time       `db:"returned_date" json:"returned_date"`
	Quantity           int              `db:"quantity" json:"quantity"`
	ConditionOnAssign  *string          `db:"condition_on_assign" json:"condition_on_assign"`
	ConditionOnReturn  *string          `db:"condition_on_return" json:"condition_on_return"`
	Status             string           `db:"status" json:"status"`
	Notes              *string          `db:"notes" json:"notes"`
	UpdatedAt          time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt          time.Time        `db:"created_at" json:"created_at"`
}
