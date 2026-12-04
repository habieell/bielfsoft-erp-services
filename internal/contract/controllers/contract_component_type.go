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

// ComponentTypeController ...
type ComponentTypeController struct{}

// componentTypeModel ...
var componentTypeModel *models.ComponentTypeModel

// getComponentTypeModel ...
func getComponentTypeModel() *models.ComponentTypeModel {
	if componentTypeModel == nil {
		componentTypeModel = models.NewComponentTypeModel(utils.Cache{R: db.GetRedis()})
	}
	return componentTypeModel
}

// prefix key ...
const (
	componentTypePrefixDetail = "component-type"
	componentTypePrefixList   = "component-types"
)

// parseBoolQuery ...
func parseBoolQuery(raw string) (*bool, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

// GetAll ...
func (ComponentTypeController) GetAll(c *gin.Context) {
	isAddPtr, errBool1 := parseBoolQuery(c.Query("is_addition"))
	if errBool1 != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid is_addition value", nil)
		return
	}
	taxablePtr, errBool2 := parseBoolQuery(c.Query("taxable"))
	if errBool2 != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid taxable value", nil)
		return
	}
	activePtr, errBool3 := parseBoolQuery(c.Query("is_active"))
	if errBool3 != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid is_active value", nil)
		return
	}

	q := responses.ComponentTypeQuery{
		Search:       strings.TrimSpace(c.Query("search")),
		GroupCode:    strings.TrimSpace(c.Query("group_code")),
		DisplayGroup: strings.TrimSpace(c.Query("display_group")),
		CalcBasis:    strings.ToUpper(strings.TrimSpace(c.Query("calc_basis"))),
		IsAddition:   isAddPtr,
		Taxable:      taxablePtr,
		IsActive:     activePtr,
		Sort:         strings.TrimSpace(c.Query("sort")),
		Order:        strings.TrimSpace(c.Query("order")),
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

	items, meta, err := getComponentTypeModel().GetAll(c.Request.Context(), q)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve component types", err)
		return
	}

	utils.PaginationResponse(c, false, http.StatusOK, "Component types retrieved successfully", meta, items)
}

// GetOne ...
func (ComponentTypeController) GetOne(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid component type ID", nil)
		return
	}

	item, err := getComponentTypeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Component type not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to retrieve component type", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Component type retrieved successfully", item)
}

// Create ...
func (ComponentTypeController) Create(c *gin.Context) {
	var form payloads.CreateComponentTypeForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	form.CalcBasis = strings.ToUpper(strings.TrimSpace(form.CalcBasis))

	id, err := utils.FlexibleInsertReturnUUID(
		"sc_contract.contract_component_types",
		form,
		"id",
		map[string]string{
			"calc_basis": "$%d::sc_contract.calc_basis",
		},
	)
	if err != nil {
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Component type code already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to create component type", err)
		return
	}

	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), componentTypePrefixList)

	item, err := getComponentTypeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Component type was created, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Component type created successfully", item)

	_ = utils.LogScContractActivity(
		c,
		"contract_component_types",
		utils.ActivityActionCreate,
		item.ID,
		item.Code,
		"Berhasil menambahkan jenis komponen kontrak",
		item,
		nil,
	)
}

// Update ...
func (ComponentTypeController) Update(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid component type ID", nil)
		return
	}

	var form payloads.UpdateComponentTypeForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.FailErr(c, http.StatusUnprocessableEntity, "Invalid request body", err)
		return
	}

	if form.CalcBasis != nil {
		v := strings.ToUpper(strings.TrimSpace(*form.CalcBasis))
		form.CalcBasis = &v
	}

	oldItem, _ := getComponentTypeModel().GetOne(c.Request.Context(), id)

	aff, err := utils.FlexibleUpdateByID(
		"sc_contract.contract_component_types",
		form,
		"id", id,
		map[string]string{
			"calc_basis": "$%d::sc_contract.calc_basis",
		},
	)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Component type not found or no fields to update", nil)
			return
		}
		if utils.IsPGUniqueErr(err) {
			utils.StandarizedResponse(c, true, http.StatusConflict, "Component type code already exists", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update component type", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Component type not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(componentTypePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), componentTypePrefixList)

	item, err := getComponentTypeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Component type was updated, but failed to reload the record", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Component type updated successfully", item)

	changeDetail := utils.NewChangeDetail(oldItem, item)

	_ = utils.LogScContractActivity(
		c,
		"contract_component_types",
		utils.ActivityActionUpdate,
		item.ID,
		item.Code,
		"Mengubah data jenis komponen kontrak",
		changeDetail,
		nil,
	)
}

// Delete ...
func (ComponentTypeController) Delete(c *gin.Context) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid component type ID", nil)
		return
	}

	item, err := getComponentTypeModel().GetOne(c.Request.Context(), id)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Component type not found", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to load component type before deletion", err)
		return
	}

	aff, err := utils.FlexibleDeleteByID("sc_contract.contract_component_types", "id", id)
	if err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to delete component type", err)
		return
	}
	if aff == 0 {
		utils.StandarizedResponse(c, true, http.StatusNotFound, "Component type not found", nil)
		return
	}

	utils.InvalidateDetail(utils.Cache{R: db.GetRedis()}, c.Request.Context(), utils.DetailKey(componentTypePrefixDetail, id))
	utils.InvalidateLists(utils.Cache{R: db.GetRedis()}, c.Request.Context(), componentTypePrefixList)

	utils.StandarizedResponse(c, false, http.StatusOK, "Component type deleted successfully", item)

	_ = utils.LogScContractActivity(
		c,
		"contract_component_types",
		utils.ActivityActionDelete,
		item.ID,
		item.Code,
		"Berhasil menghapus jenis komponen kontrak",
		item,
		nil,
	)
}
