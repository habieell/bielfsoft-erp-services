package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	assetmodels "example.com/jkerp/erp/backend/internal/assets/models"
	assetpayload "example.com/jkerp/erp/backend/internal/assets/payloads"
	assetresp "example.com/jkerp/erp/backend/internal/assets/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AssetAssignmentController ...
type AssetAssignmentController struct{}

var assetAssignmentModel *assetmodels.AssetAssignmentModel

// getAssetAssignmentModel ...
func getAssetAssignmentModel() *assetmodels.AssetAssignmentModel {
	if assetAssignmentModel == nil {
		assetAssignmentModel = assetmodels.NewAssetAssignmentModel(utils.Cache{R: db.GetRedis()})
	}
	return assetAssignmentModel
}

const (
	assetAssignmentPrefixDetailKey = "asset_assignment"
	assetAssignmentPrefixListKey   = "asset_assignments"
)

// GetAll ...
func (AssetAssignmentController) GetAll(c *gin.Context) {
	var assetIDPtr, userIDPtr, companyIDPtr, officeIDPtr, categoryIDPtr *uuid.UUID

	parseUUIDQuery := func(name string) (*uuid.UUID, error) {
		raw := strings.TrimSpace(c.Query(name))
		if raw == "" {
			return nil, nil
		}
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, err
		}
		return &id, nil
	}

	var err error
	assetIDPtr, err = parseUUIDQuery("asset_id")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset ID", nil)
		return
	}
	userIDPtr, err = parseUUIDQuery("assignee_user_id")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid assignee user ID", nil)
		return
	}
	companyIDPtr, err = parseUUIDQuery("company_id")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}
	officeIDPtr, err = parseUUIDQuery("office_id")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
		return
	}
	categoryIDPtr, err = parseUUIDQuery("category_id")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid category ID", nil)
		return
	}

	q := assetresp.AssetAssignmentQuery{
		Search:     strings.TrimSpace(c.Query("search")),
		AssetID:    assetIDPtr,
		UserID:     userIDPtr,
		Status:     strings.TrimSpace(c.Query("status")),
		CompanyID:  companyIDPtr,
		OfficeID:   officeIDPtr,
		CategoryID: categoryIDPtr,
		AssignedTo: strings.TrimSpace(c.Query("assigned_place")),
		Sort:       strings.TrimSpace(c.Query("sort")),
		Order:      strings.TrimSpace(c.Query("order")),
	}

	rawPage := strings.TrimSpace(c.Query("page"))
	rawPerPage := strings.TrimSpace(c.Query("per_page"))

	if rawPage == "" && rawPerPage == "" {
		q.Page = 0
		q.PerPage = 0
	} else {
		if p, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil && p > 0 {
			q.Page = p
		} else {
			q.Page = 1
		}
		if pp, err := strconv.Atoi(c.DefaultQuery("per_page", "10")); err == nil && pp > 0 {
			q.PerPage = pp
		} else {
			q.PerPage = 10
		}
	}

	items, meta, err := getAssetAssignmentModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve asset assignments", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Asset assignments retrieved successfully", meta, items)
}

// GetOne ...
func (AssetAssignmentController) GetOne(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset assignment ID", nil)
		return
	}

	item, err := getAssetAssignmentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset assignment not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve asset assignment", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset assignment retrieved successfully", item)
}

// Create ...
func (AssetAssignmentController) Create(c *gin.Context) {
	var form assetpayload.CreateAssetAssignmentForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	ok, err := assetmodels.AssetExists(c.Request.Context(), form.AssetID)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to validate asset", err)
		return
	}
	if !ok {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid asset_id", nil)
		return
	}

	if form.AssigneeUserID != nil {
		ok, err = assetmodels.UserExists(c.Request.Context(), *form.AssigneeUserID)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate assignee user", err)
			return
		}
		if !ok {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid assignee_user_id", nil)
			return
		}
	}

	id, err := getAssetAssignmentModel().Create(c.Request.Context(), form)
	if err != nil {
		switch err.Error() {
		case "assignment_target_required":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "assignee_user_id or assigned_place is required", nil)
			return
		case "invalid_assigned_date":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid assigned_date format (expected YYYY-MM-DD)", nil)
			return
		case "invalid_expected_return_date":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid expected_return_date format (expected YYYY-MM-DD)", nil)
			return
		case "asset_not_found":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid asset_id", nil)
			return
		case "per_unit_assignment_quantity_must_be_one":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "quantity must be 1 for PER_UNIT asset", nil)
			return
		case "asset_unavailable":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Asset is not available for assignment", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create asset assignment", err)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetAssignmentPrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetAssignmentPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetPrefixListKey)

	item, err := getAssetAssignmentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Asset assignment was created, but failed to reload the record", err)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetPrefixDetailKey, item.AssetID))

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset assignment created successfully", item)
}

// Update ...
func (AssetAssignmentController) Update(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset assignment ID", nil)
		return
	}

	var form assetpayload.UpdateAssetAssignmentForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if form.AssigneeUserID != nil {
		ok, err := assetmodels.UserExists(c.Request.Context(), *form.AssigneeUserID)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate assignee user", err)
			return
		}
		if !ok {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid assignee_user_id", nil)
			return
		}
	}

	aff, err := getAssetAssignmentModel().Update(c.Request.Context(), id, form)
	if err != nil {
		switch err.Error() {
		case "assignment_target_required":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "assignee_user_id or assigned_place is required", nil)
			return
		case "invalid_assigned_date":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid assigned_date format (expected YYYY-MM-DD)", nil)
			return
		case "invalid_expected_return_date":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid expected_return_date format (expected YYYY-MM-DD)", nil)
			return
		case "per_unit_assignment_quantity_must_be_one":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "quantity must be 1 for PER_UNIT asset", nil)
			return
		case "asset_unavailable":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Asset is not available for assignment", nil)
			return
		case "assignment_not_active":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Only active assignment can be updated", nil)
			return
		}
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset assignment not found or no fields to update", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update asset assignment", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset assignment not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetAssignmentPrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetAssignmentPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetPrefixListKey)

	item, err := getAssetAssignmentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Asset assignment was updated, but failed to reload the record", err)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetPrefixDetailKey, item.AssetID))

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset assignment updated successfully", item)
}

// Return ...
func (AssetAssignmentController) Return(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset assignment ID", nil)
		return
	}

	var form assetpayload.ReturnAssetAssignmentForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	aff, err := getAssetAssignmentModel().Return(c.Request.Context(), id, form)
	if err != nil {
		switch err.Error() {
		case "invalid_returned_date":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid returned_date format (expected YYYY-MM-DD)", nil)
			return
		case "assignment_not_active":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Assignment is not active", nil)
			return
		}
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset assignment not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to return asset assignment", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset assignment not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetAssignmentPrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetAssignmentPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetPrefixListKey)

	item, err := getAssetAssignmentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Asset assignment was returned, but failed to reload the record", err)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetPrefixDetailKey, item.AssetID))

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset assignment returned successfully", item)
}

// Delete ...
func (AssetAssignmentController) Delete(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset assignment ID", nil)
		return
	}

	item, err := getAssetAssignmentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset assignment not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load asset assignment before deletion", err)
		return
	}

	aff, err := getAssetAssignmentModel().Delete(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "assignment_not_returned" {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Active assignment cannot be deleted", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete asset assignment", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset assignment not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetAssignmentPrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetAssignmentPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetPrefixListKey)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetPrefixDetailKey, item.AssetID))

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset assignment deleted successfully", item)
}
