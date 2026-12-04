package controllers

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/attendance/models"
	"example.com/jkerp/erp/backend/internal/attendance/payloads"
	"example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/s3config"
	"example.com/jkerp/erp/backend/utils"
)

// AttendanceController ...
type AttendanceController struct{}

var attendanceModel *models.AttendanceModel

var wibLoc = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return loc
}()

// nowWIB ...
func nowWIB() time.Time { return time.Now().In(wibLoc) }

// getAttendanceModel ...
func getAttendanceModel() *models.AttendanceModel {
	if attendanceModel == nil {
		attendanceModel = models.NewAttendanceModel(utils.Cache{R: db.GetRedis()})
	}
	return attendanceModel
}

// GetAll ...
func (AttendanceController) GetAll(c *gin.Context) {
	q := responses.AttendanceQuery{
		Search: strings.TrimSpace(c.Query("search")),
		Status: strings.TrimSpace(c.Query("status")),
		Sort:   strings.TrimSpace(c.Query("sort")),
		Order:  strings.TrimSpace(c.Query("order")),
	}
	if uid := strings.TrimSpace(c.Query("user_id")); uid != "" {
		if u, err := uuid.Parse(uid); err == nil {
			q.UserID = &u
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
			return
		}
	}
	if s := strings.TrimSpace(c.Query("from")); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			q.FromDate = &t
		}
	}
	if s := strings.TrimSpace(c.Query("to")); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			q.ToDate = &t
		}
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

	items, meta, err := getAttendanceModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve attendances", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Attendances retrieved successfully", meta, items)
}

// GetOne ...
func (AttendanceController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid attendance ID", nil)
		return
	}
	item, err := getAttendanceModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Attendance not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve attendance", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Attendance retrieved successfully", item)
}

// CheckIn ...
func (AttendanceController) CheckIn(c *gin.Context) {
	var form payloads.AttendanceCheckInForm
	if err := c.ShouldBind(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}
	file, header, err := c.Request.FormFile("photo_in")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusNotAcceptable, "Photo is required", nil)
		return
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			log.Printf("bucket: close file error: %v", cerr)
		}
	}()

	latF, err1 := strconv.ParseFloat(strings.TrimSpace(form.Lat), 64)
	lngF, err2 := strconv.ParseFloat(strings.TrimSpace(form.Lng), 64)
	if err1 != nil || err2 != nil || !utils.ValidLatLng(latF, lngF) {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid coordinates", nil)
		return
	}

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	now := nowWIB()
	attID, _, err := getAttendanceModel().StartCheckIn(c.Request.Context(), userID, now)
	if err != nil {
		switch err.Error() {
		case "already_checked_in":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Already checked in", nil)
			return
		case "attendance_exists":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Attendance already exists for today", nil)
			return
		case "no_active_contract":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "No active contract", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Unable to create attendance", err)
			return
		}
	}

	ct, sniffErr := utils.DetectContentTypeFromReader(file)
	if sniffErr != nil || ct == "application/octet-stream" {
		ct = utils.GuessContentTypeFromFilename(header.Filename)
	}
	ext := utils.GuessExtFromContentType(ct)

	att, err := getAttendanceModel().GetOne(c.Request.Context(), attID)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Attendance was prepared, but failed to reload the record", err)
		return
	}
	dir := "attendances/check-in/" + att.Date
	filename := attID.String() + "-in." + ext
	key := filepath.ToSlash("jkerp-erp/public/" + dir + "/" + filename)

	if _, err := s3config.S3Uploader.Upload(c, &s3.PutObjectInput{
		Bucket:      aws.String(s3config.SpaceName),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(ct),
		ACL:         s3types.ObjectCannedACLPublicRead,
	}); err != nil {
		utils.FailErr(c, http.StatusNotAcceptable, "Photo could not be uploaded", err)
		return
	}

	if err := getAttendanceModel().SaveCheckIn(c.Request.Context(), attID, now, fmt.Sprintf("%v", latF), fmt.Sprintf("%v", lngF), key); err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to store check-in", err)
		return
	}

	item, err := getAttendanceModel().GetOne(c.Request.Context(), attID)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Attendance was created, but failed to reload the record", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Attendance check-in created successfully", item)
}

// CheckOut ...
func (AttendanceController) CheckOut(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid attendance ID", nil)
		return
	}

	var form payloads.AttendanceCheckOutForm
	if err := c.ShouldBind(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}
	file, header, err := c.Request.FormFile("photo_out")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusNotAcceptable, "Photo is required", nil)
		return
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			log.Printf("bucket: close file error: %v", cerr)
		}
	}()

	latF, err1 := strconv.ParseFloat(strings.TrimSpace(form.Lat), 64)
	lngF, err2 := strconv.ParseFloat(strings.TrimSpace(form.Lng), 64)
	if err1 != nil || err2 != nil || !utils.ValidLatLng(latF, lngF) {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid coordinates", nil)
		return
	}

	ct, sniffErr := utils.DetectContentTypeFromReader(file)
	if sniffErr != nil || ct == "application/octet-stream" {
		ct = utils.GuessContentTypeFromFilename(header.Filename)
	}
	ext := utils.GuessExtFromContentType(ct)

	att, err := getAttendanceModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Attendance not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load attendance", err)
		return
	}
	dir := "attendances/check-out/" + att.Date
	filename := id.String() + "-out." + ext
	key := filepath.ToSlash("jkerp-erp/public/" + dir + "/" + filename)

	if _, err := s3config.S3Uploader.Upload(c, &s3.PutObjectInput{
		Bucket:      aws.String(s3config.SpaceName),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(ct),
		ACL:         s3types.ObjectCannedACLPublicRead,
	}); err != nil {
		utils.FailErr(c, http.StatusNotAcceptable, "Photo could not be uploaded", err)
		return
	}

	now := nowWIB()
	if err := getAttendanceModel().SaveCheckOut(c.Request.Context(), id, now, fmt.Sprintf("%v", latF), fmt.Sprintf("%v", lngF), key); err != nil {
		switch err.Error() {
		case "attendance_not_found":
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Attendance not found", nil)
			return
		case "already_checked_out":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Already checked out", nil)
			return
		case "no_checkin_found":
			utils.StandarizedResponse(c, true, http.StatusConflict, "No check-in found", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Unable to store check-out", err)
			return
		}
	}

	item, err := getAttendanceModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Attendance was updated, but failed to reload the record", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Attendance check-out updated successfully", item)
}

// UpdateNote ...
func (AttendanceController) UpdateNote(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid attendance ID", nil)
		return
	}

	var form payloads.AttendanceNoteForm
	if err := c.ShouldBindJSON(&form); err != nil || strings.TrimSpace(form.Note) == "" {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	item, err := getAttendanceModel().UpdateNote(c.Request.Context(), id, userID, form.Note)
	if err != nil {
		switch err.Error() {
		case "attendance_not_found":
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Attendance not found", nil)
			return
		case "forbidden":
			utils.StandarizedResponse(c, true, http.StatusForbidden, "Forbidden access", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Unable to update note", err)
			return
		}
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Attendance note updated successfully", item)
}

// Me ...
func (AttendanceController) Me(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	q := responses.AttendanceQuery{
		Search: strings.TrimSpace(c.Query("search")),
		Status: strings.TrimSpace(c.Query("status")),
		Sort:   strings.TrimSpace(c.Query("sort")),
		Order:  strings.TrimSpace(c.Query("order")),
	}
	if s := strings.TrimSpace(c.Query("from")); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			q.FromDate = &t
		}
	}
	if s := strings.TrimSpace(c.Query("to")); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			q.ToDate = &t
		}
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
	q.UserID = &userID

	items, meta, err := getAttendanceModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve attendances", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Attendances retrieved successfully", meta, items)
}
