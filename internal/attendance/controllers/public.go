package controllers

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/internal/attendance/models"
	"example.com/jkerp/erp/backend/utils"
)

// PublicController ...
type PublicController struct{}

// GetApproval verifies a single approval or request QR code by UUID.
// Unauthenticated enumeration by ?requester_id= is intentionally disabled.
func (PublicController) GetApproval(c *gin.Context) {
	if strings.TrimSpace(c.Query("requester_id")) != "" {
		utils.FailErr(
			c,
			http.StatusForbidden,
			"Pencarian publik berdasarkan requester_id tidak diizinkan",
			fmt.Errorf("requester_id_enumeration_disabled"),
		)
		return
	}

	pathID := strings.TrimSpace(c.Param("id"))
	if pathID == "" {
		utils.FailErr(
			c,
			http.StatusBadRequest,
			"Parameter id wajib diisi",
			fmt.Errorf("missing identifier"),
		)
		return
	}

	id, err := uuid.Parse(pathID)
	if err != nil {
		utils.FailErr(c, http.StatusBadRequest, "id tidak valid", err)
		return
	}

	var m models.PublicApprovalModel
	result, err := m.GetPublicApprovalByID(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows || err.Error() == "not_found" {
			utils.FailErr(c, http.StatusNotFound, "Data approval tidak ditemukan", err)
			return
		}
		utils.FailErr(
			c,
			http.StatusInternalServerError,
			"Gagal mengambil data approval",
			err,
		)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Berhasil mengambil data approval", result)
}
