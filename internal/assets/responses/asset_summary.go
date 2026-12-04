package responses

import "github.com/google/uuid"

// AssetCompanySummaryQuery ...
type AssetCompanySummaryQuery struct {
	Search  string
	Sort    string
	Order   string
	Page    int
	PerPage int
}

// AssetOfficeSummaryQuery ...
type AssetOfficeSummaryQuery struct {
	Search    string
	CompanyID *uuid.UUID
	Sort      string
	Order     string
	Page      int
	PerPage   int
}

// AssetCompanySummary ...
type AssetCompanySummary struct {
	ID            uuid.UUID `db:"id" json:"id"`
	Name          string    `db:"name" json:"name"`
	CategoryCount int       `db:"category_count" json:"category_count"`
	AssetCount    int       `db:"asset_count" json:"asset_count"`
}

// AssetOfficeSummary ...
type AssetOfficeSummary struct {
	ID            uuid.UUID `db:"id" json:"id"`
	CompanyID     uuid.UUID `db:"company_id" json:"company_id"`
	Name          string    `db:"name" json:"name"`
	CategoryCount int       `db:"category_count" json:"category_count"`
	AssetCount    int       `db:"asset_count" json:"asset_count"`
}
