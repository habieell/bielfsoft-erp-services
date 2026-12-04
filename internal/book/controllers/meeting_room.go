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
	"example.com/jkerp/erp/backend/internal/book/models"
	"example.com/jkerp/erp/backend/internal/book/payloads"
	"example.com/jkerp/erp/backend/internal/book/responses"
	"example.com/jkerp/erp/backend/utils"
)

type MeetingRoomController struct{}

var meetingRoomModel *models.MeetingRoomModel

func getMeetingRoomModel() *models.MeetingRoomModel {
	if meetingRoomModel == nil {
		meetingRoomModel = models.NewMeetingRoomModel(utils.Cache{R: db.GetRedis()})
	}
	return meetingRoomModel
}

func (MeetingRoomController) GetAllRooms(c *gin.Context) {
	var officeIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("office_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
			return
		}
		officeIDPtr = &id
	}

	q := responses.MeetingRoomQuery{
		Search:   strings.TrimSpace(c.Query("search")),
		OfficeID: officeIDPtr,
		Status:   strings.ToUpper(strings.TrimSpace(c.Query("status"))),
		Sort:     strings.TrimSpace(c.Query("sort")),
		Order:    strings.TrimSpace(c.Query("order")),
	}

	rawPage := strings.TrimSpace(c.Query("page"))
	rawPerPage := strings.TrimSpace(c.Query("per_page"))
	p, errP := strconv.Atoi(rawPage)
	pp, errPP := strconv.Atoi(rawPerPage)

	if rawPage == "" || rawPerPage == "" || errP != nil || errPP != nil || p <= 0 || pp <= 0 {
		q.Page = 0
		q.PerPage = 0
	} else {
		q.Page = p
		q.PerPage = pp
	}

	items, meta, err := getMeetingRoomModel().GetAllRooms(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve meeting rooms", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Meeting rooms retrieved successfully", meta, items)
}

func (MeetingRoomController) GetOneRoom(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid meeting room ID", nil)
		return
	}

	item, err := getMeetingRoomModel().GetOneRoom(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Meeting room not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve meeting room", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Meeting room retrieved successfully", item)
}

func (MeetingRoomController) CreateRoom(c *gin.Context) {
	var form payloads.CreateMeetingRoomForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	id, err := getMeetingRoomModel().CreateRoom(c.Request.Context(), form)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Meeting room code already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create meeting room", err)
		return
	}

	item, err := getMeetingRoomModel().GetOneRoom(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Meeting room was created, but failed to reload the record", err)
		return
	}

	cache := utils.Cache{R: db.GetRedis()}
	_ = cache.SetJSON(c.Request.Context(), utils.DetailKey(models.MeetingRoomPrefixDetail, item.ID), item, utils.WithJitter(120*time.Second, 20))

	utils.StandarizedResponse(c, false, http.StatusOK, "Meeting room created successfully", item)
}

func (MeetingRoomController) UpdateRoom(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid meeting room ID", nil)
		return
	}

	var form payloads.UpdateMeetingRoomForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}

	aff, err := getMeetingRoomModel().UpdateRoom(c.Request.Context(), id, form)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Meeting room not found", nil)
			return
		}
		if strings.Contains(strings.ToLower(err.Error()), "invalid office_id") {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid office ID", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Meeting room code already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update meeting room", err)
		return
	}

	item, err := getMeetingRoomModel().GetOneRoom(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Meeting room was updated, but failed to reload the record", err)
		return
	}

	msg := "Meeting room updated successfully"
	if aff == 0 {
		msg = "Meeting room updated successfully (no changes applied)"
	}

	cache := utils.Cache{R: db.GetRedis()}
	_ = cache.SetJSON(c.Request.Context(), utils.DetailKey(models.MeetingRoomPrefixDetail, item.ID), item, utils.WithJitter(120*time.Second, 20))

	utils.StandarizedResponse(c, false, http.StatusOK, msg, item)
}

func (MeetingRoomController) DeleteRoom(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid meeting room ID", nil)
		return
	}

	aff, err := getMeetingRoomModel().DeleteRoom(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Meeting room not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete meeting room", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Meeting room not found", nil)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Meeting room deleted successfully", nil)
}
