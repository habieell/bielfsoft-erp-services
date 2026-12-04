package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/db"
	calmodels "example.com/jkerp/erp/backend/internal/calendar/models"
	calpayload "example.com/jkerp/erp/backend/internal/calendar/payloads"
	calresp "example.com/jkerp/erp/backend/internal/calendar/responses"
	"example.com/jkerp/erp/backend/utils"
)

// CalendarController ...
type CalendarController struct{}

// calendarModel ...
var calendarModel *calmodels.CalendarModel

// getCalendarModel ...
func getCalendarModel() *calmodels.CalendarModel {
	if calendarModel == nil {
		calendarModel = calmodels.NewCalendarModel(utils.Cache{R: db.GetRedis()})
	}
	return calendarModel
}

// GenerateYear ...
func (CalendarController) GenerateYear(c *gin.Context) {
	rawYear := strings.TrimSpace(c.Param("year"))
	year, err := strconv.Atoi(rawYear)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid year", nil)
		return
	}

	err = getCalendarModel().GenerateYear(c.Request.Context(), year)
	if err != nil {
		if err.Error() == "invalid_year" {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Year out of supported range", nil)
			return
		}
		if err.Error() == "year_already_generated" {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Kalender tahun "+rawYear+" sudah pernah digenerate dan tidak dapat digenerate ulang", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Gagal menghasilkan kalender tahun "+rawYear, err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Kalender tahun "+rawYear+" berhasil digenerate", gin.H{"year": year})

	_ = utils.LogScCalendarActivity(
		c,
		"days",
		utils.ActivityActionCreate,
		rawYear,
		"Berhasil menghasilkan kalender tahun "+rawYear,
		gin.H{"year": year},
	)
}

// GetYears ...
func (CalendarController) GetYears(c *gin.Context) {
	q := calresp.YearQuery{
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

	items, meta, err := getCalendarModel().GetYears(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve calendar years", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Calendar years retrieved successfully", meta, items)
}

// ListYears ...
func (cc CalendarController) ListYears(c *gin.Context) {
	cc.GetYears(c)
}

// GetDays ...
func (CalendarController) GetDays(c *gin.Context) {
	var yearPtr *int
	if raw := strings.TrimSpace(c.Query("year")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid year", nil)
			return
		}
		yearPtr = &v
	}

	var monthPtr *int
	if raw := strings.TrimSpace(c.Query("month")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > 12 {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid month", nil)
			return
		}
		monthPtr = &v
	}

	parseDateQuery := func(param, label string) (*time.Time, bool) {
		raw := strings.TrimSpace(c.Query(param))
		if raw == "" {
			return nil, true
		}
		s := raw
		tm, err := utils.ParseDatePtr(&s)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid "+label+" date format (expected YYYY-MM-DD)", nil)
			return nil, false
		}
		return tm, true
	}

	parseBoolQuery := func(param, label string) (*bool, bool) {
		raw := strings.TrimSpace(c.Query(param))
		if raw == "" {
			return nil, true
		}
		if raw == "true" || raw == "false" {
			v := raw == "true"
			return &v, true
		}
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid "+label, nil)
		return nil, false
	}

	from, ok := parseDateQuery("from", "from")
	if !ok {
		return
	}
	to, ok := parseDateQuery("to", "to")
	if !ok {
		return
	}

	isWorkingDay, ok := parseBoolQuery("is_working_day", "is_working_day")
	if !ok {
		return
	}
	isHoliday, ok := parseBoolQuery("is_holiday", "is_holiday")
	if !ok {
		return
	}
	isNationalHoliday, ok := parseBoolQuery("is_national_holiday", "is_national_holiday")
	if !ok {
		return
	}
	isJointLeave, ok := parseBoolQuery("is_joint_leave", "is_joint_leave")
	if !ok {
		return
	}
	isWeekend, ok := parseBoolQuery("is_weekend", "is_weekend")
	if !ok {
		return
	}

	q := calresp.DayQuery{
		Search:            strings.TrimSpace(c.Query("search")),
		Year:              yearPtr,
		Month:             monthPtr,
		From:              from,
		To:                to,
		IsWorkingDay:      isWorkingDay,
		IsHoliday:         isHoliday,
		IsNationalHoliday: isNationalHoliday,
		IsJointLeave:      isJointLeave,
		IsWeekend:         isWeekend,
		Type:              strings.TrimSpace(c.Query("type")),
		Sort:              strings.TrimSpace(c.Query("sort")),
		Order:             strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getCalendarModel().GetDays(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve calendar days", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Calendar days retrieved successfully", meta, items)
}

// ListDays ...
func (cc CalendarController) ListDays(c *gin.Context) {
	cc.GetDays(c)
}

// GetDay ...
func (CalendarController) GetDay(c *gin.Context) {
	raw := strings.TrimSpace(c.Param("date"))
	if raw == "" {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid date", nil)
		return
	}
	s := raw
	tm, err := utils.ParseDatePtr(&s)
	if err != nil || tm == nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid date format (expected YYYY-MM-DD)", nil)
		return
	}

	item, err := getCalendarModel().GetDay(c.Request.Context(), *tm)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Calendar day not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve calendar day", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Calendar day retrieved successfully", item)
}

// UpdateDay ...
func (CalendarController) UpdateDay(c *gin.Context) {
	raw := strings.TrimSpace(c.Param("date"))
	if raw == "" {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid date", nil)
		return
	}
	s := raw
	tm, err := utils.ParseDatePtr(&s)
	if err != nil || tm == nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid date format (expected YYYY-MM-DD)", nil)
		return
	}

	var form calpayload.UpdateDayForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	oldItem, err := getCalendarModel().GetDay(c.Request.Context(), *tm)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Calendar day not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load calendar day before update", err)
		return
	}

	item, err := getCalendarModel().UpdateDay(c.Request.Context(), *tm, form)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Calendar day not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update calendar day", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Calendar day updated successfully", item)

	changeDetail := utils.NewChangeDetail(oldItem, item)

	_ = utils.LogScCalendarActivity(
		c,
		"days",
		utils.ActivityActionUpdate,
		raw,
		"Mengubah data hari kalender",
		changeDetail,
	)
}

// DeleteDay ...
func (CalendarController) DeleteDay(c *gin.Context) {
	raw := strings.TrimSpace(c.Param("date"))
	if raw == "" {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid date", nil)
		return
	}
	s := raw
	tm, err := utils.ParseDatePtr(&s)
	if err != nil || tm == nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid date format (expected YYYY-MM-DD)", nil)
		return
	}

	oldItem, err := getCalendarModel().GetDay(c.Request.Context(), *tm)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Calendar day not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load calendar day before deletion", err)
		return
	}

	err = getCalendarModel().DeleteDay(c.Request.Context(), *tm)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Calendar day not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete calendar day", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Calendar day deleted successfully", gin.H{"date": raw})

	_ = utils.LogScCalendarActivity(
		c,
		"days",
		utils.ActivityActionDelete,
		raw,
		"Berhasil menghapus hari kalender",
		oldItem,
	)
}

// BulkUpdateDays ...
func (CalendarController) BulkUpdateDays(c *gin.Context) {
	var form calpayload.BulkUpdateDayForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}
	if len(form.Items) == 0 {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "items is required and cannot be empty", nil)
		return
	}

	var results []calresp.Day
	for _, it := range form.Items {
		s := strings.TrimSpace(it.Date)
		if s == "" {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "date is required for all items", nil)
			return
		}
		tm, err := utils.ParseDatePtr(&s)
		if err != nil || tm == nil {
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid date format (expected YYYY-MM-DD): "+s, nil)
			return
		}

		oldItem, err := getCalendarModel().GetDay(c.Request.Context(), *tm)
		if err != nil {
			if err == sql.ErrNoRows {
				utils.StandarizedResponse(c, true, http.StatusNotFound, "Calendar day not found: "+s, nil)
				return
			}
			utils.FailErr(c, http.StatusInternalServerError, "Unable to load calendar day before update: "+s, err)
			return
		}

		updateForm := calpayload.UpdateDayForm{
			IsHoliday:         it.IsHoliday,
			IsNationalHoliday: it.IsNationalHoliday,
			IsJointLeave:      it.IsJointLeave,
			Description:       it.Description,
			Source:            it.Source,
			Ref:               it.Ref,
		}

		item, err := getCalendarModel().UpdateDay(c.Request.Context(), *tm, updateForm)
		if err != nil {
			if err == sql.ErrNoRows {
				utils.StandarizedResponse(c, true, http.StatusNotFound, "Calendar day not found: "+s, nil)
				return
			}
			utils.FailErr(c, http.StatusInternalServerError, "Unable to update calendar day: "+s, err)
			return
		}
		results = append(results, item)

		changeDetail := utils.NewChangeDetail(oldItem, item)

		_ = utils.LogScCalendarActivity(
			c,
			"days",
			utils.ActivityActionUpdate,
			s,
			"Mengubah data hari kalender",
			changeDetail,
		)
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Bulk calendar days updated successfully", results)
}
