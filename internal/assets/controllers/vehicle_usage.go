package controllers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	assetmodels "example.com/jkerp/erp/backend/internal/assets/models"
	assetpayload "example.com/jkerp/erp/backend/internal/assets/payloads"
	assetresp "example.com/jkerp/erp/backend/internal/assets/responses"
	"example.com/jkerp/erp/backend/utils"
)

// VehicleUsageController ...
type VehicleUsageController struct{}

var vehicleUsageModel *assetmodels.VehicleUsageModel

func getVehicleUsageModel() *assetmodels.VehicleUsageModel {
	if vehicleUsageModel == nil {
		vehicleUsageModel = assetmodels.NewVehicleUsageModel(utils.Cache{R: db.GetRedis()})
	}
	return vehicleUsageModel
}

const (
	vehicleUsagePrefixDetail = "vehicle-usage"
	vehicleUsagePrefixList   = "vehicle-usages"
)

// GetAll ...
func (VehicleUsageController) GetAll(c *gin.Context) {
	var vehicleIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("vehicle_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			vehicleIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid vehicle ID", nil)
			return
		}
	}

	var userIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			userIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
			return
		}
	}

	var btIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("business_trip_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			btIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid business trip ID", nil)
			return
		}
	}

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

	var fromStartPtr *time.Time
	if raw := strings.TrimSpace(c.Query("from_start_time")); raw != "" {
		if t, err := time.Parse("2006-01-02", raw); err == nil {
			fromStartPtr = &t
		}
	}
	var toStartPtr *time.Time
	if raw := strings.TrimSpace(c.Query("to_start_time")); raw != "" {
		if t, err := time.Parse("2006-01-02", raw); err == nil {
			toStartPtr = &t
		}
	}

	q := assetresp.VehicleUsageQuery{
		Search:         strings.TrimSpace(c.Query("search")),
		VehicleID:      vehicleIDPtr,
		UserID:         userIDPtr,
		BusinessTripID: btIDPtr,
		CompanyID:      companyIDPtr,
		OfficeID:       officeIDPtr,
		FromStartTime:  fromStartPtr,
		ToStartTime:    toStartPtr,
		Sort:           strings.TrimSpace(c.Query("sort")),
		Order:          strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getVehicleUsageModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve vehicle usages", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Vehicle usages retrieved successfully", meta, items)
}

// GetOne ...
func (VehicleUsageController) GetOne(c *gin.Context) {
	raw := strings.TrimSpace(c.Param("id"))
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid vehicle usage ID", nil)
		return
	}

	item, err := getVehicleUsageModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Vehicle usage not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve vehicle usage", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Vehicle usage retrieved successfully", item)
}

func vehiclePlateFromJSON(raw *json.RawMessage) string {
	if raw == nil {
		return ""
	}
	var v struct {
		PlateNumber string `json:"plate_number"`
	}
	_ = json.Unmarshal(*raw, &v)
	return strings.TrimSpace(v.PlateNumber)
}

// Create ...
func (VehicleUsageController) Create(c *gin.Context) {
	var form assetpayload.CreateVehicleUsageForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if !MustVehicleExist(c, form.VehicleID) {
		return
	}
	if !MustUserIfProvidedForAssets(c, form.UserID) {
		return
	}

	id, err := utils.FlexibleInsertReturnUUID("sc_assets.vehicle_usages", form, "id", nil)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create vehicle usage", err)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(vehicleUsagePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), vehicleUsagePrefixList)

	item, err := getVehicleUsageModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Vehicle usage was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Vehicle usage created successfully", item)

	_ = utils.LogScAssetsActivity(
		c,
		"vehicle_usages",
		utils.ActivityActionCreate,
		item.ID,
		vehiclePlateFromJSON(item.Vehicle),
		"Berhasil menambahkan penggunaan kendaraan",
		item,
		nil,
		nil,
	)
}

// Update ...
func (VehicleUsageController) Update(c *gin.Context) {
	raw := strings.TrimSpace(c.Param("id"))
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid vehicle usage ID", nil)
		return
	}

	var form assetpayload.UpdateVehicleUsageForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	prev, err := getVehicleUsageModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Vehicle usage not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load vehicle usage before update", err)
		return
	}

	if form.VehicleID != nil {
		if !MustVehicleExist(c, *form.VehicleID) {
			return
		}
	}
	if form.UserID != nil {
		if !MustUserIfProvidedForAssets(c, form.UserID) {
			return
		}
	}

	aff, err := utils.FlexibleUpdateByID("sc_assets.vehicle_usages", form, "id", id, nil)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Vehicle usage not found or no fields to update", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update vehicle usage", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Vehicle usage not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(vehicleUsagePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), vehicleUsagePrefixList)

	item, err := getVehicleUsageModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Vehicle usage was updated, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Vehicle usage updated successfully", item)

	changeDetail := utils.NewChangeDetail(prev, item)

	_ = utils.LogScAssetsActivity(
		c,
		"vehicle_usages",
		utils.ActivityActionUpdate,
		item.ID,
		vehiclePlateFromJSON(item.Vehicle),
		"Mengubah penggunaan kendaraan",
		changeDetail,
		nil,
		nil,
	)
}

// Delete ...
func (VehicleUsageController) Delete(c *gin.Context) {
	raw := strings.TrimSpace(c.Param("id"))
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid vehicle usage ID", nil)
		return
	}

	item, err := getVehicleUsageModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Vehicle usage not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load vehicle usage before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_assets.vehicle_usages", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete vehicle usage", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Vehicle usage not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(vehicleUsagePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), vehicleUsagePrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Vehicle usage deleted successfully", item)

	_ = utils.LogScAssetsActivity(
		c,
		"vehicle_usages",
		utils.ActivityActionDelete,
		item.ID,
		vehiclePlateFromJSON(item.Vehicle),
		"Berhasil menghapus penggunaan kendaraan",
		item,
		nil,
		nil,
	)
}

// Availability ...
func (VehicleUsageController) Availability(c *gin.Context) {
	var vehicleIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("vehicle_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			vehicleIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid vehicle ID", nil)
			return
		}
	}

	var companyIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("company_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			companyIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid company ID", nil)
			return
		}
	}

	var startTime time.Time
	var endTime time.Time

	rawStart := strings.TrimSpace(c.Query("start_time"))
	rawEnd := strings.TrimSpace(c.Query("end_time"))

	filterByPeriod := false

	if rawStart == "" && rawEnd == "" {
		now := time.Now()
		startTime = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		endTime = startTime.Add(24 * time.Hour)
	} else {
		if rawStart == "" {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "start_time is required if end_time is provided", nil)
			return
		}
		if rawEnd == "" {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "end_time is required if start_time is provided", nil)
			return
		}
		tStart, err := time.Parse(time.RFC3339, rawStart)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid start_time format, must be RFC3339", nil)
			return
		}
		tEnd, err := time.Parse(time.RFC3339, rawEnd)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid end_time format, must be RFC3339", nil)
			return
		}
		if !tEnd.After(tStart) {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "end_time must be after start_time", nil)
			return
		}
		startTime = tStart
		endTime = tEnd
		filterByPeriod = true
	}

	q := assetresp.VehicleAvailabilityQuery{
		VehicleID:      vehicleIDPtr,
		CompanyID:      companyIDPtr,
		StartTime:      startTime,
		EndTime:        endTime,
		FilterByPeriod: filterByPeriod,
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

	items, meta, err := getVehicleUsageModel().GetAvailability(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to check vehicle availability", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Vehicle availability checked successfully", meta, items)
}
