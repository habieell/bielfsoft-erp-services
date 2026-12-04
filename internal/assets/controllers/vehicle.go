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

// VehicleController ...
type VehicleController struct{}

var vehicleModel *assetmodels.VehicleModel

func getVehicleModel() *assetmodels.VehicleModel {
	if vehicleModel == nil {
		vehicleModel = assetmodels.NewVehicleModel(utils.Cache{R: db.GetRedis()})
	}
	return vehicleModel
}

const (
	vehiclePrefixDetail = "vehicle"
	vehiclePrefixList   = "vehicles"
)

// GetAll ...
func (VehicleController) GetAll(c *gin.Context) {
	var companyIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("company_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			companyIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid company ID", nil)
			return
		}
	}

	var officeIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("office_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			officeIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
			return
		}
	}

	var activePtr *bool
	if raw := strings.TrimSpace(c.Query("active")); raw != "" {
		lower := strings.ToLower(raw)
		switch lower {
		case "1", "true":
			t := true
			activePtr = &t
		case "0", "false":
			f := false
			activePtr = &f
		}
	}

	var fromYearPtr *int
	if raw := strings.TrimSpace(c.Query("from_year")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			fromYearPtr = &v
		}
	}
	var toYearPtr *int
	if raw := strings.TrimSpace(c.Query("to_year")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			toYearPtr = &v
		}
	}

	q := assetresp.VehicleQuery{
		Search:    strings.TrimSpace(c.Query("search")),
		CompanyID: companyIDPtr,
		OfficeID:  officeIDPtr,
		Kind:      strings.TrimSpace(c.Query("kind")),
		Brand:     strings.TrimSpace(c.Query("brand")),
		Plate:     strings.TrimSpace(c.Query("plate_number")),
		Active:    activePtr,
		FromYear:  fromYearPtr,
		ToYear:    toYearPtr,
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

	items, meta, err := getVehicleModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve vehicles", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Vehicles retrieved successfully", meta, items)
}

// GetOne ...
func (VehicleController) GetOne(c *gin.Context) {
	raw := strings.TrimSpace(c.Param("id"))
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid vehicle ID", nil)
		return
	}

	item, err := getVehicleModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Vehicle not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve vehicle", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Vehicle retrieved successfully", item)
}

// Create ...
func (VehicleController) Create(c *gin.Context) {
	var form assetpayload.CreateVehicleForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if !MustCompanyExist(c, form.CompanyID) {
		return
	}
	if !MustOfficeIfProvidedForAssets(c, form.OfficeID) {
		return
	}

	id, err := utils.FlexibleInsertReturnUUID("sc_assets.vehicles", form, "id", nil)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Vehicle with this plate number already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create vehicle", err)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(vehiclePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), vehiclePrefixList)

	item, err := getVehicleModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Vehicle was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Vehicle created successfully", item)

	_ = utils.LogScAssetsActivity(
		c,
		"vehicles",
		utils.ActivityActionCreate,
		item.ID,
		item.PlateNumber,
		"Berhasil menambahkan data kendaraan",
		item,
		&form.CompanyID,
		form.OfficeID,
	)
}

// Update ...
func (VehicleController) Update(c *gin.Context) {
	raw := strings.TrimSpace(c.Param("id"))
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid vehicle ID", nil)
		return
	}

	var form assetpayload.UpdateVehicleForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	prev, err := getVehicleModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Vehicle not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load vehicle before update", err)
		return
	}

	if form.CompanyID != nil {
		if !MustCompanyExist(c, *form.CompanyID) {
			return
		}
	}
	if form.OfficeID != nil {
		if !MustOfficeIfProvidedForAssets(c, form.OfficeID) {
			return
		}
	}

	aff, err := utils.FlexibleUpdateByID("sc_assets.vehicles", form, "id", id, nil)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Vehicle not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Vehicle with this plate number already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update vehicle", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Vehicle not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(vehiclePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), vehiclePrefixList)

	item, err := getVehicleModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Vehicle was updated, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Vehicle updated successfully", item)

	changeDetail := utils.NewChangeDetail(prev, item)

	var logCompanyID *uuid.UUID
	if form.CompanyID != nil {
		logCompanyID = form.CompanyID
	}
	var logOfficeID *uuid.UUID
	if form.OfficeID != nil {
		logOfficeID = form.OfficeID
	}

	_ = utils.LogScAssetsActivity(
		c,
		"vehicles",
		utils.ActivityActionUpdate,
		item.ID,
		item.PlateNumber,
		"Mengubah data kendaraan",
		changeDetail,
		logCompanyID,
		logOfficeID,
	)
}

// Delete ...
func (VehicleController) Delete(c *gin.Context) {
	raw := strings.TrimSpace(c.Param("id"))
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid vehicle ID", nil)
		return
	}

	item, err := getVehicleModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Vehicle not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load vehicle before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_assets.vehicles", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete vehicle", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Vehicle not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(vehiclePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), vehiclePrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Vehicle deleted successfully", item)

	_ = utils.LogScAssetsActivity(
		c,
		"vehicles",
		utils.ActivityActionDelete,
		item.ID,
		item.PlateNumber,
		"Berhasil menghapus data kendaraan",
		item,
		nil,
		nil,
	)
}
