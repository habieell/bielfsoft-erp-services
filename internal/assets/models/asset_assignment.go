package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	assetpayload "example.com/jkerp/erp/backend/internal/assets/payloads"
	assetresp "example.com/jkerp/erp/backend/internal/assets/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AssetAssignmentModel ...
type AssetAssignmentModel struct{ Cache utils.Cache }

// NewAssetAssignmentModel ...
func NewAssetAssignmentModel(cache utils.Cache) *AssetAssignmentModel {
	return &AssetAssignmentModel{Cache: cache}
}

const (
	assetAssignmentPrefixDetail = "asset_assignment"
	assetAssignmentPrefixList   = "asset_assignments"
)

var sortAssetAssignmentCols = map[string]string{
	"assigned_date": "aa.assigned_date",
	"returned_date": "aa.returned_date",
	"status":        "aa.status",
	"created_at":    "aa.created_at",
	"updated_at":    "aa.updated_at",
}

// GetOne ...
func (m AssetAssignmentModel) GetOne(ctx context.Context, id uuid.UUID) (assetresp.AssetAssignment, error) {
	key := utils.DetailKey(assetAssignmentPrefixDetail, id)

	var one assetresp.AssetAssignment
	if ok, _ := m.Cache.GetJSON(ctx, key, &one); ok && one.ID != uuid.Nil {
		return one, nil
	}

	q := `
SELECT
  aa.id,
  aa.asset_id,
  aa.assignee_user_id,
  aa.assigned_place,
  aa.assigned_date,
  aa.expected_return_date,
  aa.returned_date,
  aa.quantity,
  aa.condition_on_assign,
  aa.condition_on_return,
  aa.status,
  aa.notes,
  aa.updated_at,
  aa.created_at,
  json_build_object('id', a.id, 'asset_code', a.asset_code, 'name', a.name, 'tracking_mode', a.tracking_mode) AS asset,
  CASE
    WHEN u.id IS NULL THEN NULL
    ELSE json_build_object('id', u.id, 'nip', u.nip, 'first_name', u.first_name, 'last_name', u.last_name)
  END AS assignee_user
FROM sc_assets.asset_assignments aa
JOIN sc_assets.assets a ON a.id = aa.asset_id
LEFT JOIN sc_user.users u ON u.id = aa.assignee_user_id
WHERE aa.id = $1
LIMIT 1`

	var list []assetresp.AssetAssignment
	if _, err := db.GetDB().Select(&list, q, id); err != nil {
		return assetresp.AssetAssignment{}, err
	}
	if len(list) == 0 {
		return assetresp.AssetAssignment{}, sql.ErrNoRows
	}

	_ = m.Cache.SetJSON(ctx, key, list[0], utils.WithJitter(120*time.Second, 20))
	return list[0], nil
}

// GetAll ...
func (m AssetAssignmentModel) GetAll(ctx context.Context, q assetresp.AssetAssignmentQuery) (items []assetresp.AssetAssignment, meta utils.PageMeta, err error) {
	wheres := []string{}
	args := []interface{}{}
	add := func(expr string, vals ...interface{}) {
		wheres = append(wheres, expr)
		args = append(args, vals...)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		add(
			fmt.Sprintf("(a.asset_code ILIKE $%d OR a.name ILIKE $%d OR COALESCE(aa.assigned_place, '') ILIKE $%d OR COALESCE(aa.notes, '') ILIKE $%d)", len(args)+1, len(args)+2, len(args)+3, len(args)+4),
			"%"+s+"%", "%"+s+"%", "%"+s+"%", "%"+s+"%",
		)
	}
	if q.AssetID != nil {
		add(fmt.Sprintf("aa.asset_id = $%d", len(args)+1), *q.AssetID)
	}
	if q.UserID != nil {
		add(fmt.Sprintf("aa.assignee_user_id = $%d", len(args)+1), *q.UserID)
	}
	if q.CompanyID != nil {
		add(fmt.Sprintf("cat.company_id = $%d", len(args)+1), *q.CompanyID)
	}
	if q.OfficeID != nil {
		add(fmt.Sprintf("cat.office_id = $%d", len(args)+1), *q.OfficeID)
	}
	if q.CategoryID != nil {
		add(fmt.Sprintf("a.category_id = $%d", len(args)+1), *q.CategoryID)
	}
	if s := strings.TrimSpace(q.Status); s != "" {
		add(fmt.Sprintf("aa.status = $%d", len(args)+1), strings.ToUpper(s))
	}
	if s := strings.TrimSpace(q.AssignedTo); s != "" {
		add(fmt.Sprintf("COALESCE(aa.assigned_place, '') ILIKE $%d", len(args)+1), "%"+s+"%")
	}

	ws := ""
	if len(wheres) > 0 {
		ws = " WHERE " + strings.Join(wheres, " AND ")
	}

	noPagination := q.Page <= 0 && q.PerPage <= 0

	kList := utils.ListKey(
		assetAssignmentPrefixList,
		strings.TrimSpace(q.Search),
		utils.UUIDOrNil(q.AssetID),
		utils.UUIDOrNil(q.UserID),
		utils.UUIDOrNil(q.CompanyID),
		utils.UUIDOrNil(q.OfficeID),
		utils.UUIDOrNil(q.CategoryID),
		strings.ToUpper(strings.TrimSpace(q.Status)),
		strings.TrimSpace(q.AssignedTo),
		strings.ToLower(strings.TrimSpace(q.Sort)),
		strings.ToLower(strings.TrimSpace(q.Order)),
		strconv.Itoa(q.Page),
		strconv.Itoa(q.PerPage),
	)
	kCount := utils.CountListKey(
		assetAssignmentPrefixList,
		strings.TrimSpace(q.Search),
		utils.UUIDOrNil(q.AssetID),
		utils.UUIDOrNil(q.UserID),
		utils.UUIDOrNil(q.CompanyID),
		utils.UUIDOrNil(q.OfficeID),
		utils.UUIDOrNil(q.CategoryID),
		strings.ToUpper(strings.TrimSpace(q.Status)),
		strings.TrimSpace(q.AssignedTo),
	)

	var total int64
	if ok, _ := m.Cache.GetJSON(ctx, kCount, &total); !ok {
		sqlCount := `
SELECT COUNT(1)
FROM sc_assets.asset_assignments aa
JOIN sc_assets.assets a ON a.id = aa.asset_id
JOIN sc_assets.asset_categories cat ON cat.id = a.category_id
` + ws
		if err = db.GetDB().Db.QueryRowContext(ctx, sqlCount, args...).Scan(&total); err != nil {
			return nil, meta, err
		}
		_ = m.Cache.SetJSON(ctx, kCount, total, utils.WithJitter(45*time.Second, 10))
	}

	page := q.Page
	perPage := q.PerPage
	if noPagination {
		page = 1
		if total > 0 {
			perPage = int(total)
		} else {
			perPage = 1
		}
	}

	limit, offset, meta := utils.Paginate(total, utils.PageParams{
		Page:    page,
		PerPage: perPage,
		Sort:    q.Sort,
		Order:   q.Order,
	})
	col, dir := utils.NormalizeSort(q.Sort, q.Order, sortAssetAssignmentCols, "aa.created_at")

	var cached struct {
		Items []assetresp.AssetAssignment
		Meta  utils.PageMeta
	}
	if ok, _ := m.Cache.GetJSON(ctx, kList, &cached); ok {
		return cached.Items, cached.Meta, nil
	}

	sqlList := `
SELECT
  aa.id,
  aa.asset_id,
  aa.assignee_user_id,
  aa.assigned_place,
  aa.assigned_date,
  aa.expected_return_date,
  aa.returned_date,
  aa.quantity,
  aa.condition_on_assign,
  aa.condition_on_return,
  aa.status,
  aa.notes,
  aa.updated_at,
  aa.created_at,
  json_build_object('id', a.id, 'asset_code', a.asset_code, 'name', a.name, 'tracking_mode', a.tracking_mode) AS asset,
  CASE
    WHEN u.id IS NULL THEN NULL
    ELSE json_build_object('id', u.id, 'nip', u.nip, 'first_name', u.first_name, 'last_name', u.last_name)
  END AS assignee_user
FROM sc_assets.asset_assignments aa
JOIN sc_assets.assets a ON a.id = aa.asset_id
JOIN sc_assets.asset_categories cat ON cat.id = a.category_id
LEFT JOIN sc_user.users u ON u.id = aa.assignee_user_id
` + ws + `
ORDER BY ` + col + ` ` + dir

	if !noPagination {
		sqlList += ` LIMIT ` + fmt.Sprint(limit) + ` OFFSET ` + fmt.Sprint(offset)
	}

	if _, err = db.GetDB().Select(&items, sqlList, args...); err != nil {
		return nil, meta, err
	}

	_ = m.Cache.SetJSON(ctx, kList, struct {
		Items []assetresp.AssetAssignment
		Meta  utils.PageMeta
	}{items, meta}, utils.WithJitter(30*time.Second, 10))

	return items, meta, nil
}

// Create ...
func (m AssetAssignmentModel) Create(ctx context.Context, form assetpayload.CreateAssetAssignmentForm) (uuid.UUID, error) {
	if form.AssigneeUserID == nil && (form.AssignedPlace == nil || strings.TrimSpace(*form.AssignedPlace) == "") {
		return uuid.Nil, errors.New("assignment_target_required")
	}

	assignedDate, err := time.Parse("2006-01-02", strings.TrimSpace(form.AssignedDate))
	if err != nil {
		return uuid.Nil, errors.New("invalid_assigned_date")
	}

	var expectedReturnDate *time.Time
	if form.ExpectedReturnDate != nil && strings.TrimSpace(*form.ExpectedReturnDate) != "" {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(*form.ExpectedReturnDate))
		if err != nil {
			return uuid.Nil, errors.New("invalid_expected_return_date")
		}
		expectedReturnDate = &t
	}

	var trackingMode, condition string
	var quantityTotal int
	err = db.GetDB().Db.QueryRowContext(ctx, `
SELECT tracking_mode, condition, quantity_total
FROM sc_assets.assets
WHERE id = $1
LIMIT 1
`, form.AssetID).Scan(&trackingMode, &condition, &quantityTotal)
	if err != nil {
		if err == sql.ErrNoRows {
			return uuid.Nil, errors.New("asset_not_found")
		}
		return uuid.Nil, err
	}

	if condition == "DAMAGED" || condition == "UNDER_REPAIR" {
		return uuid.Nil, errors.New("asset_unavailable")
	}

	activeAssigned, err := GetActiveAssignedQty(ctx, form.AssetID)
	if err != nil {
		return uuid.Nil, err
	}
	available := quantityTotal - activeAssigned

	if trackingMode == "PER_UNIT" && form.Quantity != 1 {
		return uuid.Nil, errors.New("per_unit_assignment_quantity_must_be_one")
	}
	if available < form.Quantity {
		return uuid.Nil, errors.New("asset_unavailable")
	}

	var id uuid.UUID
	err = db.GetDB().Db.QueryRowContext(ctx, `
INSERT INTO sc_assets.asset_assignments (
  asset_id,
  assignee_user_id,
  assigned_place,
  assigned_date,
  expected_return_date,
  quantity,
  condition_on_assign,
  status,
  notes
)
VALUES ($1,$2,$3,$4,$5,$6,$7,'ACTIVE',$8)
RETURNING id
`,
		form.AssetID,
		form.AssigneeUserID,
		utils.StrPtrTrim(form.AssignedPlace),
		assignedDate,
		expectedReturnDate,
		form.Quantity,
		utils.StrPtrTrim(form.ConditionOnAssign),
		utils.StrPtrTrim(form.Notes),
	).Scan(&id)
	if err != nil {
		return uuid.Nil, err
	}

	return id, nil
}

// Update ...
func (m AssetAssignmentModel) Update(ctx context.Context, id uuid.UUID, form assetpayload.UpdateAssetAssignmentForm) (int64, error) {
	current, err := m.GetOne(ctx, id)
	if err != nil {
		return 0, err
	}
	if current.Status != "ACTIVE" {
		return 0, errors.New("assignment_not_active")
	}

	newAssigneeUserID := current.AssigneeUserID
	if form.AssigneeUserID != nil {
		newAssigneeUserID = form.AssigneeUserID
	}
	newAssignedPlace := current.AssignedPlace
	if form.AssignedPlace != nil {
		trimmed := strings.TrimSpace(*form.AssignedPlace)
		newAssignedPlace = &trimmed
	}
	if newAssigneeUserID == nil && (newAssignedPlace == nil || strings.TrimSpace(*newAssignedPlace) == "") {
		return 0, errors.New("assignment_target_required")
	}

	var assignedDate *time.Time
	if form.AssignedDate != nil {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(*form.AssignedDate))
		if err != nil {
			return 0, errors.New("invalid_assigned_date")
		}
		assignedDate = &t
	}

	var expectedReturnDate *time.Time
	if form.ExpectedReturnDate != nil {
		if strings.TrimSpace(*form.ExpectedReturnDate) == "" {
			expectedReturnDate = nil
		} else {
			t, err := time.Parse("2006-01-02", strings.TrimSpace(*form.ExpectedReturnDate))
			if err != nil {
				return 0, errors.New("invalid_expected_return_date")
			}
			expectedReturnDate = &t
		}
	}

	newQuantity := current.Quantity
	if form.Quantity != nil {
		newQuantity = *form.Quantity
	}

	var trackingMode string
	var quantityTotal int
	err = db.GetDB().Db.QueryRowContext(ctx, `
SELECT tracking_mode, quantity_total
FROM sc_assets.assets
WHERE id = $1
LIMIT 1
`, current.AssetID).Scan(&trackingMode, &quantityTotal)
	if err != nil {
		return 0, err
	}

	activeAssigned, err := GetActiveAssignedQty(ctx, current.AssetID)
	if err != nil {
		return 0, err
	}
	availableWithoutCurrent := quantityTotal - (activeAssigned - current.Quantity)

	if trackingMode == "PER_UNIT" && newQuantity != 1 {
		return 0, errors.New("per_unit_assignment_quantity_must_be_one")
	}
	if availableWithoutCurrent < newQuantity {
		return 0, errors.New("asset_unavailable")
	}

	sets := []string{}
	args := []interface{}{}
	add := func(expr string, v interface{}) {
		sets = append(sets, expr)
		args = append(args, v)
	}

	if form.AssigneeUserID != nil {
		add(fmt.Sprintf("assignee_user_id = $%d", len(args)+1), form.AssigneeUserID)
	}
	if form.AssignedPlace != nil {
		add(fmt.Sprintf("assigned_place = $%d", len(args)+1), utils.StrPtrTrim(form.AssignedPlace))
	}
	if form.AssignedDate != nil {
		add(fmt.Sprintf("assigned_date = $%d", len(args)+1), assignedDate)
	}
	if form.ExpectedReturnDate != nil {
		add(fmt.Sprintf("expected_return_date = $%d", len(args)+1), expectedReturnDate)
	}
	if form.Quantity != nil {
		add(fmt.Sprintf("quantity = $%d", len(args)+1), *form.Quantity)
	}
	if form.ConditionOnAssign != nil {
		add(fmt.Sprintf("condition_on_assign = $%d", len(args)+1), utils.StrPtrTrim(form.ConditionOnAssign))
	}
	if form.Notes != nil {
		add(fmt.Sprintf("notes = $%d", len(args)+1), utils.StrPtrTrim(form.Notes))
	}

	if len(sets) == 0 {
		return 0, sql.ErrNoRows
	}

	sets = append(sets, "updated_at = NOW()")
	args = append(args, id)

	q := `UPDATE sc_assets.asset_assignments SET ` + strings.Join(sets, ", ") + ` WHERE id = $` + fmt.Sprint(len(args))
	res, err := db.GetDB().Db.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Return ...
func (m AssetAssignmentModel) Return(ctx context.Context, id uuid.UUID, form assetpayload.ReturnAssetAssignmentForm) (int64, error) {
	returnedDate, err := time.Parse("2006-01-02", strings.TrimSpace(form.ReturnedDate))
	if err != nil {
		return 0, errors.New("invalid_returned_date")
	}

	current, err := m.GetOne(ctx, id)
	if err != nil {
		return 0, err
	}
	if current.Status != "ACTIVE" {
		return 0, errors.New("assignment_not_active")
	}
	if returnedDate.Before(current.AssignedDate) {
		return 0, errors.New("invalid_returned_date")
	}

	res, err := db.GetDB().Db.ExecContext(ctx, `
UPDATE sc_assets.asset_assignments
SET returned_date = $2,
    condition_on_return = $3,
    notes = COALESCE($4, notes),
    status = 'RETURNED',
    updated_at = NOW()
WHERE id = $1
`, id, returnedDate, utils.StrPtrTrim(form.ConditionOnReturn), utils.StrPtrTrim(form.Notes))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Delete ...
func (m AssetAssignmentModel) Delete(ctx context.Context, id uuid.UUID) (int64, error) {
	current, err := m.GetOne(ctx, id)
	if err != nil {
		return 0, err
	}
	if current.Status == "ACTIVE" {
		return 0, errors.New("assignment_not_returned")
	}

	res, err := db.GetDB().Db.ExecContext(ctx, `DELETE FROM sc_assets.asset_assignments WHERE id = $1`, id)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
