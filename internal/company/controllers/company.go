package controllers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/company/models"
	"example.com/jkerp/erp/backend/internal/company/payloads"
	"example.com/jkerp/erp/backend/internal/company/responses"
	"example.com/jkerp/erp/backend/utils"
)

// CompanyController ...
type CompanyController struct{}

// companyModel ...
var companyModel *models.CompanyModel

// getCompanyModel ...
func getCompanyModel() *models.CompanyModel {
	if companyModel == nil {
		companyModel = models.NewCompanyModel(utils.Cache{R: db.GetRedis()})
	}
	return companyModel
}

// prefix key ...
const (
	cachePrefixDetail = "company"
	cachePrefixList   = "companies"
)

// validateOwnerIDIsOwnerRole ...
func validateOwnerIDIsOwnerRole(c *gin.Context, ownerID *uuid.UUID) bool {
	if ownerID == nil {
		return true
	}
	if *ownerID == uuid.Nil {
		utils.FailErr(c, http.StatusBadRequest, "Invalid owner ID", errors.New("owner_id is nil uuid"))
		return false
	}

	var exists bool
	err := db.GetDB().Db.QueryRowContext(
		c.Request.Context(),
		`
		SELECT EXISTS (
			SELECT 1
			FROM sc_user.users u
			JOIN sc_auth.auth a ON a.id = u.auth_id
			WHERE u.id = $1
			  AND a.role = 'OWNER'
		)
		`,
		*ownerID,
	).Scan(&exists)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to validate owner ID", err)
		return false
	}
	if !exists {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Owner ID harus mengacu ke user dengan role OWNER", nil)
		return false
	}

	return true
}

// GetAll ...
func (CompanyController) GetAll(c *gin.Context) {
	q := responses.CompanyQuery{
		Search:   strings.TrimSpace(c.Query("search")),
		Status:   strings.TrimSpace(c.Query("status")),
		Industry: strings.TrimSpace(c.Query("industry")),
		Sort:     strings.TrimSpace(c.Query("sort")),
		Order:    strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getCompanyModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve companies", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Companies retrieved successfully", meta, items)
}

// GetOne ...
func (CompanyController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	item, err := getCompanyModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Company not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve company", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Company retrieved successfully", item)
}

// Create ...
func (CompanyController) Create(c *gin.Context) {
	var form payloads.CreateCompanyForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}
	if form.Status != nil {
		v := strings.ToLower(strings.TrimSpace(*form.Status))
		form.Status = &v
	}

	if !validateOwnerIDIsOwnerRole(c, form.OwnerID) {
		return
	}

	id, err := utils.FlexibleInsertReturnUUID(
		"sc_company.companies",
		form,
		"id",
		map[string]string{"status": "$%d::sc_company.company_status"},
	)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Company name already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create company", err)
		return
	}

	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), cachePrefixList)

	item, err := getCompanyModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Company was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Company created successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"companies",
		utils.ActivityActionCreate,
		item.ID,
		item.Name,
		"Berhasil menambahkan data perusahaan",
		item,
	)
}

// Update ...
func (CompanyController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	var form payloads.UpdateCompanyForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}
	if form.Status != nil {
		v := strings.ToLower(strings.TrimSpace(*form.Status))
		form.Status = &v
	}

	if !validateOwnerIDIsOwnerRole(c, form.OwnerID) {
		return
	}

	oldItem, err := getCompanyModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Company not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load company before update", err)
		return
	}

	aff, err := utils.FlexibleUpdateByID(
		"sc_company.companies",
		form,
		"id", id,
		map[string]string{"status": "$%d::sc_company.company_status"},
	)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Company not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Company name already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update company", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Company not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(cachePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), cachePrefixList)

	item, err := getCompanyModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Company was updated, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Company updated successfully", item)

	changeDetail := utils.NewChangeDetail(oldItem, item)

	_ = utils.LogScCompanyActivity(
		c,
		"companies",
		utils.ActivityActionUpdate,
		item.ID,
		item.Name,
		"Mengubah data perusahaan",
		changeDetail,
	)
}

// Delete ...
func (CompanyController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid company ID", nil)
		return
	}

	item, err := getCompanyModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Company not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load company before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_company.companies", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete company", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Company not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(cachePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), cachePrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Company deleted successfully", item)

	_ = utils.LogScCompanyActivity(
		c,
		"companies",
		utils.ActivityActionDelete,
		item.ID,
		item.Name,
		"Berhasil menghapus data perusahaan",
		item,
	)
}
