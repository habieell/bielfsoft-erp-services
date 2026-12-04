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

// JobdeskController ...
type JobdeskController struct{}

// jobdeskModel ...
var jobdeskModel *models.JobdeskModel

// getJobdeskModel ...
func getJobdeskModel() *models.JobdeskModel {
	if jobdeskModel == nil {
		jobdeskModel = models.NewJobdeskModel(utils.Cache{R: db.GetRedis()})
	}
	return jobdeskModel
}

// prefix key ...
const (
	jobdeskPrefixDetail = "jobdesk"
	jobdeskPrefixList   = "jobdesks"
)

// GetAll ...
func (JobdeskController) GetAll(c *gin.Context) {
	// params
	var posIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("position_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			posIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid position ID", nil)
			return
		}
	}

	q := responses.JobdeskQuery{
		Search:     strings.TrimSpace(c.Query("search")),
		PositionID: posIDPtr,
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
	items, meta, err := getJobdeskModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve jobdesk", err)
		return
	}

	// response
	utils.PaginationResponse(c, false, http.StatusOK, "Jobdesk retrieved successfully", meta, items)
}

// GetOne ...
func (JobdeskController) GetOne(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid jobdesk ID", nil)
		return
	}

	// get data
	item, err := getJobdeskModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Jobdesk not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve jobdesk", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Jobdesk retrieved successfully", item)
}

// Create ...
func (JobdeskController) Create(c *gin.Context) {
	// validate form
	var form payloads.CreateJobdeskForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	// normalize task
	form.Task = strings.TrimSpace(form.Task)
	if form.Task == "" {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Task is required", nil)
		return
	}

	// check position id
	if !MustPositionExist(c, form.PositionID) {
		return
	}

	// insert data
	id, err := utils.FlexibleInsertReturnUUID("sc_company.jobdesk", form, "id", nil)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "This task already exists for the given position", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create jobdesk", err)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(jobdeskPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), jobdeskPrefixList)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.PositionPrefixDetail, form.PositionID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.PositionPrefixList)

	// re-fetch detail
	item, err := getJobdeskModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Jobdesk was created, but failed to reload the record", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Jobdesk created successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"jobdesk",
		utils.ActivityActionCreate,
		item.ID,
		item.ID.String(),
		"Berhasil menambahkan data jobdesk",
		item,
	)
}

// Update ...
func (JobdeskController) Update(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid jobdesk ID", nil)
		return
	}

	prev, err := getJobdeskModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Jobdesk not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load jobdesk before update", err)
		return
	}

	// validate form
	var form payloads.UpdateJobdeskForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	// normalize task if provided
	if form.Task != nil {
		t := strings.TrimSpace(*form.Task)
		if t == "" {
			form.Task = nil
		} else {
			form.Task = &t
		}
	}

	// check position id if provided
	if !MustPositionIfProvided(c, form.PositionID) {
		return
	}

	// update data
	aff, err := utils.FlexibleUpdateByID("sc_company.jobdesk", form, "id", id, nil)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Jobdesk not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "This task already exists for the given position", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update jobdesk", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Jobdesk not found", nil)
		return
	}

	// invalidate caches (jobdesk)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(jobdeskPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), jobdeskPrefixList)

	// reload item
	item, err := getJobdeskModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Jobdesk was updated, but failed to reload the record", err)
		return
	}

	// invalidate caches for positions (old & new)
	if prev.ID != uuid.Nil {
		utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.PositionPrefixDetail, prev.PositionID))
	}
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.PositionPrefixDetail, item.PositionID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.PositionPrefixList)

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Jobdesk updated successfully", item)

	changeDetail := utils.NewChangeDetail(prev, item)

	_ = utils.LogScCompanyActivity(
		c,
		"jobdesk",
		utils.ActivityActionUpdate,
		item.ID,
		item.ID.String(),
		"Mengubah data jobdesk",
		changeDetail,
	)
}

// Delete ...
func (JobdeskController) Delete(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid jobdesk ID", nil)
		return
	}

	// get data
	item, err := getJobdeskModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Jobdesk not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load jobdesk before deletion", err)
		return
	}

	// delete data
	aff, err := utils.FlexibleDeleteByID("sc_company.jobdesk", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete jobdesk", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Jobdesk not found", nil)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(jobdeskPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), jobdeskPrefixList)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.PositionPrefixDetail, item.PositionID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.PositionPrefixList)

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Jobdesk deleted successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"jobdesk",
		utils.ActivityActionDelete,
		item.ID,
		item.ID.String(),
		"Berhasil menghapus data jobdesk",
		item,
	)
}
