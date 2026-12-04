package controllers

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	attmodels "example.com/jkerp/erp/backend/internal/attendance/models"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	"example.com/jkerp/erp/backend/s3config"
	"example.com/jkerp/erp/backend/utils"
)

// LeaveController ...
type leaveDetailReader interface {
	GetOneForActor(context.Context, uuid.UUID, uuid.UUID, string) (attresp.Leave, error)
}

type LeaveController struct {
	detailReader leaveDetailReader
}

// leaveModel ...
var leaveModel *attmodels.LeaveModel

// getLeaveModel ...
func getLeaveModel() *attmodels.LeaveModel {
	if leaveModel == nil {
		leaveModel = attmodels.NewLeaveModel(utils.Cache{R: db.GetRedis()})
	}
	return leaveModel
}

// parseLeaveUUIDQuery ...
func parseLeaveUUIDQuery(c *gin.Context, key string) (*uuid.UUID, error) {
	val := strings.TrimSpace(c.Query(key))
	if val == "" {
		return nil, nil
	}

	id, err := uuid.Parse(val)
	if err != nil {
		return nil, fmt.Errorf("%s tidak valid", key)
	}

	return &id, nil
}

// parseDatesJakarta ...
func parseDatesJakarta(loc *time.Location, in []string) ([]time.Time, error) {
	var out []time.Time
	for _, s := range in {
		ss := strings.TrimSpace(s)
		if ss == "" {
			continue
		}
		t, err := time.ParseInLocation("2006-01-02", ss, loc)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}

	m := map[string]time.Time{}
	for _, d := range out {
		y, mo, da := d.In(loc).Date()
		dd := time.Date(y, mo, da, 0, 0, 0, 0, loc)
		m[dd.Format("2006-01-02")] = dd
	}

	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	res := make([]time.Time, 0, len(keys))
	for _, k := range keys {
		res = append(res, m[k])
	}
	return res, nil
}

// GetAll ...
func (LeaveController) GetAll(c *gin.Context) {
	q := attresp.LeaveQuery{
		Search: strings.TrimSpace(c.Query("search")),
		Status: strings.TrimSpace(c.Query("status")),
		Sort:   strings.TrimSpace(c.DefaultQuery("sort", "start_date")),
		Order:  strings.TrimSpace(c.DefaultQuery("order", "desc")),
	}

	if uid := strings.TrimSpace(c.Query("user_id")); uid != "" {
		if u, err := uuid.Parse(uid); err == nil {
			q.UserID = &u
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid user ID", nil)
			return
		}
	}
	if tid := strings.TrimSpace(c.Query("type_id")); tid != "" {
		if t, err := uuid.Parse(tid); err == nil {
			q.TypeID = &t
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid type ID", nil)
			return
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

	items, meta, err := getLeaveModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve leaves", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Leaves retrieved successfully", meta, items)
}

// Admin ...
func (LeaveController) Admin(c *gin.Context) {
	q := attresp.LeaveQuery{
		Search: strings.TrimSpace(c.Query("search")),
		Status: strings.TrimSpace(c.Query("status")),
		Sort:   strings.TrimSpace(c.DefaultQuery("sort", "start_date")),
		Order:  strings.TrimSpace(c.DefaultQuery("order", "desc")),
	}

	requesterID, err := parseLeaveUUIDQuery(c, "requester_id")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if requesterID != nil {
		q.UserID = requesterID
	}

	if q.UserID == nil {
		userID, err := parseLeaveUUIDQuery(c, "user_id")
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, err.Error(), nil)
			return
		}
		if userID != nil {
			q.UserID = userID
		}
	}

	typeID, err := parseLeaveUUIDQuery(c, "type_id")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if typeID != nil {
		q.TypeID = typeID
	}

	approverID, err := parseLeaveUUIDQuery(c, "approver_id")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if approverID != nil {
		q.ApproverID = approverID
	}

	onlyPending := strings.TrimSpace(c.Query("only_pending"))
	if onlyPending == "1" || strings.EqualFold(onlyPending, "true") {
		q.OnlyPending = true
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

	items, meta, err := getLeaveModel().GetAllAdmin(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve leaves", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Leaves retrieved successfully", meta, items)
}

// GetOne ...
func (ctrl LeaveController) GetOne(c *gin.Context) {
	actorID, ok := utils.GetUserID(c)
	if !ok || actorID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusUnauthorized, "Missing user context", nil)
		return
	}
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid leave ID", nil)
		return
	}

	reader := ctrl.detailReader
	if reader == nil {
		reader = getLeaveModel()
	}
	item, err := reader.GetOneForActor(c.Request.Context(), id, actorID, c.GetString("role"))
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Leave not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve leave", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Leave retrieved successfully", item)
}

// Me ...
func (LeaveController) Me(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	q := attresp.LeaveQuery{
		Search: strings.TrimSpace(c.Query("search")),
		Status: strings.TrimSpace(c.Query("status")),
		Sort:   strings.TrimSpace(c.DefaultQuery("sort", "created_at")),
		Order:  strings.TrimSpace(c.DefaultQuery("order", "desc")),
	}

	if tid := strings.TrimSpace(c.Query("type_id")); tid != "" {
		if t, err := uuid.Parse(tid); err == nil {
			q.TypeID = &t
		} else {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid type ID", nil)
			return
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

	items, meta, err := getLeaveModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve leaves", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Leaves retrieved successfully", meta, items)
}

// RequestMe ...
func (LeaveController) RequestMe(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	only := strings.TrimSpace(c.Query("only_pending")) == "1" || strings.TrimSpace(c.Query("only_pending")) == "true"
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "10"))

	items, meta, err := getLeaveModel().GetForApprover(c.Request.Context(), attpayload.LeaveApproverQuery{
		ApproverID:  userID,
		OnlyPending: only,
		Page:        page,
		PerPage:     perPage,
	})
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve approval leaves", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Leaves retrieved successfully", meta, items)
}

// History ...
func (LeaveController) History(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "10"))

	items, meta, err := getLeaveModel().GetHistory(c.Request.Context(), userID, page, perPage)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve history", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "History retrieved successfully", meta, items)
}

// Create ...
func (LeaveController) Create(c *gin.Context) {
	var form attpayload.LeaveCreateForm
	if err := c.ShouldBind(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}

	typeID, err := uuid.Parse(strings.TrimSpace(form.TypeID))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid type_id", nil)
		return
	}

	loc, locErr := time.LoadLocation("Asia/Jakarta")
	if locErr != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load Asia/Jakarta timezone", locErr)
		return
	}

	rawDates := c.PostFormArray("dates[]")
	if len(rawDates) == 0 {
		rawDates = form.Dates
	}

	selectedDates, err := parseDatesJakarta(loc, rawDates)
	if err != nil || len(selectedDates) == 0 {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Tanggal cuti tidak valid", nil)
		return
	}

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	uploaded := []attresp.LeaveAttachment{}
	mf, _ := c.MultipartForm()
	if mf != nil && len(mf.File["attachments"]) > 0 {
		dirDate := selectedDates[0].In(loc).Format("2006-01-02")
		dir := fmt.Sprintf("attendances/attendances-leave/%s", dirDate)
		for _, fheader := range mf.File["attachments"] {
			src, err := fheader.Open()
			if err != nil {
				continue
			}
			ct, sniffErr := utils.DetectContentTypeFromReader(src)
			if sniffErr != nil || ct == "application/octet-stream" {
				ct = utils.GuessContentTypeFromFilename(fheader.Filename)
			}
			ext := utils.GuessExtFromContentType(ct)
			fname := uuid.New().String()
			if ext != "" {
				fname = fname + "." + ext
			}
			key := filepath.ToSlash("jkerp-erp/public/" + dir + "/" + fname)

			_, err = s3config.S3Uploader.Upload(c, &s3.PutObjectInput{
				Bucket:      aws.String(s3config.SpaceName),
				Key:         aws.String(key),
				Body:        src,
				ContentType: aws.String(ct),
				ACL:         s3types.ObjectCannedACLPublicRead,
			})
			_ = src.Close()
			if err != nil {
				continue
			}
			uploaded = append(uploaded, attresp.LeaveAttachment{
				URL:      key,
				Filename: fheader.Filename,
			})
		}
	}

	item, err := getLeaveModel().Create(c.Request.Context(), attpayload.LeaveCreateParams{
		RequesterID: userID,
		TypeID:      typeID,
		Dates:       selectedDates,
		Minutes:     nil,
		Note:        strings.TrimSpace(form.Note),
		Attachments: uploaded,
	})
	if err != nil {
		switch err.Error() {
		case "invalid_date":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Tanggal cuti tidak valid", nil)
			return
		case "no_working_day":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Tanggal yang dipilih bukan hari kerja", nil)
			return
		case "today_has_attendance":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Tidak bisa mengajukan cuti karena hari ini sudah melakukan absensi", nil)
			return
		case "today_has_request":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Tidak bisa mengajukan cuti karena hari ini sudah ada pengajuan request", nil)
			return
		case "conflict_request":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Pengajuan cuti bertabrakan dengan pengajuan lain pada tanggal yang dipilih", nil)
			return
		case "conflict_attendance":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Tidak bisa mengajukan cuti karena sudah ada absensi pada tanggal yang dipilih", nil)
			return
		case "no_active_contract":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Kontrak kerja aktif tidak ditemukan", nil)
			return
		case "no_annual_leave":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Kontrak kerja tidak memiliki hak cuti tahunan", nil)
			return
		case "no_quota":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Kuota cuti tidak mencukupi", nil)
			return
		case "invalid_leave_type":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Tipe cuti tidak valid", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Gagal membuat pengajuan cuti", err)
			return
		}
	}

	utils.StandarizedResponse(c, false, http.StatusCreated, "pengajuan cuti berhasil dibuat", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryLeave,
		"requests",
		utils.ActivityActionCreate,
		nil,
		"",
		"Berhasil membuat pengajuan cuti",
		item,
	)

	go attmodels.GetAttendanceMailer().SendRequestMail(context.Background(), item.ID)
}

// Approve ...
func (LeaveController) Approve(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "ID cuti tidak valid", nil)
		return
	}

	var form attpayload.LeaveApproveForm
	_ = c.ShouldBindJSON(&form)

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", nil)
		return
	}

	note := strings.TrimSpace(form.Note)

	item, err := getLeaveModel().Approve(c.Request.Context(), id, userID, note)
	if err != nil {
		switch err.Error() {
		case "not_found":
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Cuti tidak ditemukan", nil)
			return
		case "not_approver":
			utils.StandarizedResponse(c, true, http.StatusForbidden, "Anda bukan approver", nil)
			return
		case "not_your_turn":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Bukan giliran Anda untuk menyetujui", nil)
			return
		case "no_quota":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Kuota cuti tidak mencukupi", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Gagal menyetujui cuti", err)
			return
		}
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Cuti berhasil disetujui", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryLeave,
		"requests",
		utils.ActivityActionApprove,
		&id,
		"",
		"Berhasil menyetujui pengajuan cuti",
		item,
	)

	go attmodels.GetAttendanceMailer().SendDecisionMail(context.Background(), id, userID, "APPROVED", note)
}

// Reject ...
func (LeaveController) Reject(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "ID cuti tidak valid", nil)
		return
	}

	var form attpayload.LeaveRejectForm
	_ = c.ShouldBindJSON(&form)

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", nil)
		return
	}

	note := strings.TrimSpace(form.Note)

	item, err := getLeaveModel().Reject(c.Request.Context(), id, userID, note)
	if err != nil {
		switch err.Error() {
		case "not_found":
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Cuti tidak ditemukan", nil)
			return
		case "not_approver":
			utils.StandarizedResponse(c, true, http.StatusForbidden, "Anda bukan approver", nil)
			return
		case "not_your_turn":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Bukan giliran Anda untuk menolak", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Gagal menolak cuti", err)
			return
		}
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Cuti berhasil ditolak", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryLeave,
		"requests",
		utils.ActivityActionReject,
		&id,
		"",
		"Berhasil menolak pengajuan cuti",
		item,
	)

	go attmodels.GetAttendanceMailer().SendDecisionMail(context.Background(), id, userID, "REJECTED", note)
}
