package controllers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	assetresp "example.com/jkerp/erp/backend/internal/assets/responses"
	"example.com/jkerp/erp/backend/utils"
)

// Driver ...
func (VehicleUsageController) Driver(c *gin.Context) {
	rawOffice := strings.TrimSpace(c.Query("office_id"))
	if rawOffice == "" {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "office_id is required", nil)
		return
	}
	officeID, err := uuid.Parse(rawOffice)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
		return
	}

	rawStart := strings.TrimSpace(c.Query("start_date"))
	if rawStart == "" {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "start_date is required", nil)
		return
	}
	startDate, err := time.Parse("2006-01-02", rawStart)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid start_date", nil)
		return
	}

	rawEnd := strings.TrimSpace(c.Query("end_date"))
	if rawEnd == "" {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "end_date is required", nil)
		return
	}
	endDate, err := time.Parse("2006-01-02", rawEnd)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid end_date", nil)
		return
	}

	if endDate.Before(startDate) {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "end_date must be >= start_date", nil)
		return
	}

	startSec := 0
	endSec := 86400

	rawStartTime := strings.TrimSpace(c.Query("start_time"))
	rawEndTime := strings.TrimSpace(c.Query("end_time"))

	if rawStartTime != "" || rawEndTime != "" {
		if rawStartTime == "" {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "start_time is required if end_time is provided", nil)
			return
		}
		if rawEndTime == "" {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "end_time is required if start_time is provided", nil)
			return
		}

		ss, err := parseClockToSeconds(rawStartTime)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid start_time", nil)
			return
		}
		es, err := parseClockToSeconds(rawEndTime)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid end_time", nil)
			return
		}
		if es <= ss {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "end_time must be after start_time", nil)
			return
		}

		startSec = ss
		endSec = es
	}

	page := 1
	if p, _ := strconv.Atoi(c.DefaultQuery("page", "1")); p > 0 {
		page = p
	}
	perPage := 10
	if pp, _ := strconv.Atoi(c.DefaultQuery("per_page", "10")); pp > 0 {
		perPage = pp
	}

	q := assetresp.VehicleUsageDriverQuery{
		Search:      strings.TrimSpace(c.Query("search")),
		OfficeID:    officeID,
		StartDate:   startDate,
		EndDate:     endDate,
		StartSecond: startSec,
		EndSecond:   endSec,
		Sort:        strings.TrimSpace(c.Query("sort")),
		Order:       strings.TrimSpace(c.Query("order")),
		Page:        page,
		PerPage:     perPage,
	}

	items, meta, err := getVehicleUsageModel().GetDrivers(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve drivers", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Drivers retrieved successfully", meta, items)
}

// parseClockToSeconds ...
func parseClockToSeconds(raw string) (int, error) {
	if strings.Contains(raw, "T") {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return 0, err
		}
		u := t.UTC()
		return u.Hour()*3600 + u.Minute()*60 + u.Second(), nil
	}

	if t, err := time.Parse("15:04:05", raw); err == nil {
		return t.Hour()*3600 + t.Minute()*60 + t.Second(), nil
	}

	t, err := time.Parse("15:04", raw)
	if err != nil {
		return 0, err
	}
	return t.Hour()*3600 + t.Minute()*60 + t.Second(), nil
}
