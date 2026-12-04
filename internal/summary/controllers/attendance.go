package controllers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/summary/models"
	"example.com/jkerp/erp/backend/internal/summary/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AttendanceSummaryController ...
type AttendanceSummaryController struct{}

var (
	attendanceSummaryModel   *models.AttendanceSummaryModel
	attendanceMeSummaryModel *models.AttendanceMeSummaryModel
	attendanceReportModel    *models.AttendanceReportModel
)

var wibLoc = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return loc
}()

// nowWIB ...
func nowWIB() time.Time { return time.Now().In(wibLoc) }

// getAttendanceSummaryModel ...
func getAttendanceSummaryModel() *models.AttendanceSummaryModel {
	if attendanceSummaryModel == nil {
		attendanceSummaryModel = models.NewAttendanceSummaryModel(utils.Cache{R: db.GetRedis()})
	}
	return attendanceSummaryModel
}

// getAttendanceMeSummaryModel ...
func getAttendanceMeSummaryModel() *models.AttendanceMeSummaryModel {
	if attendanceMeSummaryModel == nil {
		attendanceMeSummaryModel = models.NewAttendanceMeSummaryModel(utils.Cache{R: db.GetRedis()})
	}
	return attendanceMeSummaryModel
}

// getAttendanceReportModel ...
func getAttendanceReportModel() *models.AttendanceReportModel {
	if attendanceReportModel == nil {
		attendanceReportModel = models.NewAttendanceReportModel(utils.Cache{R: db.GetRedis()})
	}
	return attendanceReportModel
}

// Global ...
func (AttendanceSummaryController) Global(c *gin.Context) {
	now := nowWIB()
	from, to, ok := parseAttendanceDateRange(c, now)
	if !ok {
		return
	}

	contractStatus := strings.TrimSpace(c.Query("contract_status"))
	if contractStatus == "" {
		contractStatus = "ACTIVE"
	}

	q := responses.AttendanceSummaryQuery{
		UserID:         nil,
		CompanyID:      uuidPtrFromQuery(c, "company_id"),
		OfficeID:       uuidPtrFromQuery(c, "office_id"),
		DepartmentID:   uuidPtrFromQuery(c, "department_id"),
		PositionID:     uuidPtrFromQuery(c, "position_id"),
		ContractStatus: strings.ToUpper(strings.TrimSpace(contractStatus)),
		FromDate:       from,
		ToDate:         to,
	}

	out, err := getAttendanceSummaryModel().GetSummary(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve attendance summary", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Attendance summary retrieved successfully", out)
}

// Me ...
func (AttendanceSummaryController) Me(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	now := nowWIB()
	from, to, ok := parseAttendanceDateRange(c, now)
	if !ok {
		return
	}

	contractStatus := strings.TrimSpace(c.Query("contract_status"))
	if contractStatus == "" {
		contractStatus = "ACTIVE"
	}

	q := responses.AttendanceSummaryQuery{
		UserID:         &userID,
		ContractStatus: strings.ToUpper(strings.TrimSpace(contractStatus)),
		FromDate:       from,
		ToDate:         to,
	}

	out, err := getAttendanceMeSummaryModel().GetSummary(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve attendance summary", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Attendance summary retrieved successfully", out)
}

// Report ...
func (AttendanceSummaryController) Report(c *gin.Context) {
	now := nowWIB()
	month, year, ok := parseReportMonthYear(c, now)
	if !ok {
		return
	}

	q := responses.AttendanceReportQuery{
		Month:        month,
		Year:         year,
		CompanyID:    uuidPtrFromQuery(c, "company_id"),
		OfficeID:     uuidPtrFromQuery(c, "office_id"),
		DepartmentID: uuidPtrFromQuery(c, "department_id"),
		PositionID:   uuidPtrFromQuery(c, "position_id"),
		UserID:       uuidPtrFromQuery(c, "user_id"),
	}

	out, err := getAttendanceReportModel().GetReport(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve attendance report", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Attendance report retrieved successfully", out)
}

// uuidPtrFromQuery ...
func uuidPtrFromQuery(c *gin.Context, key string) *uuid.UUID {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return nil
	}
	return utils.UUIDPtrFromString(raw)
}

// parseAttendanceDateRange ...
func parseAttendanceDateRange(c *gin.Context, now time.Time) (time.Time, time.Time, bool) {
	layout := "2006-01-02"
	rawFrom := strings.TrimSpace(c.Query("start_date"))
	rawTo := strings.TrimSpace(c.Query("end_date"))

	to := utils.DateOnly(now)
	from := utils.DateOnly(now.AddDate(0, 0, -30))

	if rawTo != "" {
		tt, err := time.ParseInLocation(layout, rawTo, wibLoc)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid end_date (use YYYY-MM-DD)", nil)
			return time.Time{}, time.Time{}, false
		}
		to = utils.DateOnly(tt)
	}

	if rawFrom != "" {
		ff, err := time.ParseInLocation(layout, rawFrom, wibLoc)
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

// parseReportMonthYear ...
func parseReportMonthYear(c *gin.Context, now time.Time) (int, int, bool) {
	rawMonth := strings.TrimSpace(c.Query("month"))
	rawYear := strings.TrimSpace(c.Query("year"))

	month := int(now.Month())
	year := now.Year()

	if rawMonth != "" {
		m, err := strconv.Atoi(rawMonth)
		if err != nil || m < 1 || m > 12 {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid month (use 1-12)", nil)
			return 0, 0, false
		}
		month = m
	}

	if rawYear != "" {
		y, err := strconv.Atoi(rawYear)
		if err != nil || y < 1900 || y > 3000 {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid year", nil)
			return 0, 0, false
		}
		year = y
	}

	return month, year, true
}
