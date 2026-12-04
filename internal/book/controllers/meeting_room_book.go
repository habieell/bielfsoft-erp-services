package controllers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/book/models"
	"example.com/jkerp/erp/backend/internal/book/payloads"
	"example.com/jkerp/erp/backend/internal/book/responses"
	"example.com/jkerp/erp/backend/utils"
)

type MeetingRoomBookController struct{}

var meetingRoomBookModel *models.MeetingRoomBookModel

func getMeetingRoomBookModel() *models.MeetingRoomBookModel {
	if meetingRoomBookModel == nil {
		meetingRoomBookModel = models.NewMeetingRoomBookModel(utils.Cache{R: db.GetRedis()})
	}
	return meetingRoomBookModel
}

func getActorRole(c *gin.Context) string {
	role := strings.TrimSpace(c.GetString("role"))
	if role != "" {
		return strings.ToUpper(role)
	}

	if raw, ok := c.Get("role"); ok {
		return strings.ToUpper(strings.TrimSpace(fmt.Sprint(raw)))
	}

	return ""
}

func (MeetingRoomBookController) GetOneBooking(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "ID booking tidak valid", nil)
		return
	}

	item, err := getMeetingRoomBookModel().GetOneBooking(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Booking tidak ditemukan", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Gagal mengambil data booking", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Data booking berhasil diambil", item)
}

func (MeetingRoomBookController) GetMonthlyBookings(c *gin.Context) {
	rawMonth := strings.TrimSpace(c.Query("month"))
	rawYear := strings.TrimSpace(c.Query("year"))

	month, errMonth := strconv.Atoi(rawMonth)
	year, errYear := strconv.Atoi(rawYear)
	if errMonth != nil || errYear != nil || month < 1 || month > 12 || year <= 0 {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Bulan atau tahun tidak valid", nil)
		return
	}

	var meetingRoomIDPtr, userIDPtr *uuid.UUID

	if raw := strings.TrimSpace(c.Query("meeting_room_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "ID ruang meeting tidak valid", nil)
			return
		}
		meetingRoomIDPtr = &id
	}

	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "ID pengguna tidak valid", nil)
			return
		}
		userIDPtr = &id
	}

	q := responses.BookingMonthlyQuery{
		MeetingRoomID: meetingRoomIDPtr,
		UserID:        userIDPtr,
		Status:        strings.ToUpper(strings.TrimSpace(c.Query("status"))),
		Search:        strings.TrimSpace(c.Query("search")),
		Month:         month,
		Year:          year,
	}

	items, err := getMeetingRoomBookModel().GetMonthlyBookings(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Gagal mengambil data booking bulanan", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Data booking bulanan berhasil diambil", items)
}

func (MeetingRoomBookController) CreateBooking(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", nil)
		return
	}

	var form payloads.CreateMeetingRoomBookForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Body request tidak valid", err)
		return
	}

	id, err := getMeetingRoomBookModel().CreateBooking(c.Request.Context(), userID, form)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "overlap") {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Jadwal booking ruang meeting bentrok dengan booking lain", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Gagal membuat booking", err)
		return
	}

	item, err := getMeetingRoomBookModel().GetOneBooking(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Booking berhasil dibuat, tetapi data gagal dimuat ulang", err)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	_ = cache.SetJSON(
		c.Request.Context(),
		utils.DetailKey(models.MeetingRoomBookPrefixDetail, item.ID),
		item,
		utils.WithJitter(120*time.Second, 20),
	)

	utils.StandarizedResponse(c, false, http.StatusOK, "Booking berhasil dibuat", item)
}

func (MeetingRoomBookController) UpdateBooking(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "ID booking tidak valid", nil)
		return
	}

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", nil)
		return
	}

	role := getActorRole(c)

	var form payloads.UpdateMeetingRoomBookForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Body request tidak valid", nil)
		return
	}

	aff, err := getMeetingRoomBookModel().UpdateBooking(c.Request.Context(), id, userID, role, form)
	if err != nil {
		switch {
		case err == sql.ErrNoRows:
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Booking tidak ditemukan", nil)
			return
		case strings.Contains(strings.ToLower(err.Error()), "not allowed"):
			utils.StandarizedResponse(c, true, http.StatusForbidden, "Anda tidak memiliki izin untuk mengubah booking ini", nil)
			return
		case strings.Contains(strings.ToLower(err.Error()), "overlap"):
			utils.StandarizedResponse(c, true, http.StatusConflict, "Jadwal booking ruang meeting bentrok dengan booking lain", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Gagal memperbarui booking", err)
			return
		}
	}

	item, err := getMeetingRoomBookModel().GetOneBooking(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Booking berhasil diperbarui, tetapi data gagal dimuat ulang", err)
		return
	}

	msg := "Booking berhasil diperbarui"
	if aff == 0 {
		msg = "Booking berhasil diperbarui (tidak ada perubahan data)"
	}

	cache := utils.Cache{R: db.GetRedis()}
	_ = cache.SetJSON(
		c.Request.Context(),
		utils.DetailKey(models.MeetingRoomBookPrefixDetail, item.ID),
		item,
		utils.WithJitter(120*time.Second, 20),
	)

	utils.StandarizedResponse(c, false, http.StatusOK, msg, item)
}

func (MeetingRoomBookController) DeleteBooking(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "ID booking tidak valid", nil)
		return
	}

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", nil)
		return
	}

	role := getActorRole(c)

	aff, err := getMeetingRoomBookModel().DeleteBooking(c.Request.Context(), id, userID, role)
	if err != nil {
		switch {
		case err == sql.ErrNoRows:
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Booking tidak ditemukan", nil)
			return
		case strings.Contains(strings.ToLower(err.Error()), "not allowed"):
			utils.StandarizedResponse(c, true, http.StatusForbidden, "Anda tidak memiliki izin untuk menghapus booking ini", nil)
			return
		case strings.Contains(strings.ToLower(err.Error()), "cannot be deleted after booking period starts"):
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Booking tidak dapat dihapus setelah periode booking dimulai", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Gagal menghapus booking", err)
			return
		}
	}

	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Booking tidak ditemukan", nil)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Booking berhasil dihapus", nil)
}
