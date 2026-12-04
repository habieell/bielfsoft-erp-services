package responses

import (
	"time"

	"github.com/google/uuid"
)

// PublicUser ...
type PublicUser struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
	Role  string    `json:"role"`
}

// IDName ...
type IDName struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// PositionLevelAuth ...
type PositionLevelAuth struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// PositionAuth ...
type PositionAuth struct {
	ID    uuid.UUID          `json:"id"`
	Name  string             `json:"name"`
	Level *PositionLevelAuth `json:"level"`
}

// ContractAuth ...
type ContractAuth struct {
	ID         uuid.UUID     `json:"id"`
	Company    IDName        `json:"company"`
	Office     IDName        `json:"office"`
	Department *IDName       `json:"department"`
	Position   *PositionAuth `json:"position"`
	StartDate  time.Time     `json:"start_date"`
	EndDate    *time.Time    `json:"end_date"`
	Status     string        `json:"status"`
}

// AuthLoginResponse ...
type AuthLoginResponse struct {
	AccessToken string        `json:"access_token"`
	User        UserAuth      `json:"user"`
	Contract    *ContractAuth `json:"contract"`
}

// AuthRefreshResponse ...
type AuthRefreshResponse struct {
	AccessToken string        `json:"access_token"`
	User        UserAuth      `json:"user"`
	Contract    *ContractAuth `json:"contract"`
}

// AuthRecord ...
type AuthRecord struct {
	ID        uuid.UUID  `db:"id"         json:"-"`
	Email     string     `db:"email"      json:"-"`
	Password  string     `db:"password"   json:"-"`
	Role      string     `db:"role"       json:"-"`
	IsActive  bool       `db:"is_active"  json:"-"`
	LastLogin *time.Time `db:"last_login" json:"-"`
}

// UserAuth ...
type UserAuth struct {
	ID        uuid.UUID `db:"id, primarykey" json:"id"`
	AuthID    uuid.UUID `db:"auth_id" json:"auth_id"`
	Email     string    `db:"email" json:"email"`
	NIP       string    `db:"nip" json:"nip"`
	FirstName string    `db:"first_name" json:"first_name"`
	LastName  *string   `db:"last_name" json:"last_name"`
	Nickname  *string   `db:"nickname" json:"nickname"`
	PhotoURL  *string   `db:"photo_url" json:"photo_url"`
	Role      string    `db:"role" json:"role"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}
