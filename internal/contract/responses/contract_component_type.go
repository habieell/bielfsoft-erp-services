package responses

import (
	"time"

	"github.com/google/uuid"
)

// ComponentTypeQuery ...
type ComponentTypeQuery struct {
	Search       string
	GroupCode    string
	DisplayGroup string
	CalcBasis    string
	IsAddition   *bool
	Taxable      *bool
	IsActive     *bool
	Sort         string
	Order        string
	Page         int
	PerPage      int
}

// ComponentType ...
type ComponentType struct {
	ID            uuid.UUID `db:"id,primarykey" json:"id"`
	Code          string    `db:"code" json:"code"`
	Name          string    `db:"name" json:"name"`
	GroupCode     *string   `db:"group_code" json:"group_code"`
	DisplayGroup  *string   `db:"display_group" json:"display_group"`
	DisplayOrder  int       `db:"display_order" json:"display_order"`
	CalcBasis     string    `db:"calc_basis" json:"calc_basis"`
	IsAddition    bool      `db:"is_addition" json:"is_addition"`
	Taxable       bool      `db:"taxable" json:"taxable"`
	IsActive      bool      `db:"is_active" json:"is_active"`
	DefaultAmount *float64  `db:"default_amount" json:"default_amount"`
	CurrencyCode  string    `db:"currency_code" json:"currency_code"`
	Note          *string   `db:"note" json:"note"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}
