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

// AssetController ...
type AssetController struct{}

var assetModel *assetmodels.AssetModel

// getAssetModel ...
func getAssetModel() *assetmodels.AssetModel {
	if assetModel == nil {
		assetModel = assetmodels.NewAssetModel(utils.Cache{R: db.GetRedis()})
	}
	return assetModel
}

const (
	assetPrefixDetailKey          = "asset"
	assetPrefixListKey            = "assets"
	assetCompanySummaryPrefixList = "asset_company_summary"
	assetOfficeSummaryPrefixList  = "asset_office_summary"
)

// GetAll ...
func (AssetController) GetAll(c *gin.Context) {
	var companyIDPtr, officeIDPtr, categoryIDPtr *uuid.UUID

	if raw := strings.TrimSpace(c.Query("company_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid company ID", nil)
			return
		}
		companyIDPtr = &id
	}

	if raw := strings.TrimSpace(c.Query("office_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
			return
		}
		officeIDPtr = &id
	}

	if raw := strings.TrimSpace(c.Query("category_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid category ID", nil)
			return
		}
		categoryIDPtr = &id
	}

	var availablePtr *bool
	if raw := strings.TrimSpace(c.Query("available")); raw != "" {
		v := strings.ToLower(raw)
		switch v {
		case "true", "1":
			b := true
			availablePtr = &b
		case "false", "0":
			b := false
			availablePtr = &b
		}
	}

	q := assetresp.AssetQuery{
		Search:       strings.TrimSpace(c.Query("search")),
		CompanyID:    companyIDPtr,
		OfficeID:     officeIDPtr,
		CategoryID:   categoryIDPtr,
		TrackingMode: strings.TrimSpace(c.Query("tracking_mode")),
		Condition:    strings.TrimSpace(c.Query("condition")),
		Available:    availablePtr,
		Sort:         strings.TrimSpace(c.Query("sort")),
		Order:        strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getAssetModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve assets", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Assets retrieved successfully", meta, items)
}

// GetOne ...
func (AssetController) GetOne(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset ID", nil)
		return
	}

	item, err := getAssetModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve asset", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset retrieved successfully", item)
}

// Create ...
func (AssetController) Create(c *gin.Context) {
	var form assetpayload.CreateAssetForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	ok, err := assetmodels.CategoryExists(c.Request.Context(), form.CategoryID)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to validate category", err)
		return
	}
	if !ok {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid category_id", nil)
		return
	}

	id, err := getAssetModel().Create(c.Request.Context(), form)
	if err != nil {
		switch err.Error() {
		case "invalid_purchase_date":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid purchase_date format (expected YYYY-MM-DD)", nil)
			return
		case "invalid_warranty_expiry":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid warranty_expiry format (expected YYYY-MM-DD)", nil)
			return
		case "per_unit_quantity_must_be_one":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "quantity_total must be 1 for PER_UNIT asset", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Asset code or serial number already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create asset", err)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetPrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetCategoryPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetCompanySummaryPrefixList)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetOfficeSummaryPrefixList)

	item, err := getAssetModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Asset was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset created successfully", item)
}

// Update ...
func (AssetController) Update(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset ID", nil)
		return
	}

	var form assetpayload.UpdateAssetForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if form.CategoryID != nil {
		ok, err := assetmodels.CategoryExists(c.Request.Context(), *form.CategoryID)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate category", err)
			return
		}
		if !ok {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid category_id", nil)
			return
		}
	}

	aff, err := getAssetModel().Update(c.Request.Context(), id, form)
	if err != nil {
		switch err.Error() {
		case "invalid_purchase_date":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid purchase_date format (expected YYYY-MM-DD)", nil)
			return
		case "invalid_warranty_expiry":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid warranty_expiry format (expected YYYY-MM-DD)", nil)
			return
		case "per_unit_quantity_must_be_one":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "quantity_total must be 1 for PER_UNIT asset", nil)
			return
		case "quantity_total_less_than_assigned":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "quantity_total cannot be less than active assigned quantity", nil)
			return
		}
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Asset code or serial number already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update asset", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetPrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetCategoryPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetCompanySummaryPrefixList)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetOfficeSummaryPrefixList)

	item, err := getAssetModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Asset was updated, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset updated successfully", item)
}

// Delete ...
func (AssetController) Delete(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset ID", nil)
		return
	}

	item, err := getAssetModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load asset before deletion", err)
		return
	}

	aff, err := getAssetModel().Delete(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "asset_still_assigned" {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Asset is still assigned and cannot be deleted", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete asset", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetPrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetCategoryPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetCompanySummaryPrefixList)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetOfficeSummaryPrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset deleted successfully", item)
}
