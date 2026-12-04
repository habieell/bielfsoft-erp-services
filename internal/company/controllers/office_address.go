package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/company/models"
	"example.com/jkerp/erp/backend/internal/company/payloads"
	"example.com/jkerp/erp/backend/internal/company/responses"
	"example.com/jkerp/erp/backend/utils"
)

// OfficeAddressController ...
type OfficeAddressController struct{}

// officeAddressModel ...
var officeAddressModel *models.OfficeAddressModel

// getOfficeAddressModel ...
func getOfficeAddressModel() *models.OfficeAddressModel {
	if officeAddressModel == nil {
		officeAddressModel = models.NewOfficeAddressModel(utils.Cache{R: db.GetRedis()})
	}
	return officeAddressModel
}

// prefix key ...
const (
	officeAddressPrefixDetail = "office-address"
	officeAddressPrefixList   = "office-addresses"
)

// GetAll ...
func (OfficeAddressController) GetAll(c *gin.Context) {
	// params
	var officeIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("office_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			officeIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
			return
		}
	}

	q := responses.OfficeAddressQuery{
		Search:     strings.TrimSpace(c.Query("search")),
		OfficeID:   officeIDPtr,
		City:       strings.TrimSpace(c.Query("city")),
		Province:   strings.TrimSpace(c.Query("province")),
		PostalCode: strings.TrimSpace(c.Query("postal_code")),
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
	items, meta, err := getOfficeAddressModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve office addresses", err)
		return
	}

	// response
	utils.PaginationResponse(c, false, http.StatusOK, "Office addresses retrieved successfully", meta, items)
}

// GetOne ...
func (OfficeAddressController) GetOne(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid address ID", nil)
		return
	}

	// get data
	item, err := getOfficeAddressModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Office address not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve office address", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Office address retrieved successfully", item)
}

// Create ...
func (OfficeAddressController) Create(c *gin.Context) {
	// validate form
	var form payloads.CreateOfficeAddressForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	// validate office_id
	okOffice, err := getOfficeAddressModel().OfficeExists(c.Request.Context(), form.OfficeID)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to validate office", err)
		return
	}
	if !okOffice {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid office_id", nil)
		return
	}

	// insert data
	id, err := utils.FlexibleInsertReturnUUID("sc_company.office_addresses", form, "id", nil)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Address for this office already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create office address", err)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(officeAddressPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), officeAddressPrefixList)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.OfficePrefixDetail, form.OfficeID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.OfficePrefixList)

	// re-fetch detail
	item, err := getOfficeAddressModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Office address was created, but failed to reload the record", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Office address created successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"office_addresses",
		utils.ActivityActionCreate,
		item.ID,
		item.ID.String(),
		"Berhasil menambahkan data alamat kantor",
		item,
	)
}

// Update ...
func (OfficeAddressController) Update(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid address ID", nil)
		return
	}

	// validate form
	var form payloads.UpdateOfficeAddressForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	prev, err := getOfficeAddressModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Office address not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load office address before update", err)
		return
	}

	// validate office_id if provided
	if form.OfficeID != nil {
		okOffice, err := getOfficeAddressModel().OfficeExists(c.Request.Context(), *form.OfficeID)
		if err != nil {
			utils.FailErr(c, http.StatusInternalServerError, "Unable to validate office", err)
			return
		}
		if !okOffice {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid office_id", nil)
			return
		}
	}

	// update data
	aff, err := utils.FlexibleUpdateByID("sc_company.office_addresses", form, "id", id, nil)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Office address not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Address for this office already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update office address", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Office address not found", nil)
		return
	}

	// invalidate caches (office address)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(officeAddressPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), officeAddressPrefixList)

	// get data
	item, err := getOfficeAddressModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Office address was updated, but failed to reload the record", err)
		return
	}

	// invalidate caches for office
	if prev.ID != uuid.Nil {
		utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.OfficePrefixDetail, prev.OfficeID))
	}
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.OfficePrefixDetail, item.OfficeID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.OfficePrefixList)

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Office address updated successfully", item)

	changeDetail := utils.NewChangeDetail(prev, item)

	_ = utils.LogScCompanyActivity(
		c,
		"office_addresses",
		utils.ActivityActionUpdate,
		item.ID,
		item.ID.String(),
		"Mengubah data alamat kantor",
		changeDetail,
	)
}

// Delete ...
func (OfficeAddressController) Delete(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid address ID", nil)
		return
	}

	// get data
	item, err := getOfficeAddressModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Office address not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load office address before deletion", err)
		return
	}

	// delete data
	aff, err := utils.FlexibleDeleteByID("sc_company.office_addresses", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete office address", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Office address not found", nil)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(officeAddressPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), officeAddressPrefixList)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.OfficePrefixDetail, item.OfficeID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.OfficePrefixList)

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Office address deleted successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"office_addresses",
		utils.ActivityActionDelete,
		item.ID,
		item.ID.String(),
		"Berhasil menghapus data alamat kantor",
		item,
	)
}
