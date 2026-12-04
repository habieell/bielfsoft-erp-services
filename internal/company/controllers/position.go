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

// PositionController ...
type PositionController struct{}

// positionModel ...
var positionModel *models.PositionModel

// getPositionModel ...
func getPositionModel() *models.PositionModel {
	if positionModel == nil {
		positionModel = models.NewPositionModel(utils.Cache{R: db.GetRedis()})
	}
	return positionModel
}

// prefix key ...
const (
	positionPrefixDetail = "position"
	positionPrefixList   = "positions"
)

// GetAll ...
func (PositionController) GetAll(c *gin.Context) {
	// params
	var deptIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("department_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			deptIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid department ID", nil)
			return
		}
	}
	var lvlIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("position_level_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			lvlIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid position level ID", nil)
			return
		}
	}

	q := responses.PositionQuery{
		Search:          strings.TrimSpace(c.Query("search")),
		DepartmentID:    deptIDPtr,
		PositionLevelID: lvlIDPtr,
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
	items, meta, err := getPositionModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve positions", err)
		return
	}

	// response
	utils.PaginationResponse(c, false, http.StatusOK, "Positions retrieved successfully", meta, items)
}

// GetOne ...
func (PositionController) GetOne(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid position ID", nil)
		return
	}

	// get data
	item, err := getPositionModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Position not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve position", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Position retrieved successfully", item)
}

// Create ...
func (PositionController) Create(c *gin.Context) {
	// validate form
	var form payloads.CreatePositionForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	// check department id
	if !MustDepartmentExist(c, form.DepartmentID) {
		return
	}

	// check position id
	if !MustPositionLevelExist(c, form.PositionLevelID) {
		return
	}

	// insert data
	id, err := utils.FlexibleInsertReturnUUID("sc_company.positions", form, "id", nil)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Position name already exists in this department", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create position", err)
		return
	}

	// invalidate caches
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), positionPrefixList)

	// re-fetch detail
	item, err := getPositionModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Position was created, but failed to reload the record", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Position created successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"positions",
		utils.ActivityActionCreate,
		item.ID,
		item.ID.String(),
		"Berhasil menambahkan data jabatan",
		item,
	)
}

// Update ...
func (PositionController) Update(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid position ID", nil)
		return
	}

	// validate form
	var form payloads.UpdatePositionForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	oldItem, err := getPositionModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Position not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load position before update", err)
		return
	}

	// check department id
	if !MustDepartmentIfProvided(c, form.DepartmentID) {
		return
	}

	// check position id
	if !MustPositionLevelIfProvided(c, form.PositionLevelID) {
		return
	}

	// update data
	aff, err := utils.FlexibleUpdateByID("sc_company.positions", form, "id", id, nil)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Position not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Position name already exists in this department", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update position", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Position not found", nil)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(positionPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), positionPrefixList)

	// get data
	item, err := getPositionModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Position was updated, but failed to reload the record", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Position updated successfully", item)

	changeDetail := utils.NewChangeDetail(oldItem, item)

	_ = utils.LogScCompanyActivity(
		c,
		"positions",
		utils.ActivityActionUpdate,
		item.ID,
		item.ID.String(),
		"Mengubah data jabatan",
		changeDetail,
	)
}

// Delete ...
func (PositionController) Delete(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid position ID", nil)
		return
	}

	// get data
	item, err := getPositionModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Position not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load position before deletion", err)
		return
	}

	// delete data
	aff, err := utils.FlexibleDeleteByID("sc_company.positions", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete position", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Position not found", nil)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(positionPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), positionPrefixList)

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Position deleted successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"positions",
		utils.ActivityActionDelete,
		item.ID,
		item.ID.String(),
		"Berhasil menghapus data jabatan",
		item,
	)
}
