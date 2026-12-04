package controllers

import (
	"database/sql"
	"fmt"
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

// AttendanceCorrectionController ...
type AttendanceCorrectionController struct{}

var attendanceCorrectionModel *models.AttendanceCorrectionModel

var attendanceCorrectionWIBLoc = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return loc
}()

func getAttendanceCorrectionModel() *models.AttendanceCorrectionModel {
	if attendanceCorrectionModel == nil {
		attendanceCorrectionModel = models.NewAttendanceCorrectionModel(utils.Cache{R: db.GetRedis()})
	}
	return attendanceCorrectionModel
}

// GetAll ...
func (AttendanceCorrectionController) GetAll(c *gin.Context) {
	q := responses.AttendanceCorrectionQuery{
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

	items, meta, err := getAttendanceCorrectionModel().GetCorrectionAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve attendance corrections", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Attendance corrections retrieved successfully", meta, items)
}

// GetOne ...
func (AttendanceCorrectionController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid attendance correction ID", nil)
		return
	}

	item, err := getAttendanceCorrectionModel().GetCorrectionOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Attendance correction not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve attendance correction", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Attendance correction retrieved successfully", item)
}

// Me ...
func (AttendanceCorrectionController) Me(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	q := responses.AttendanceCorrectionQuery{
		Search: strings.TrimSpace(c.Query("search")),
		Status: strings.TrimSpace(c.Query("status")),
		Sort:   strings.TrimSpace(c.Query("sort")),
		Order:  strings.TrimSpace(c.Query("order")),
		UserID: &userID,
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

	items, meta, err := getAttendanceCorrectionModel().GetCorrectionAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve attendance corrections", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Attendance corrections retrieved successfully", meta, items)
}

// Create ...
func (AttendanceCorrectionController) Create(c *gin.Context) {
	var form payloads.AttendanceCorrectionCreateForm
	if err := c.ShouldBind(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	correctionDate, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(form.CorrectionDate), attendanceCorrectionWIBLoc)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid correction_date", nil)
		return
	}

	uploaded := []responses.AttendanceCorrectionAttachment{}
	if mf, _ := c.MultipartForm(); mf != nil {
		if files, ok := mf.File["attachments"]; ok && len(files) > 0 {
			fh := files[0]

			src, err := fh.Open()
			if err == nil {
				dir := fmt.Sprintf("attendances/correction_proof/%s", correctionDate.Format("2006-01-02"))

				ct, sniffErr := utils.DetectContentTypeFromReader(src)
				if sniffErr != nil || ct == "application/octet-stream" {
					ct = utils.GuessContentTypeFromFilename(fh.Filename)
				}
				_ = src.Close()

				src, err = fh.Open()
				if err == nil {
					ext := utils.GuessExtFromContentType(ct)
					name := uuid.New().String()
					if ext != "" {
						name += "." + ext
					}
					key := filepath.ToSlash("jkerp-erp/public/" + dir + "/" + name)

					_, err = s3config.S3Uploader.Upload(c, &s3.PutObjectInput{
						Bucket:      aws.String(s3config.SpaceName),
						Key:         aws.String(key),
						Body:        src,
						ContentType: aws.String(ct),
						ACL:         s3types.ObjectCannedACLPublicRead,
					})
					_ = src.Close()

					if err == nil {
						uploaded = append(uploaded, responses.AttendanceCorrectionAttachment{
							URL:      key,
							Filename: fh.Filename,
						})
					}
				}
			}
		}
	}

	item, err := getAttendanceCorrectionModel().CreateCorrection(
		c.Request.Context(),
		userID,
		strings.ToUpper(strings.TrimSpace(form.CorrectionType)),
		correctionDate,
		strings.TrimSpace(form.Note),
		uploaded,
	)
	if err != nil {
		switch err.Error() {
		case "future_date":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Tanggal koreksi tidak boleh melebihi hari ini", nil)
			return
		case "correction_request_exists":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Sudah ada pengajuan koreksi absensi aktif pada tanggal tersebut", nil)
			return
		case "late_requires_attendance":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Koreksi LATE hanya bisa diajukan jika data absensi pada tanggal tersebut sudah ada", nil)
			return
		case "already_on_time":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Tidak bisa ajukan koreksi karena absensi pada tanggal tersebut sudah tepat waktu", nil)
			return
		case "special_day_status":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Tidak bisa ajukan koreksi karena pada tanggal tersebut sudah cuti, izin, atau dinas", nil)
			return
		case "invalid_late_correction_target":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Koreksi LATE hanya bisa untuk absensi yang terlambat", nil)
			return
		case "attendance_already_complete":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Tidak bisa ajukan koreksi ABSENT karena check-in dan check-out sudah lengkap", nil)
			return
		case "attendance_not_found":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Data absensi target tidak ditemukan", nil)
			return
		case "invalid_absent_correction_target":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Koreksi ABSENT tidak valid untuk kondisi absensi saat ini", nil)
			return
		case "invalid_correction_type":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Tipe koreksi tidak valid", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Gagal membuat pengajuan koreksi absensi", err)
			return
		}
	}

	utils.StandarizedResponse(c, false, http.StatusCreated, "Pengajuan koreksi absensi berhasil dibuat", item)
}

// Approve ...
func (AttendanceCorrectionController) Approve(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "ID koreksi absensi tidak valid", nil)
		return
	}

	var form payloads.AttendanceCorrectionApproveForm
	_ = c.ShouldBindJSON(&form)

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", nil)
		return
	}

	item, err := getAttendanceCorrectionModel().ApproveCorrection(c.Request.Context(), id, userID, strings.TrimSpace(form.Note))
	if err != nil {
		switch err.Error() {
		case "not_found":
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Pengajuan koreksi absensi tidak ditemukan", nil)
			return
		case "already_decided":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Pengajuan koreksi absensi sudah diproses", nil)
			return
		case "attendance_not_found":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Data absensi target tidak ditemukan", nil)
			return
		case "attendance_already_complete":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Data absensi pada tanggal tersebut sudah lengkap", nil)
			return
		case "invalid_absent_correction_target":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Koreksi ABSENT tidak valid untuk kondisi absensi saat ini", nil)
			return
		case "no_schedule_for_date":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Jadwal kerja pada tanggal tersebut tidak ditemukan", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Gagal menyetujui koreksi absensi", err)
			return
		}
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Koreksi absensi berhasil disetujui", item)
}

// Reject ...
func (AttendanceCorrectionController) Reject(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "ID koreksi absensi tidak valid", nil)
		return
	}

	var form payloads.AttendanceCorrectionRejectForm
	_ = c.ShouldBindJSON(&form)

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", nil)
		return
	}

	item, err := getAttendanceCorrectionModel().RejectCorrection(c.Request.Context(), id, userID, strings.TrimSpace(form.Note))
	if err != nil {
		switch err.Error() {
		case "not_found":
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Pengajuan koreksi absensi tidak ditemukan", nil)
			return
		case "already_decided":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Pengajuan koreksi absensi sudah diproses", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Gagal menolak koreksi absensi", err)
			return
		}
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Koreksi absensi berhasil ditolak", item)
}
