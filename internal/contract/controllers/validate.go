package controllers

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	companymodels "example.com/jkerp/erp/backend/internal/company/models"
	"example.com/jkerp/erp/backend/internal/contract/models"
	usermodels "example.com/jkerp/erp/backend/internal/user/models"
	"example.com/jkerp/erp/backend/utils"
)

// MustContractExist ...
func MustContractExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"Contract ID is required",
		"Contract not found",
		"Unable to verify contract",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := models.NewContractModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

// MustContractIfProvided ...
func MustContractIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustContractExist)
}

// MustComponentTypeExist ...
func MustComponentTypeExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"Component type ID is required",
		"Component type not found",
		"Unable to verify component type",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := models.NewComponentTypeModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

// MustComponentTypeIfProvided ...
func MustComponentTypeIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustComponentTypeExist)
}

// ctValidateAttendanceRules ...
func ctValidateAttendanceRules(c *gin.Context, mode string, workScheduleID *uuid.UUID, target *int) bool {
	m := strings.ToUpper(strings.TrimSpace(mode))

	if m == "SCHEDULED" {
		if workScheduleID == nil || *workScheduleID == uuid.Nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "work_schedules_id is required for SCHEDULED", nil)
			return false
		}
		if target != nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "target_work_minutes is not allowed for SCHEDULED", nil)
			return false
		}
		return true
	}

	if m == "FLEXIBLE" {
		if workScheduleID != nil && *workScheduleID != uuid.Nil {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "work_schedules_id is not allowed for FLEXIBLE", nil)
			return false
		}
		if target == nil || *target <= 0 {
			utils.StandarizedResponse(c, true, http.StatusBadRequest, "target_work_minutes is required for FLEXIBLE", nil)
			return false
		}
		return true
	}

	utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid attendance_mode", nil)
	return false
}

// helpers FK
func ctMustUserExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"User ID is required",
		"User not found",
		"Unable to verify user",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := usermodels.NewUserModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

func ctMustCompanyExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"Company ID is required",
		"Company not found",
		"Unable to verify company",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := companymodels.NewCompanyModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

func ctMustOfficeExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"Office ID is required",
		"Office not found",
		"Unable to verify office",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := companymodels.NewOfficeModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

func ctMustDepartmentIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, func(c *gin.Context, id uuid.UUID) bool {
		return utils.MustExist(
			c, id,
			"Department ID is required",
			"Department not found",
			"Unable to verify department",
			func(ctx context.Context, id uuid.UUID) error {
				_, err := companymodels.NewDepartmentModel(utils.CacheValidator()).GetOne(ctx, id)
				return err
			},
		)
	})
}

func ctMustPositionIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, func(c *gin.Context, id uuid.UUID) bool {
		return utils.MustExist(
			c, id,
			"Position ID is required",
			"Position not found",
			"Unable to verify position",
			func(ctx context.Context, id uuid.UUID) error {
				_, err := companymodels.NewPositionModel(utils.CacheValidator()).GetOne(ctx, id)
				return err
			},
		)
	})
}

func ctMustWorkScheduleIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, func(c *gin.Context, id uuid.UUID) bool {
		return utils.MustExist(
			c, id,
			"Work schedule ID is required",
			"Work schedule not found",
			"Unable to verify work schedule",
			func(ctx context.Context, id uuid.UUID) error {
				_, err := companymodels.NewWorkScheduleModel(utils.CacheValidator()).GetOne(ctx, id)
				return err
			},
		)
	})
}
