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

// AssetCategoryController ...
type AssetCategoryController struct{}

var assetCategoryModel *assetmodels.AssetCategoryModel

// getAssetCategoryModel ...
func getAssetCategoryModel() *assetmodels.AssetCategoryModel {
	if assetCategoryModel == nil {
		assetCategoryModel = assetmodels.NewAssetCategoryModel(utils.Cache{R: db.GetRedis()})
	}
	return assetCategoryModel
}

const (
	assetCategoryPrefixDetailKey = "asset_category"
	assetCategoryPrefixListKey   = "asset_categories"
)

// GetAll ...
func (AssetCategoryController) GetAll(c *gin.Context) {
	var companyIDPtr, officeIDPtr *uuid.UUID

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

	var isActivePtr *bool
	if raw := strings.TrimSpace(c.Query("is_active")); raw != "" {
		v := strings.ToLower(raw)
		switch v {
		case "true", "1":
			b := true
			isActivePtr = &b
		case "false", "0":
			b := false
			isActivePtr = &b
		}
	}

	q := assetresp.AssetCategoryQuery{
		Search:    strings.TrimSpace(c.Query("search")),
		CompanyID: companyIDPtr,
		OfficeID:  officeIDPtr,
		IsActive:  isActivePtr,
		Sort:      strings.TrimSpace(c.Query("sort")),
		Order:     strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getAssetCategoryModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve asset categories", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Asset categories retrieved successfully", meta, items)
}

// GetOne ...
func (AssetCategoryController) GetOne(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset category ID", nil)
		return
	}

	item, err := getAssetCategoryModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset category not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve asset category", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset category retrieved successfully", item)
}

// Create ...
func (AssetCategoryController) Create(c *gin.Context) {
	var form assetpayload.CreateAssetCategoryForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	ok, err := assetmodels.CompanyExists(c.Request.Context(), form.CompanyID)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to validate company", err)
		return
	}
	if !ok {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid company_id", nil)
		return
	}

	ok, err = assetmodels.OfficeExists(c.Request.Context(), form.OfficeID)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to validate office", err)
		return
	}
	if !ok {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid office_id", nil)
		return
	}

	id, err := utils.FlexibleInsertReturnUUID("sc_assets.asset_categories", form, "id", nil)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Asset category already exists in this office", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create asset category", err)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetCategoryPrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetCategoryPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetCompanySummaryPrefixList)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetOfficeSummaryPrefixList)

	item, err := getAssetCategoryModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Asset category was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset category created successfully", item)
}

// Update ...
func (AssetCategoryController) Update(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset category ID", nil)
		return
	}

	var form assetpayload.UpdateAssetCategoryForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if form.CompanyID != nil {
		ok, err := assetmodels.CompanyExists(c.Request.Context(), *form.CompanyID)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate company", err)
			return
		}
		if !ok {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid company_id", nil)
			return
		}
	}

	if form.OfficeID != nil {
		ok, err := assetmodels.OfficeExists(c.Request.Context(), *form.OfficeID)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate office", err)
			return
		}
		if !ok {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid office_id", nil)
			return
		}
	}

	aff, err := utils.FlexibleUpdateByID("sc_assets.asset_categories", form, "id", id, nil)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset category not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Asset category already exists in this office", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update asset category", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset category not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetCategoryPrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetCategoryPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetCompanySummaryPrefixList)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetOfficeSummaryPrefixList)

	item, err := getAssetCategoryModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Asset category was updated, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset category updated successfully", item)
}

// Delete ...
func (AssetCategoryController) Delete(c *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(c.Param("id")))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid asset category ID", nil)
		return
	}

	item, err := getAssetCategoryModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset category not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load asset category before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_assets.asset_categories", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete asset category", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Asset category not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(assetCategoryPrefixDetailKey, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetCategoryPrefixListKey)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetCompanySummaryPrefixList)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), assetOfficeSummaryPrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Asset category deleted successfully", item)
}
