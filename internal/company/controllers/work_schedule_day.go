package controllers

import (
	"context"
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

// WorkScheduleDayController ...
type WorkScheduleDayController struct{}

// workScheduleDayModel ...
var workScheduleDayModel *models.WorkScheduleDayModel

// getWorkScheduleDayModel ...
func getWorkScheduleDayModel() *models.WorkScheduleDayModel {
	if workScheduleDayModel == nil {
		workScheduleDayModel = models.NewWorkScheduleDayModel(utils.Cache{R: db.GetRedis()})
	}
	return workScheduleDayModel
}

// prefix key ...
const (
	workScheduleDayPrefixDetail = "work-schedule-day"
	workScheduleDayPrefixList   = "work-schedule-days"
)

// helpers
func wsdCtrlWorkScheduleExists(ctx context.Context, id uuid.UUID) bool {
	var ok int
	err := db.GetDB().Db.QueryRowContext(ctx, `SELECT 1 FROM sc_company.work_schedules WHERE id=$1 LIMIT 1`, id).Scan(&ok)
	return err == nil && ok == 1
}

// GetAll ...
func (WorkScheduleDayController) GetAll(c *gin.Context) {
	// params
	var wsIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("work_schedules_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			wsIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid work schedule ID", nil)
			return
		}
	}

	q := responses.WorkScheduleDayQuery{
		Search:          strings.TrimSpace(c.Query("search")),
		WorkSchedulesID: wsIDPtr,
		Weekday:         strings.ToUpper(strings.TrimSpace(c.Query("weekday"))),
		Sort:            strings.TrimSpace(c.Query("sort")),
		Order:           strings.TrimSpace(c.Query("order")),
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
	items, meta, err := getWorkScheduleDayModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve work schedule days", err)
		return
	}

	// response
	utils.PaginationResponse(c, false, http.StatusOK, "Work schedule days retrieved successfully", meta, items)
}

// GetOne ...
func (WorkScheduleDayController) GetOne(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid work schedule day ID", nil)
		return
	}

	// get data
	item, err := getWorkScheduleDayModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule day not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve work schedule day", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Work schedule day retrieved successfully", item)
}

// Create ...
func (WorkScheduleDayController) Create(c *gin.Context) {
	// validate form
	var form payloads.CreateWorkScheduleDayForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}
	form.Weekday = strings.ToUpper(strings.TrimSpace(form.Weekday))

	// validate relation
	if !wsdCtrlWorkScheduleExists(c.Request.Context(), form.WorkSchedulesID) {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule not found", nil)
		return
	}

	// insert data
	id, err := utils.FlexibleInsertReturnUUID(
		"sc_company.work_schedules_days",
		form,
		"id",
		map[string]string{
			"weekday": "$%d::sc_company.weekday",
		},
	)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Weekday already exists for this work schedule", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create work schedule day", err)
		return
	}

	// invalidate caches
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), workScheduleDayPrefixList)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.WorkSchedulePrefixDetail, form.WorkSchedulesID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.WorkSchedulePrefixList)

	// re-fetch detail
	item, err := getWorkScheduleDayModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Work schedule day was created, but failed to reload the record", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Work schedule day created successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"work_schedules_days",
		utils.ActivityActionCreate,
		item.ID,
		item.ID.String(),
		"Berhasil menambahkan data hari jadwal kerja",
		item,
	)
}

// Update ...
func (WorkScheduleDayController) Update(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid work schedule day ID", nil)
		return
	}

	// validate form
	var form payloads.UpdateWorkScheduleDayForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	// normalize + validate relations if provided
	if form.Weekday != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.Weekday))
		form.Weekday = &v
	}
	if form.WorkSchedulesID != nil && !wsdCtrlWorkScheduleExists(c.Request.Context(), *form.WorkSchedulesID) {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule not found", nil)
		return
	}

	prev, err := getWorkScheduleDayModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule day not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load work schedule day before update", err)
		return
	}

	// update data
	aff, err := utils.FlexibleUpdateByID(
		"sc_company.work_schedules_days",
		form,
		"id", id,
		map[string]string{
			"weekday": "$%d::sc_company.weekday",
		},
	)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule day not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Weekday already exists for this work schedule", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update work schedule day", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule day not found", nil)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(workScheduleDayPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), workScheduleDayPrefixList)

	// get data
	item, err := getWorkScheduleDayModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Work schedule day was updated, but failed to reload the record", err)
		return
	}

	// invalidate caches
	if prev.WorkSchedulesID != uuid.Nil {
		utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.WorkSchedulePrefixDetail, prev.WorkSchedulesID))
	}
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.WorkSchedulePrefixDetail, item.WorkSchedulesID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.WorkSchedulePrefixList)

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Work schedule day updated successfully", item)

	changeDetail := utils.NewChangeDetail(prev, item)

	_ = utils.LogScCompanyActivity(
		c,
		"work_schedules_days",
		utils.ActivityActionUpdate,
		item.ID,
		item.ID.String(),
		"Mengubah data hari jadwal kerja",
		changeDetail,
	)
}

// Delete ...
func (WorkScheduleDayController) Delete(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid work schedule day ID", nil)
		return
	}

	// get data
	item, err := getWorkScheduleDayModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule day not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load work schedule day before deletion", err)
		return
	}

	// delete data
	aff, err := utils.FlexibleDeleteByID("sc_company.work_schedules_days", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete work schedule day", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Work schedule day not found", nil)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(workScheduleDayPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), workScheduleDayPrefixList)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.WorkSchedulePrefixDetail, item.WorkSchedulesID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.WorkSchedulePrefixList)

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Work schedule day deleted successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"work_schedules_days",
		utils.ActivityActionDelete,
		item.ID,
		item.ID.String(),
		"Berhasil menghapus data hari jadwal kerja",
		item,
	)
}
