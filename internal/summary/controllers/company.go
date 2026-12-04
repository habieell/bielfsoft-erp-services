package controllers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/summary/models"
	"example.com/jkerp/erp/backend/internal/summary/responses"
	"example.com/jkerp/erp/backend/utils"
)

// CompanySummaryController ...
type CompanySummaryController struct{}

var companySummaryModel *models.CompanySummaryModel

func getCompanySummaryModel() *models.CompanySummaryModel {
	if companySummaryModel == nil {
		companySummaryModel = models.NewCompanySummaryModel(utils.Cache{R: db.GetRedis()})
	}
	return companySummaryModel
}

// Get ...
func (CompanySummaryController) Get(c *gin.Context) {
	contractStatus := strings.TrimSpace(c.Query("contract_status"))
	if contractStatus == "" {
		contractStatus = "ACTIVE"
	}

	q := responses.CompanySummaryQuery{
		CompanyID:      utils.UUIDPtrFromString(c.Query("company_id")),
		OfficeID:       utils.UUIDPtrFromString(c.Query("office_id")),
		DepartmentID:   utils.UUIDPtrFromString(c.Query("department_id")),
		PositionID:     utils.UUIDPtrFromString(c.Query("position_id")),
		ContractStatus: contractStatus,
	}

	out, err := getCompanySummaryModel().GetSummary(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve company summary", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Company summary retrieved successfully", out)
}
