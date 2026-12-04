package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/attendance/models"
	"example.com/jkerp/erp/backend/internal/attendance/payloads"
	"example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/utils"
)

const (
	annualLeaveBalancePrefixDetail = "annual-leave-balance"
	annualLeaveBalancePrefixList   = "annual-leave-balances"
)

// AnnualLeaveBalanceController ...
type AnnualLeaveBalanceController struct{}

// parseBoolQuery ...
func parseBoolQuery(raw string) (*bool, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

var annualLeaveBalanceModel *models.AnnualLeaveBalanceModel

// getAnnualLeaveBalanceModel ...
func getAnnualLeaveBalanceModel() *models.AnnualLeaveBalanceModel {
	if annualLeaveBalanceModel == nil {
		annualLeaveBalanceModel = models.NewAnnualLeaveBalanceModel(utils.Cache{R: db.GetRedis()})
	}
	return annualLeaveBalanceModel
}

// GetAll ...
func (AnnualLeaveBalanceController) GetAll(c *gin.Context) {
	userIDRaw := strings.TrimSpace(c.Query("user_id"))
	var userIDPtr *uuid.UUID
	if userIDRaw != "" {
		id, err := uuid.Parse(userIDRaw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user_id", nil)
			return
		}
		userIDPtr = &id
	}

	var yearPtr *int
	if ys := strings.TrimSpace(c.Query("year")); ys != "" {
		yi, err := strconv.Atoi(ys)
		if err != nil || yi <= 0 {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid year", nil)
			return
		}
		yearPtr = &yi
	}

	var activeOnPtr *time.Time
	if ds := strings.TrimSpace(c.Query("active_on")); ds != "" {
		d, err := time.Parse("2006-01-02", ds)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid active_on date format, expected YYYY-MM-DD", nil)
			return
		}
		activeOnPtr = &d
	}

	hasRemainingPtr, errBool := parseBoolQuery(c.Query("has_remaining"))
	if errBool != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid has_remaining value", nil)
		return
	}

	q := responses.AnnualLeaveBalanceQuery{
		Search:       strings.TrimSpace(c.Query("search")),
		UserID:       userIDPtr,
		Year:         yearPtr,
		ActiveOn:     activeOnPtr,
		HasRemaining: hasRemainingPtr,
		Sort:         strings.TrimSpace(c.Query("sort")),
		Order:        strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getAnnualLeaveBalanceModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve annual leave balances", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Annual leave balances retrieved successfully", meta, items)
}

// GetOne ...
func (AnnualLeaveBalanceController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid annual leave balance ID", nil)
		return
	}

	item, err := getAnnualLeaveBalanceModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Annual leave balance not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve annual leave balance", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Annual leave balance retrieved successfully", item)
}

// Create ...
func (AnnualLeaveBalanceController) Create(c *gin.Context) {
	var form payloads.CreateAnnualLeaveBalanceForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	id, err := utils.FlexibleInsertReturnUUID(
		"sc_attendance.annual_leave_balances",
		form,
		"id",
		nil,
	)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Annual leave balance already exists for this user and period", nil)
			return
		}
		if strings.Contains(err.Error(), "fk_alb_user") {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "User not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create annual leave balance", err)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateLists(cache, c.Request.Context(), annualLeaveBalancePrefixList)

	item, err := getAnnualLeaveBalanceModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Annual leave balance was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Annual leave balance created successfully", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryLeave,
		"annual_leave_balances",
		utils.ActivityActionCreate,
		&id,
		"",
		"Berhasil menambahkan data saldo cuti tahunan",
		item,
	)
}

// Update ...
func (AnnualLeaveBalanceController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid annual leave balance ID", nil)
		return
	}

	var form payloads.UpdateAnnualLeaveBalanceForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	oldItem, err := getAnnualLeaveBalanceModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Annual leave balance not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load annual leave balance before update", err)
		return
	}

	aff, err := utils.FlexibleUpdateByID(
		"sc_attendance.annual_leave_balances",
		form,
		"id", id,
		nil,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Annual leave balance not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Annual leave balance already exists for this user and period", nil)
			return
		}
		if strings.Contains(err.Error(), "fk_alb_user") {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "User not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update annual leave balance", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Annual leave balance not found", nil)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(annualLeaveBalancePrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), annualLeaveBalancePrefixList)

	item, err := getAnnualLeaveBalanceModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Annual leave balance was updated, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Annual leave balance updated successfully", item)

	changeDetail := utils.NewChangeDetail(oldItem, item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryLeave,
		"annual_leave_balances",
		utils.ActivityActionUpdate,
		&id,
		"",
		"Mengubah data saldo cuti tahunan",
		changeDetail,
	)
}

// Delete ...
func (AnnualLeaveBalanceController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid annual leave balance ID", nil)
		return
	}

	item, err := getAnnualLeaveBalanceModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Annual leave balance not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load annual leave balance before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_attendance.annual_leave_balances", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete annual leave balance", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Annual leave balance not found", nil)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	utils.InvalidateDetail(cache, c.Request.Context(), utils.DetailKey(annualLeaveBalancePrefixDetail, id))
	utils.InvalidateLists(cache, c.Request.Context(), annualLeaveBalancePrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Annual leave balance deleted successfully", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryLeave,
		"annual_leave_balances",
		utils.ActivityActionDelete,
		&id,
		"",
		"Berhasil menghapus data saldo cuti tahunan",
		item,
	)
}
