package responses

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// DepartmentQuery ...
type DepartmentQuery struct {
	Search   string
	OfficeID *uuid.UUID
	Sort     string
	Order    string
	Page     int
	PerPage  int
}

// Department ...
type Department struct {
	ID           uuid.UUID        `db:"id, primarykey" json:"id"`
	Name         string           `db:"name" json:"name"`
	OfficeID     uuid.UUID        `db:"office_id" json:"-"`
	DirectorID   *uuid.UUID       `db:"director_id" json:"-"`
	ManagerID    *uuid.UUID       `db:"manager_id" json:"-"`
	SupervisorID *uuid.UUID       `db:"supervisor_id" json:"-"`
	Office       *json.RawMessage `db:"office" json:"office"`
	Director     *json.RawMessage `db:"director" json:"director"`
	Manager      *json.RawMessage `db:"manager" json:"manager"`
	Supervisor   *json.RawMessage `db:"supervisor" json:"supervisor"`
	UpdatedAt    time.Time        `db:"updated_at" json:"updated_at"`
	CreatedAt    time.Time        `db:"created_at" json:"created_at"`
}
