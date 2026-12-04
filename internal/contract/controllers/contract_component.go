package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/contract/models"
	"example.com/jkerp/erp/backend/internal/contract/payloads"
	"example.com/jkerp/erp/backend/internal/contract/responses"
	"example.com/jkerp/erp/backend/utils"
)

// ContractComponentController ...
type ContractComponentController struct{}

// contractComponentModel ...
var contractComponentModel *models.ContractComponentModel

// getContractComponentModel ...
func getContractComponentModel() *models.ContractComponentModel {
	if contractComponentModel == nil {
		contractComponentModel = models.NewContractComponentModel(utils.Cache{R: db.GetRedis()})
	}
	return contractComponentModel
}

const (
	contractComponentPrefixDetail = "contract-component"
	contractComponentPrefixList   = "contract-components"
)

// GetAll ...
func (ContractComponentController) GetAll(c *gin.Context) {
	var contractIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("contract_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid contract ID", nil)
			return
		}
		contractIDPtr = &id
	}

	var compTypeIDPtr *uuid.UUID
	if raw := strings.TrimSpace(c.Query("component_type_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid component type ID", nil)
			return
		}
		compTypeIDPtr = &id
	}

	q := responses.ContractComponentQuery{
		Search:          strings.TrimSpace(c.Query("search")),
		ContractID:      contractIDPtr,
		ComponentTypeID: compTypeIDPtr,
		Sort:            strings.TrimSpace(c.Query("sort")),
		Order:           strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getContractComponentModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve contract components", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Contract components retrieved successfully", meta, items)
}

// GetAllByMe ...
func (ContractComponentController) GetAllByMe(c *gin.Context) {
	raw := c.Param("id")
	contractID, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid contract ID", nil)
		return
	}

	userVal, ok := c.Get("user_id")
	if !ok {
		utils.StandarizedResponse(c, true, http.StatusUnauthorized, "User not found in context", nil)
		return
	}

	var userID uuid.UUID
	switch v := userVal.(type) {
	case uuid.UUID:
		userID = v
	case string:
		userID, err = uuid.Parse(strings.TrimSpace(v))
		if err != nil {
			utils.StandarizedResponse(c, true, http.StatusUnauthorized, "Invalid user ID in context", nil)
			return
		}
	default:
		utils.StandarizedResponse(c, true, http.StatusUnauthorized, "Invalid user context", nil)
		return
	}

	var exists bool
	err = db.GetDB().Db.QueryRowContext(
		c.Request.Context(),
		`SELECT EXISTS(
       SELECT 1
       FROM sc_contract.contracts
       WHERE id = $1 AND user_id = $2
     )`,
		contractID,
		userID,
	).Scan(&exists)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to verify contract ownership", err)
		return
	}
	if !exists {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract not found for current user", nil)
		return
	}

	q := responses.ContractComponentQuery{
		Search:          strings.TrimSpace(c.Query("search")),
		ContractID:      &contractID,
		ComponentTypeID: nil,
		Sort:            strings.TrimSpace(c.Query("sort")),
		Order:           strings.TrimSpace(c.Query("order")),
	}
	if p, _ := strconv.Atoi(c.DefaultQuery("page", "1")); p > 0 {
		q.Page = p
	} else {
		q.Page = 1
	}
	if pp, _ := strconv.Atoi(c.DefaultQuery("per_page", "50")); pp > 0 {
		q.PerPage = pp
	} else {
		q.PerPage = 50
	}

	items, meta, err := getContractComponentModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve contract components", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Contract components retrieved successfully", meta, items)
}

// GetOne ...
func (ContractComponentController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid contract component ID", nil)
		return
	}

	item, err := getContractComponentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract component not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve contract component", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Contract component retrieved successfully", item)
}

// Create ...
func (ContractComponentController) Create(c *gin.Context) {
	var form payloads.CreateContractComponentForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if !MustContractExist(c, form.ContractID) {
		return
	}
	if !MustComponentTypeExist(c, form.ComponentTypeID) {
		return
	}

	if form.CurrencyCode != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.CurrencyCode))
		form.CurrencyCode = &v
	}

	id, err := utils.FlexibleInsertReturnUUID(
		"sc_contract.contract_components",
		form,
		"id",
		nil,
	)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Component type already exists in this contract", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create contract component", err)
		return
	}

	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), contractComponentPrefixList)

	item, err := getContractComponentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Contract component was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Contract component created successfully", item)

	_ = utils.LogScContractActivity(
		c,
		"contract_components",
		utils.ActivityActionCreate,
		item.ID,
		item.ID.String(),
		"Berhasil menambahkan komponen kontrak",
		item,
		nil,
	)
}

// Update ...
func (ContractComponentController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid contract component ID", nil)
		return
	}

	var form payloads.UpdateContractComponentForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if form.ContractID != nil && !MustContractExist(c, *form.ContractID) {
		return
	}
	if form.ComponentTypeID != nil && !MustComponentTypeExist(c, *form.ComponentTypeID) {
		return
	}
	if form.CurrencyCode != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.CurrencyCode))
		form.CurrencyCode = &v
	}

	prev, _ := getContractComponentModel().GetOne(c.Request.Context(), id)

	aff, err := utils.FlexibleUpdateByID(
		"sc_contract.contract_components",
		form,
		"id",
		id,
		nil,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract component not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Component type already exists in this contract", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update contract component", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract component not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(contractComponentPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), contractComponentPrefixList)

	item, err := getContractComponentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Contract component was updated, but failed to reload the record", err)
		return
	}

	if prev.ContractID != uuid.Nil {
		utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.ContractPrefixDetail, prev.ContractID))
	}
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.ContractPrefixDetail, item.ContractID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.ContractPrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Contract component updated successfully", item)

	changeDetail := utils.NewChangeDetail(prev, item)

	_ = utils.LogScContractActivity(
		c,
		"contract_components",
		utils.ActivityActionUpdate,
		item.ID,
		item.ID.String(),
		"Mengubah data komponen kontrak",
		changeDetail,
		nil,
	)
}

// Delete ...
func (ContractComponentController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid contract component ID", nil)
		return
	}

	item, err := getContractComponentModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract component not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load contract component before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_contract.contract_components", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete contract component", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Contract component not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(contractComponentPrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), contractComponentPrefixList)
	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(models.ContractPrefixDetail, item.ContractID))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), models.ContractPrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Contract component deleted successfully", item)

	_ = utils.LogScContractActivity(
		c,
		"contract_components",
		utils.ActivityActionDelete,
		item.ID,
		item.ID.String(),
		"Berhasil menghapus komponen kontrak",
		item,
		nil,
	)
}
