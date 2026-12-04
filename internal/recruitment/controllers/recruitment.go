package controllers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/internal/recruitment/models"
	"example.com/jkerp/erp/backend/utils"
)

type RecruitmentController struct {
	model *models.RecruitmentModel
}

func NewRecruitmentController() *RecruitmentController {
	return &RecruitmentController{model: models.NewRecruitmentModel()}
}

// Public Career Portal Endpoints (No Auth Required)

func (ctl *RecruitmentController) ListPublicJobs(c *gin.Context) {
	jobs, err := ctl.model.ListJobs(c.Request.Context(), true)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Gagal memuat lowongan terbuka", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Daftar lowongan terbuka", jobs)
}

func (ctl *RecruitmentController) ApplyPublicJob(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	var in models.ApplyInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Data lamaran tidak lengkap atau email tidak valid", err)
		return
	}

	app, err := ctl.model.ApplyBySlug(c.Request.Context(), slug, in)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrNotFound):
			utils.FailErr(c, http.StatusNotFound, "Lowongan tidak ditemukan", err)
		case errors.Is(err, models.ErrJobClosed):
			utils.FailErr(c, http.StatusConflict, "Lowongan sudah ditutup", err)
		case errors.Is(err, models.ErrDuplicateApply):
			utils.FailErr(c, http.StatusConflict, "Anda sudah pernah melamar ke posisi ini", err)
		default:
			utils.FailErr(c, http.StatusInternalServerError, "Gagal mengirim lamaran", err)
		}
		return
	}
	utils.StandarizedResponse(c, false, http.StatusCreated, "Lamaran berhasil diterima", app)
}

// HR & Recruiter Endpoints (Admin / HR / Owner)

func (ctl *RecruitmentController) ListJobs(c *gin.Context) {
	jobs, err := ctl.model.ListJobs(c.Request.Context(), false)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Gagal memuat daftar lowongan", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Daftar lowongan rekrutmen", jobs)
}

func (ctl *RecruitmentController) CreateJob(c *gin.Context) {
	var in models.CreateJobInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Payload lowongan tidak valid", err)
		return
	}
	actorID, _ := utils.GetUserID(c)
	job, err := ctl.model.CreateJob(c.Request.Context(), in, actorID)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Gagal membuat lowongan", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusCreated, "Lowongan berhasil dibuat", job)
}

func (ctl *RecruitmentController) UpdateJobStatus(c *gin.Context) {
	jobID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "job_id tidak valid", err)
		return
	}
	var body struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.FailErr(c, http.StatusBadRequest, "status wajib diisi", err)
		return
	}
	job, err := ctl.model.UpdateJobStatus(c.Request.Context(), jobID, body.Status)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			utils.FailErr(c, http.StatusNotFound, "Lowongan tidak ditemukan", err)
			return
		}
		utils.FailErr(c, http.StatusBadRequest, "Gagal mengubah status lowongan", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Status lowongan diperbarui", job)
}

func (ctl *RecruitmentController) ListApplications(c *gin.Context) {
	var jobIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("job_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			utils.FailErr(c, http.StatusBadRequest, "job_id tidak valid", err)
			return
		}
		jobIDPtr = &parsed
	}
	apps, err := ctl.model.ListApplications(c.Request.Context(), jobIDPtr, c.Query("stage"))
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Gagal memuat daftar lamaran", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Daftar lamaran kandidat", apps)
}

func (ctl *RecruitmentController) MoveStage(c *gin.Context) {
	appID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "application_id tidak valid", err)
		return
	}
	var body struct {
		Stage string `json:"stage" binding:"required"`
		Note  string `json:"note"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.FailErr(c, http.StatusBadRequest, "stage wajib diisi", err)
		return
	}
	actorID, _ := utils.GetUserID(c)
	app, err := ctl.model.MoveStage(c.Request.Context(), appID, actorID, body.Stage, body.Note)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Gagal memindahkan tahap seleksi", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Tahap seleksi diperbarui", app)
}

func (ctl *RecruitmentController) ImportGlintsCSV(c *gin.Context) {
	jobID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "job_id tidak valid", err)
		return
	}
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "File CSV Glints wajib diunggah (field: file)", err)
		return
	}
	defer func() { _ = file.Close() }()

	result, err := ctl.model.ImportGlintsCSV(c.Request.Context(), jobID, file)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Gagal memproses CSV Glints", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Impor kandidat Glints selesai", result)
}

func (ctl *RecruitmentController) HireToOnboarding(c *gin.Context) {
	appID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "application_id tidak valid", err)
		return
	}
	actorID, _ := utils.GetUserID(c)
	app, userID, err := ctl.model.HireToOnboarding(c.Request.Context(), appID, actorID)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "Gagal meneruskan kandidat ke onboarding", err)
		return
	}
	utils.StandarizedResponse(c, false, http.StatusOK, "Kandidat diterima dan akun onboarding karyawan berhasil dibuat", gin.H{
		"application":   app,
		"hired_user_id": userID,
	})
}
