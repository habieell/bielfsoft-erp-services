package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/internal/activity_log/models"
	"example.com/jkerp/erp/backend/internal/activity_log/responses"
	"example.com/jkerp/erp/backend/utils"
)

// ActivityLogController ...
type ActivityLogController struct{}

// activityLogModel ...
var activityLogModel *models.ActivityLogModel

// getActivityLogModel ...
func getActivityLogModel() *models.ActivityLogModel {
	if activityLogModel == nil {
		activityLogModel = models.NewActivityLogModel()
	}
	return activityLogModel
}

// parseUUIDQuery ...
func parseUUIDQuery(c *gin.Context, key string, fieldName string) (*uuid.UUID, bool) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return nil, true
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid "+fieldName, nil)
		return nil, false
	}
	return &id, true
}

// parseDateQuery ...
func parseDateQuery(c *gin.Context, key string, fieldName string) (*time.Time, bool) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return nil, true
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid "+fieldName+" format, use YYYY-MM-DD", nil)
		return nil, false
	}
	return &t, true
}

// GetAll ...
func (ActivityLogController) GetAll(c *gin.Context) {
	q := responses.ActivityLogQuery{
		Category: strings.ToUpper(strings.TrimSpace(c.Query("category"))),
		Action:   strings.ToUpper(strings.TrimSpace(c.Query("action"))),
		Search:   strings.TrimSpace(c.Query("search")),
		Sort:     strings.TrimSpace(c.Query("sort")),
		Order:    strings.TrimSpace(c.Query("order")),
	}

	if id, ok := parseUUIDQuery(c, "id", "id"); !ok {
		return
	} else {
		q.ID = id
	}
	if id, ok := parseUUIDQuery(c, "user_id", "user_id"); !ok {
		return
	} else {
		q.UserID = id
	}
	if id, ok := parseUUIDQuery(c, "company_id", "company_id"); !ok {
		return
	} else {
		q.CompanyID = id
	}
	if id, ok := parseUUIDQuery(c, "office_id", "office_id"); !ok {
		return
	} else {
		q.OfficeID = id
	}
	if id, ok := parseUUIDQuery(c, "department_id", "department_id"); !ok {
		return
	} else {
		q.DepartmentID = id
	}
	if id, ok := parseUUIDQuery(c, "position_id", "position_id"); !ok {
		return
	} else {
		q.PositionID = id
	}

	if t, ok := parseDateQuery(c, "start_date", "start_date"); !ok {
		return
	} else {
		q.StartAt = t
	}
	if t, ok := parseDateQuery(c, "end_date", "end_date"); !ok {
		return
	} else {
		q.EndAt = t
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

	items, meta, err := getActivityLogModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve activity logs", err)
		return
	}

	respItems := responses.BuildActivityLogResponses(items)

	utils.PaginationResponse(c, false, http.StatusOK, "Activity logs retrieved successfully", meta, respItems)
}

// GetOne ...
func (ActivityLogController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid activity log ID", nil)
		return
	}

	item, err := getActivityLogModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Activity log not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve activity log", err)
		return
	}

	respItem := responses.BuildActivityLogResponse(item)

	utils.StandarizedResponse(c, false, http.StatusOK, "Activity log retrieved successfully", respItem)
}

// GetMyLogs ...
func (ActivityLogController) GetMyLogs(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	q := responses.ActivityLogQuery{
		Category: strings.ToUpper(strings.TrimSpace(c.Query("category"))),
		Action:   strings.ToUpper(strings.TrimSpace(c.Query("action"))),
		Search:   strings.TrimSpace(c.Query("search")),
		Sort:     strings.TrimSpace(c.Query("sort")),
		Order:    strings.TrimSpace(c.Query("order")),
	}

	if id, ok := parseUUIDQuery(c, "company_id", "company_id"); !ok {
		return
	} else {
		q.CompanyID = id
	}
	if id, ok := parseUUIDQuery(c, "office_id", "office_id"); !ok {
		return
	} else {
		q.OfficeID = id
	}
	if id, ok := parseUUIDQuery(c, "department_id", "department_id"); !ok {
		return
	} else {
		q.DepartmentID = id
	}
	if id, ok := parseUUIDQuery(c, "position_id", "position_id"); !ok {
		return
	} else {
		q.PositionID = id
	}

	if t, ok := parseDateQuery(c, "start_date", "start_date"); !ok {
		return
	} else {
		q.StartAt = t
	}
	if t, ok := parseDateQuery(c, "end_date", "end_date"); !ok {
		return
	} else {
		q.EndAt = t
	}

	q.UserID = &userID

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

	items, meta, err := getActivityLogModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve activity logs", err)
		return
	}

	respItems := responses.BuildActivityLogResponses(items)

	utils.PaginationResponse(c, false, http.StatusOK, "My activity logs retrieved successfully", meta, respItems)
}
