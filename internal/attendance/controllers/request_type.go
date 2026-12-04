package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/attendance/models"
	"example.com/jkerp/erp/backend/internal/attendance/payloads"
	"example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

// RequestTypeController ...
type RequestTypeController struct{}

// requestTypeModel ...
var requestTypeModel *models.RequestTypeModel

// getRequestTypeModel ...
func getRequestTypeModel() *models.RequestTypeModel {
	if requestTypeModel == nil {
		requestTypeModel = models.NewRequestTypeModel(utils.Cache{R: db.GetRedis()})
	}
	return requestTypeModel
}

// prefix key ...
const (
	requestTypePrefixDetail = "requesttype"
	requestTypePrefixList   = "requesttypes"
)

// GetAll ...
func (RequestTypeController) GetAll(c *gin.Context) {
	q := responses.RequestTypeQuery{
		Search: strings.TrimSpace(c.Query("search")),
		Kind:   strings.TrimSpace(c.Query("kind")),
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

	items, meta, err := getRequestTypeModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve request types", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Request types retrieved successfully", meta, items)
}

// GetOne ...
func (RequestTypeController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid request type ID", nil)
		return
	}

	item, err := getRequestTypeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Request type not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve request type", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Request type retrieved successfully", item)
}

// Create ...
func (RequestTypeController) Create(c *gin.Context) {
	var form payloads.CreateRequestTypeForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	id, err := utils.FlexibleInsertReturnUUID("sc_attendance.request_types", form, "id", nil)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Request type code already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create request type", err)
		return
	}

	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), requestTypePrefixList)

	item, err := getRequestTypeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Request type was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Request type created successfully", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryAttendance,
		"request_types",
		utils.ActivityActionCreate,
		&id,
		"",
		"Berhasil menambahkan data tipe permintaan",
		item,
	)
}

// Update ...
func (RequestTypeController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid request type ID", nil)
		return
	}

	var form payloads.UpdateRequestTypeForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	oldItem, err := getRequestTypeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Request type not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load request type before update", err)
		return
	}

	aff, err := utils.FlexibleUpdateByID("sc_attendance.request_types", form, "id", id, nil)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Request type not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Request type code already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update request type", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Request type not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(requestTypePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), requestTypePrefixList)

	item, err := getRequestTypeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Request type was updated, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Request type updated successfully", item)

	changeDetail := utils.NewChangeDetail(oldItem, item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryAttendance,
		"request_types",
		utils.ActivityActionUpdate,
		&id,
		"",
		"Mengubah data tipe permintaan",
		changeDetail,
	)
}

// Delete ...
func (RequestTypeController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid request type ID", nil)
		return
	}

	item, err := getRequestTypeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Request type not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load request type before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_attendance.request_types", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete request type", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Request type not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(requestTypePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), requestTypePrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Request type deleted successfully", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryAttendance,
		"request_types",
		utils.ActivityActionDelete,
		&id,
		"",
		"Berhasil menghapus data tipe permintaan",
		item,
	)
}
