package controllers

import (
	"context"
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
	attmodels "example.com/jkerp/erp/backend/internal/attendance/models"
	attpayload "example.com/jkerp/erp/backend/internal/attendance/payloads"
	attresp "example.com/jkerp/erp/backend/internal/attendance/responses"
	summarymodels "example.com/jkerp/erp/backend/internal/summary/models"
	"example.com/jkerp/erp/backend/s3config"
	"example.com/jkerp/erp/backend/utils"
)

// PermitController ...
type permitDetailReader interface {
	GetOneForActor(context.Context, uuid.UUID, uuid.UUID, string) (attresp.Permit, error)
}

type PermitController struct {
	detailReader permitDetailReader
}

// permitModel ...
var permitModel *attmodels.PermitModel

// getPermitModel ...
func getPermitModel() *attmodels.PermitModel {
	if permitModel == nil {
		permitModel = attmodels.NewPermitModel(utils.Cache{R: db.GetRedis()})
	}
	return permitModel
}

// parsePermitUUIDQuery ...
func parsePermitUUIDQuery(c *gin.Context, key string) (*uuid.UUID, error) {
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

// invalidatePermitCaches ...
func invalidatePermitCaches(ctx context.Context, permitID uuid.UUID) {
	cache := utils.Cache{R: db.GetRedis()}

	utils.InvalidateDetail(cache, ctx, utils.DetailKey(attmodels.PermitCachePrefixDetail, permitID))
	utils.InvalidateLists(cache, ctx, attmodels.PermitCachePrefixList)

	utils.InvalidateLists(cache, ctx, attmodels.AttendanceCachePrefixList)

	utils.InvalidateLists(cache, ctx, summarymodels.AttendanceSummaryPrefix)
	utils.InvalidateLists(cache, ctx, summarymodels.AttendanceMeSummaryPrefix)
}

// GetAll ...
func (PermitController) GetAll(c *gin.Context) {
	q := attresp.PermitQuery{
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

	items, meta, err := getPermitModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve permits", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Permits retrieved successfully", meta, items)
}

// Admin ...
func (PermitController) Admin(c *gin.Context) {
	q := attresp.PermitQuery{
		Search: strings.TrimSpace(c.Query("search")),
		Status: strings.TrimSpace(c.Query("status")),
		Sort:   strings.TrimSpace(c.DefaultQuery("sort", "start_date")),
		Order:  strings.TrimSpace(c.DefaultQuery("order", "desc")),
	}

	requesterID, err := parsePermitUUIDQuery(c, "requester_id")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if requesterID != nil {
		q.UserID = requesterID
	}

	if q.UserID == nil {
		userID, err := parsePermitUUIDQuery(c, "user_id")
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, err.Error(), nil)
			return
		}
		if userID != nil {
			q.UserID = userID
		}
	}

	approverID, err := parsePermitUUIDQuery(c, "approver_id")
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if approverID != nil {
		q.ApproverID = approverID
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

	items, meta, err := getPermitModel().GetAllAdmin(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve permits", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Permits retrieved successfully", meta, items)
}

// GetOne ...
func (ctrl PermitController) GetOne(c *gin.Context) {
	actorID, ok := utils.GetUserID(c)
	if !ok || actorID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusUnauthorized, "Missing user context", nil)
		return
	}
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid permit ID", nil)
		return
	}

	reader := ctrl.detailReader
	if reader == nil {
		reader = getPermitModel()
	}
	item, err := reader.GetOneForActor(c.Request.Context(), id, actorID, c.GetString("role"))
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Permit not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve permit", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Permit retrieved successfully", item)
}

// Me ...
func (PermitController) Me(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	q := attresp.PermitQuery{
		Search: strings.TrimSpace(c.Query("search")),
		Status: strings.TrimSpace(c.Query("status")),
		Sort:   strings.TrimSpace(c.DefaultQuery("sort", "created_at")),
		Order:  strings.TrimSpace(c.DefaultQuery("order", "desc")),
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

	items, meta, err := getPermitModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve permits", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Permits retrieved successfully", meta, items)
}

// RequestMe ...
func (PermitController) RequestMe(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	only := strings.TrimSpace(c.Query("only_pending")) == "1" || strings.TrimSpace(c.Query("only_pending")) == "true"
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "10"))

	items, meta, err := getPermitModel().GetForApprover(c.Request.Context(), attpayload.PermitApproverQuery{
		ApproverID:  userID,
		OnlyPending: only,
		Page:        page,
		PerPage:     perPage,
	})
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve approval permits", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Permits retrieved successfully", meta, items)
}

// History ...
func (PermitController) History(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	q := attpayload.PermitHistoryQuery{
		ActorID: userID,
		Search:  strings.TrimSpace(c.Query("search")),
		Status:  strings.TrimSpace(c.Query("status")),
		Sort:    strings.TrimSpace(c.DefaultQuery("sort", "created_at")),
		Order:   strings.TrimSpace(c.DefaultQuery("order", "desc")),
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

	items, meta, err := getPermitModel().GetHistory(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve permit history", err)
		return
	}
	utils.PaginationResponse(c, false, http.StatusOK, "Permits history retrieved successfully", meta, items)
}

// Create ...
func (PermitController) Create(c *gin.Context) {
	var form attpayload.PermitCreateForm
	if err := c.ShouldBind(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Invalid request body", nil)
		return
	}

	loc, locErr := time.LoadLocation("Asia/Jakarta")
	if locErr != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load Asia/Jakarta timezone", locErr)
		return
	}

	start, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(form.StartDate), loc)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid start_date", nil)
		return
	}
	end, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(form.EndDate), loc)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid end_date", nil)
		return
	}

	var stPtr, etPtr *string
	if s := strings.TrimSpace(form.StartTime); s != "" {
		if _, err := time.Parse("15:04", s); err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid start_time", nil)
			return
		}
		stPtr = &s
	}
	if s := strings.TrimSpace(form.EndTime); s != "" {
		if _, err := time.Parse("15:04", s); err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid end_time", nil)
			return
		}
		etPtr = &s
	}

	typeID, err := uuid.Parse(strings.TrimSpace(form.TypeID))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid type_id", nil)
		return
	}

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	uploaded := []attresp.PermitAttachment{}
	if mf, _ := c.MultipartForm(); mf != nil {
		if files, ok := mf.File["attachments"]; ok && len(files) > 0 {
			dir := fmt.Sprintf("attendances/attendances-permit/%s", start.Format("2006-01-02"))
			for _, fh := range files {
				src, err := fh.Open()
				if err != nil {
					continue
				}

				ct, sniffErr := utils.DetectContentTypeFromReader(src)
				if sniffErr != nil || ct == "application/octet-stream" {
					ct = utils.GuessContentTypeFromFilename(fh.Filename)
				}
				_ = src.Close()
				src, _ = fh.Open()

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
				if err != nil {
					continue
				}

				uploaded = append(uploaded, attresp.PermitAttachment{
					URL:      key,
					Filename: fh.Filename,
				})
			}
		}
	}

	item, err := getPermitModel().Create(c.Request.Context(), attpayload.PermitCreateParams{
		RequesterID: userID,
		TypeID:      typeID,
		StartDate:   start,
		EndDate:     end,
		StartTime:   stPtr,
		EndTime:     etPtr,
		Note:        strings.TrimSpace(form.Note),
		Attachments: uploaded,
	})
	if err != nil {
		switch err.Error() {
		case "invalid_date":
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Rentang tanggal tidak valid", nil)
			return
		case "today_has_checkout":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Tidak bisa mengajukan izin karena hari ini sudah absen pulang", nil)
			return
		case "conflict_request":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Pengajuan izin bertabrakan dengan pengajuan lain pada rentang tanggal tersebut", nil)
			return
		case "invalid_permit_type":
			utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Tipe izin tidak valid", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Gagal membuat pengajuan izin", err)
			return
		}
	}

	invalidatePermitCaches(c.Request.Context(), item.ID)

	utils.StandarizedResponse(c, false, http.StatusCreated, "pengajuan izin berhasil dibuat", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryPermit,
		"requests",
		utils.ActivityActionCreate,
		nil,
		"",
		"Berhasil membuat pengajuan izin",
		item,
	)

	go attmodels.GetAttendanceMailer().SendRequestMail(context.Background(), item.ID)
}

// Approve ...
func (PermitController) Approve(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "ID izin tidak valid", nil)
		return
	}

	var form attpayload.PermitApproveForm
	_ = c.ShouldBindJSON(&form)

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", nil)
		return
	}

	note := strings.TrimSpace(form.Note)

	item, err := getPermitModel().Approve(c.Request.Context(), id, userID, note)
	if err != nil {
		switch err.Error() {
		case "not_found":
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Izin tidak ditemukan", nil)
			return
		case "not_approver":
			utils.StandarizedResponse(c, true, http.StatusForbidden, "Anda bukan approver", nil)
			return
		case "not_your_turn":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Bukan giliran Anda untuk menyetujui", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Gagal menyetujui izin", err)
			return
		}
	}

	invalidatePermitCaches(c.Request.Context(), item.ID)

	utils.StandarizedResponse(c, false, http.StatusOK, "Izin berhasil disetujui", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryPermit,
		"requests",
		utils.ActivityActionApprove,
		&id,
		"",
		"Berhasil menyetujui pengajuan izin",
		item,
	)

	go attmodels.GetAttendanceMailer().SendDecisionMail(context.Background(), id, userID, "APPROVED", note)
}

// Reject ...
func (PermitController) Reject(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "ID izin tidak valid", nil)
		return
	}

	var form attpayload.PermitRejectForm
	_ = c.ShouldBindJSON(&form)

	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Konteks pengguna tidak ditemukan", nil)
		return
	}

	note := strings.TrimSpace(form.Note)

	item, err := getPermitModel().Reject(c.Request.Context(), id, userID, note)
	if err != nil {
		switch err.Error() {
		case "not_found":
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Izin tidak ditemukan", nil)
			return
		case "not_approver":
			utils.StandarizedResponse(c, true, http.StatusForbidden, "Anda bukan approver", nil)
			return
		case "not_your_turn":
			utils.StandarizedResponse(c, true, http.StatusConflict, "Bukan giliran Anda untuk menolak", nil)
			return
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Gagal menolak izin", err)
			return
		}
	}

	invalidatePermitCaches(c.Request.Context(), item.ID)

	utils.StandarizedResponse(c, false, http.StatusOK, "Izin berhasil ditolak", item)

	_ = utils.LogScAttendanceActivity(
		c,
		utils.ActivityCategoryPermit,
		"requests",
		utils.ActivityActionReject,
		&id,
		"",
		"Berhasil menolak pengajuan izin",
		item,
	)

	go attmodels.GetAttendanceMailer().SendDecisionMail(context.Background(), id, userID, "REJECTED", note)
}
