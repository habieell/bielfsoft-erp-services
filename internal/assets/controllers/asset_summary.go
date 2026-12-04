package controllers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	assetmodels "example.com/jkerp/erp/backend/internal/assets/models"
	assetresp "example.com/jkerp/erp/backend/internal/assets/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AssetSummaryController ...
type AssetSummaryController struct{}

var assetSummaryModel *assetmodels.AssetSummaryModel

// getAssetSummaryModel ...
func getAssetSummaryModel() *assetmodels.AssetSummaryModel {
	if assetSummaryModel == nil {
		assetSummaryModel = assetmodels.NewAssetSummaryModel(utils.Cache{R: db.GetRedis()})
	}
	return assetSummaryModel
}

// GetCompanySummary ...
func (AssetSummaryController) GetCompanySummary(c *gin.Context) {
	q := assetresp.AssetCompanySummaryQuery{
		Search: strings.TrimSpace(c.Query("search")),
		Sort:   strings.TrimSpace(c.Query("sort")),
		Order:  strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getAssetSummaryModel().GetCompanySummary(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve asset company summary", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Asset company summary retrieved successfully", meta, items)
}

// GetOfficeSummary ...
func (AssetSummaryController) GetOfficeSummary(c *gin.Context) {
	var companyIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("company_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid company ID", nil)
			return
		}
		companyIDPtr = &id
	}

	q := assetresp.AssetOfficeSummaryQuery{
		Search:    strings.TrimSpace(c.Query("search")),
		CompanyID: companyIDPtr,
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

	items, meta, err := getAssetSummaryModel().GetOfficeSummary(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve asset office summary", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Asset office summary retrieved successfully", meta, items)
}
