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

// PositionLevelController ...
type PositionLevelController struct{}

// positionLevelModel ...
var positionLevelModel *models.PositionLevelModel

// getPositionLevelModel ...
func getPositionLevelModel() *models.PositionLevelModel {
	if positionLevelModel == nil {
		positionLevelModel = models.NewPositionLevelModel(utils.Cache{R: db.GetRedis()})
	}
	return positionLevelModel
}

// prefix key ...
const (
	positionLevelPrefixDetail = "positionlevel"
	positionLevelPrefixList   = "positionlevels"
)

// GetAll ...
func (PositionLevelController) GetAll(c *gin.Context) {
	// params
	q := responses.PositionLevelQuery{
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
	items, meta, err := getPositionLevelModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve position levels", err)
		return
	}

	// response
	utils.PaginationResponse(c, false, http.StatusOK, "Position levels retrieved successfully", meta, items)
}

// GetOne ...
func (PositionLevelController) GetOne(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid position level ID", nil)
		return
	}

	// get data
	item, err := getPositionLevelModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Position level not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve position level", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Position level retrieved successfully", item)
}

// Create ...
func (PositionLevelController) Create(c *gin.Context) {
	// validate form
	var form payloads.CreatePositionLevelForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	// insert data
	id, err := utils.FlexibleInsertReturnUUID("sc_company.position_levels", form, "id", nil)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Position level name already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create position level", err)
		return
	}

	// invalidate caches
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), positionLevelPrefixList)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.PositionPrefixList)

	// re-fetch detail
	item, err := getPositionLevelModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Position level was created, but failed to reload the record", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Position level created successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"position_levels",
		utils.ActivityActionCreate,
		item.ID,
		item.ID.String(),
		"Berhasil menambahkan data level jabatan",
		item,
	)
}

// Update ...
func (PositionLevelController) Update(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid position level ID", nil)
		return
	}

	// validate form
	var form payloads.UpdatePositionLevelForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	oldItem, err := getPositionLevelModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Position level not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load position level before update", err)
		return
	}

	// update data
	aff, err := utils.FlexibleUpdateByID("sc_company.position_levels", form, "id", id, nil)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Position level not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Position level name already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update position level", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Position level not found", nil)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(positionLevelPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), positionLevelPrefixList)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.PositionPrefixList)

	// get data
	item, err := getPositionLevelModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Position level was updated, but failed to reload the record", err)
		return
	}

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Position level updated successfully", item)

	changeDetail := utils.NewChangeDetail(oldItem, item)

	_ = utils.LogScCompanyActivity(
		c,
		"position_levels",
		utils.ActivityActionUpdate,
		item.ID,
		item.ID.String(),
		"Mengubah data level jabatan",
		changeDetail,
	)
}

// Delete ...
func (PositionLevelController) Delete(c *gin.Context) {
	// params
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid position level ID", nil)
		return
	}

	// get data
	item, err := getPositionLevelModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Position level not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load position level before deletion", err)
		return
	}

	// delete data
	aff, err := utils.FlexibleDeleteByID("sc_company.position_levels", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete position level", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Position level not found", nil)
		return
	}

	// invalidate caches
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(positionLevelPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), positionLevelPrefixList)
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.PositionPrefixList)

	// response
	utils.StandarizedResponse(c, false, http.StatusOK, "Position level deleted successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"position_levels",
		utils.ActivityActionDelete,
		item.ID,
		item.ID.String(),
		"Berhasil menghapus data level jabatan",
		item,
	)
}
