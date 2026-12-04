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

// WorkScheduleController ...
type WorkScheduleController struct{}

// workScheduleModel ...
var workScheduleModel *models.WorkScheduleModel

// getWorkScheduleModel ...
func getWorkScheduleModel() *models.WorkScheduleModel {
	if workScheduleModel == nil {
		workScheduleModel = models.NewWorkScheduleModel(utils.Cache{R: db.GetRedis()})
	}
	return workScheduleModel
}

// prefix key ...
const (
	workSchedulePrefixDetail = "work-schedule"
	workSchedulePrefixList   = "work-schedules"
)

// GetAll ...
func (WorkScheduleController) GetAll(c *gin.Context) {
	// params
	q := responses.WorkScheduleQuery{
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

	// get data
	items, meta, err := getWorkScheduleModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve work schedules", err)
		return
	}

	// response
	utils.PaginationResponse(c, false, http.StatusOK, "Work schedules retrieved successfully", meta, items)
}

// GetOne ...
func (WorkScheduleController) GetOne(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid work schedule ID", nil)
		return
	}

	// get data
	item, err := getWorkScheduleModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve work schedule", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Work schedule retrieved successfully", item)
}

// Create ...
func (WorkScheduleController) Create(c *gin.Context) {
	// validate form
	var form payloads.CreateWorkScheduleForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	// insert data
	id, err := utils.FlexibleInsertReturnUUID("sc_company.work_schedules", form, "id", nil)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Work schedule name already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create work schedule", err)
		return
	}

	// invalidate caches
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), workSchedulePrefixList)

	// re-fetch detail
	item, err := getWorkScheduleModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Work schedule was created, but failed to reload the record", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Work schedule created successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"work_schedules",
		utils.ActivityActionCreate,
		item.ID,
		item.ID.String(),
		"Berhasil menambahkan data jadwal kerja",
		item,
	)
}

// Update ...
func (WorkScheduleController) Update(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid work schedule ID", nil)
		return
	}

	// validate form
	var form payloads.UpdateWorkScheduleForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	oldItem, err := getWorkScheduleModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load work schedule before update", err)
		return
	}

	// update data
	aff, err := utils.FlexibleUpdateByID("sc_company.work_schedules", form, "id", id, nil)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Work schedule name already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update work schedule", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule not found", nil)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(workSchedulePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), workSchedulePrefixList)

	// get data
	item, err := getWorkScheduleModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Work schedule was updated, but failed to reload the record", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Work schedule updated successfully", item)

	changeDetail := utils.NewChangeDetail(oldItem, item)

	_ = utils.LogScCompanyActivity(
		c,
		"work_schedules",
		utils.ActivityActionUpdate,
		item.ID,
		item.ID.String(),
		"Mengubah data jadwal kerja",
		changeDetail,
	)
}

// Delete ...
func (WorkScheduleController) Delete(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid work schedule ID", nil)
		return
	}

	// get data
	item, err := getWorkScheduleModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load work schedule before deletion", err)
		return
	}

	// delete data
	aff, err := utils.FlexibleDeleteByID("sc_company.work_schedules", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete work schedule", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule not found", nil)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(workSchedulePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), workSchedulePrefixList)

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Work schedule deleted successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"work_schedules",
		utils.ActivityActionDelete,
		item.ID,
		item.ID.String(),
		"Berhasil menghapus data jadwal kerja",
		item,
	)
}
