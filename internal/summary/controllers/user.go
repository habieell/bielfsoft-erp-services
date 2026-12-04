package controllers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/summary/models"
	"example.com/jkerp/erp/backend/utils"
)

type UserSummaryController struct{}

var userSummaryModel *models.UserSummaryModel

func getUserSummaryModel() *models.UserSummaryModel {
	if userSummaryModel == nil {
		userSummaryModel = models.NewUserSummaryModel(utils.Cache{R: db.GetRedis()})
	}
	return userSummaryModel
}

func (UserSummaryController) Global(c *gin.Context) {
	now := time.Now()
	from, to, ok := parseUserSummaryDateRange(c, now)
	if !ok {
		return
	}

	out, err := getUserSummaryModel().GetSummary(c.Request.Context(), from, to)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve user summary", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "User summary retrieved successfully", out)
}

func parseUserSummaryDateRange(c *gin.Context, now time.Time) (time.Time, time.Time, bool) {
	layout := "2006-01-02"
	rawFrom := strings.TrimSpace(c.Query("start_date"))
	rawTo := strings.TrimSpace(c.Query("end_date"))

	to := utils.DateOnly(now)
	from := utils.DateOnly(now.AddDate(0, 0, -30))

	if rawTo != "" {
		tt, err := time.Parse(layout, rawTo)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid end_date (use YYYY-MM-DD)", nil)
			return time.Time{}, time.Time{}, false
		}
		to = utils.DateOnly(tt)
	}

	if rawFrom != "" {
		ff, err := time.Parse(layout, rawFrom)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid start_date (use YYYY-MM-DD)", nil)
			return time.Time{}, time.Time{}, false
		}
		from = utils.DateOnly(ff)
	}

	if from.After(to) {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "start_date must be <= end_date", nil)
		return time.Time{}, time.Time{}, false
	}

	return from, to, true
}
