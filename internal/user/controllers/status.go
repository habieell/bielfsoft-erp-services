package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/user/models"
	"example.com/jkerp/erp/backend/internal/user/payloads"
	"example.com/jkerp/erp/backend/internal/user/responses"
	"example.com/jkerp/erp/backend/utils"
)

// StatusController ...
type StatusController struct{}

var statusModel *models.StatusModel

// getStatusModel ...
func getStatusModel() *models.StatusModel {
	if statusModel == nil {
		statusModel = models.NewStatusModel(utils.Cache{R: db.GetRedis()})
	}
	return statusModel
}

const (
	statusPrefixDetail = models.StatusPrefixDetail
	statusPrefixList   = models.StatusPrefixList
)

// GetAll ...
func (StatusController) GetAll(c *gin.Context) {
	var userIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			userIDPtr = &id
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
			return
		}
	}

	q := responses.StatusQuery{
		Search:        strings.TrimSpace(c.Query("search")),
		UserID:        userIDPtr,
		MaritalStatus: strings.ToUpper(strings.TrimSpace(c.Query("marital_status"))),
		TaxStatus:     strings.ToUpper(strings.TrimSpace(c.Query("tax_status"))),
		Sort:          strings.TrimSpace(c.Query("sort")),
		Order:         strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getStatusModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve statuses", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Statuses retrieved successfully", meta, items)
}

// GetOne ...
func (StatusController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid status ID", nil)
		return
	}

	item, err := getStatusModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Status not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve status", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Status retrieved successfully", item)
}

// Create ...
func (StatusController) Create(c *gin.Context) {
	var form payloads.CreateStatusForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if !MustUserExist(c, form.UserID) {
		return
	}

	form.MaritalStatus = strings.ToUpper(strings.TrimSpace(form.MaritalStatus))
	form.TaxStatus = strings.ToUpper(strings.TrimSpace(form.TaxStatus))

	id, err := utils.FlexibleInsertReturnUUID(
		"sc_user.statuses",
		form,
		"id",
		map[string]string{
			"marital_status": "$%d::sc_user.marital_status",
			"tax_status":     "$%d::sc_user.tax_status",
		},
	)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create status", err)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateLists(cache, c.Request.Context(), statusPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, form.UserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getStatusModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Status was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Status created successfully", item)
}

// Update ...
func (StatusController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid status ID", nil)
		return
	}

	oldItem, err := getStatusModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Status not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load status before update", err)
		return
	}

	var form payloads.UpdateStatusForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if form.MaritalStatus != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.MaritalStatus))
		form.MaritalStatus = &v
	}
	if form.TaxStatus != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.TaxStatus))
		form.TaxStatus = &v
	}

	if !MustUserIfProvided(c, form.UserID) {
		return
	}

	aff, err := utils.FlexibleUpdateByID(
		"sc_user.statuses",
		form,
		"id", id,
		map[string]string{
			"marital_status": "$%d::sc_user.marital_status",
			"tax_status":     "$%d::sc_user.tax_status",
		},
	)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Status not found or no fields to update", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update status", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Status not found", nil)
		return
	}

	newUserID := oldItem.UserID
	if form.UserID != nil {
		newUserID = *form.UserID
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(statusPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), statusPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, oldItem.UserID))
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, newUserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	item, err := getStatusModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Status was updated, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Status updated successfully", item)
}

// Delete ...
func (StatusController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid status ID", nil)
		return
	}

	item, err := getStatusModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Status not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load status before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_user.statuses", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete status", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Status not found", nil)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(statusPrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), statusPrefixList)
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(models.UserPrefixDetail, item.UserID))
	utils.InvalidateLists(cache, c.Request.Context(), models.UserPrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Status deleted successfully", item)
}
