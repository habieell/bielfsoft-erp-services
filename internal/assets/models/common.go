package models

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
)

// CompanyExists ...
func CompanyExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var ok bool
	err := db.GetDB().Db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM sc_company.companies WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}

// OfficeExists ...
func OfficeExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var ok bool
	err := db.GetDB().Db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM sc_company.offices WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}

// UserExists ...
func UserExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var ok bool
	err := db.GetDB().Db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM sc_user.users WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}

// CategoryExists ...
func CategoryExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var ok bool
	err := db.GetDB().Db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM sc_assets.asset_categories WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}

// AssetExists ...
func AssetExists(ctx context.Context, id uuid.UUID) (bool, error) {
	var ok bool
	err := db.GetDB().Db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM sc_assets.assets WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}

// GetActiveAssignedQty ...
func GetActiveAssignedQty(ctx context.Context, assetID uuid.UUID) (int, error) {
	var qty sql.NullInt64
	err := db.GetDB().Db.QueryRowContext(ctx, `
SELECT COALESCE(SUM(quantity), 0)
FROM sc_assets.asset_assignments
WHERE asset_id = $1
  AND status = 'ACTIVE'
`, assetID).Scan(&qty)
	if err != nil {
		return 0, err
	}
	return int(qty.Int64), nil
}
