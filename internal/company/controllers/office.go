package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lib/pq"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/company/models"
	"example.com/jkerp/erp/backend/internal/company/payloads"
	"example.com/jkerp/erp/backend/internal/company/responses"
	"example.com/jkerp/erp/backend/utils"
)

// OfficeController ...
type OfficeController struct{}

// officeModel ...
var officeModel *models.OfficeModel

// getOfficeModel ...
func getOfficeModel() *models.OfficeModel {
	if officeModel == nil {
		officeModel = models.NewOfficeModel(utils.Cache{R: db.GetRedis()})
	}
	return officeModel
}

// prefix key ...
const (
	officePrefixDetail = "office"
	officePrefixList   = "offices"
)

// GetAll ...
func (OfficeController) GetAll(c *gin.Context) {
	// params
	var companyIDPtr *uuid.UUID
	if rawCID := strings.TrimSpace(c.Query("company_id")); rawCID != "" {
		if cid, err := uuid.Parse(rawCID); err == nil {
			companyIDPtr = &cid
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid company ID", nil)
			return
		}
	}
	q := responses.OfficeQuery{
		Search:     strings.TrimSpace(c.Query("search")),
		CompanyID:  companyIDPtr,
		OfficeType: strings.TrimSpace(c.Query("office_type")),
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

	// get data
	items, meta, err := getOfficeModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve offices", err)
		return
	}

	// response
	utils.PaginationResponse(c, false, http.StatusOK, "Offices retrieved successfully", meta, items)
}

// GetOne ...
func (OfficeController) GetOne(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
		return
	}

	// get data
	item, err := getOfficeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Office not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve offices", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Office retrieved successfully", item)
}

// Create ...
func (OfficeController) Create(c *gin.Context) {
	// validate form
	var form payloads.CreateOfficeForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	// check company id
	if !MustCompanyExist(c, form.CompanyID) {
		return
	}

	// insert data
	id, err := utils.FlexibleInsertReturnUUID(
		"sc_company.offices",
		form,
		"id",
		map[string]string{
			"office_type": "$%d::sc_company.office_type",
		},
	)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23503" && pqErr.Constraint == "fk_office_hr_user" {
				utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid hr_id", nil)
				return
			}
			if pqErr.Code == "23503" && pqErr.Constraint == "fk_office_finance_user" {
				utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid finance_id", nil)
				return
			}
			if pqErr.Code == "23505" && pqErr.Constraint == "uq_office_head_per_company" {
				utils.StandarizedResponse(c, true, http.StatusConflict, "Company already has a head office", nil)
				return
			}
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Office name already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create office", err)
		return
	}

	// invalidate caches
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), officePrefixList)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.CompanyPrefixDetail, form.CompanyID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.CompanyPrefixList)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), "users")

	// re-fetch detail
	item, err := getOfficeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Office was created, but failed to reload the record", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Office created successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"offices",
		utils.ActivityActionCreate,
		item.ID,
		item.ID.String(),
		"Berhasil menambahkan data kantor",
		item,
	)
}

// Update ...
func (OfficeController) Update(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
		return
	}

	prev, err := getOfficeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Office not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load office before update", err)
		return
	}

	// validate form
	var form payloads.UpdateOfficeForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	// check company id
	if !MustCompanyIfProvided(c, form.CompanyID) {
		return
	}

	// update data
	aff, err := utils.FlexibleUpdateByID(
		"sc_company.offices",
		form,
		"id", id,
		map[string]string{
			"office_type": "$%d::sc_company.office_type",
		},
	)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23503" && pqErr.Constraint == "fk_office_hr_user" {
				utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid hr_id", nil)
				return
			}
			if pqErr.Code == "23503" && pqErr.Constraint == "fk_office_finance_user" {
				utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid finance_id", nil)
				return
			}
			if pqErr.Code == "23505" && pqErr.Constraint == "uq_office_head_per_company" {
				utils.StandarizedResponse(c, true, http.StatusConflict, "Company already has a head office", nil)
				return
			}
		}
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Office not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Office name already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update office", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Office not found", nil)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(officePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), officePrefixList)

	// get data
	item, err := getOfficeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Office was updated, but failed to reload the record", err)
		return
	}

	if prev.ID != uuid.Nil {
		utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.CompanyPrefixDetail, prev.CompanyID))
	}
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.CompanyPrefixDetail, item.CompanyID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.CompanyPrefixList)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), "users")

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Office updated successfully", item)

	changeDetail := utils.NewChangeDetail(prev, item)

	_ = utils.LogScCompanyActivity(
		c,
		"offices",
		utils.ActivityActionUpdate,
		item.ID,
		item.ID.String(),
		"Mengubah data kantor",
		changeDetail,
	)
}

// Delete ...
func (OfficeController) Delete(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
		return
	}

	// get data
	item, err := getOfficeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Office not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load office before deletion", err)
		return
	}

	// delete data
	aff, err := utils.FlexibleDeleteByID("sc_company.offices", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete office", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Office not found", nil)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(officePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), officePrefixList)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.CompanyPrefixDetail, item.CompanyID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.CompanyPrefixList)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), "users")

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Office deleted successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"offices",
		utils.ActivityActionDelete,
		item.ID,
		item.ID.String(),
		"Berhasil menghapus data kantor",
		item,
	)
}
