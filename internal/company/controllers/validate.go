package controllers

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/internal/company/models"
	"example.com/jkerp/erp/backend/utils"
)

// MustCompanyExist ...
func MustCompanyExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"Company ID is required",
		"Company not found",
		"Unable to verify company",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := models.NewCompanyModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

// MustCompanyIfProvided ...
func MustCompanyIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustCompanyExist)
}

// MustDepartmentExist ...
func MustDepartmentExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"Department ID is required",
		"Department not found",
		"Unable to verify department",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := models.NewDepartmentModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

// MustDepartmentIfProvided ...
func MustDepartmentIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustDepartmentExist)
}

// MustOfficeExist ...
func MustOfficeExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"Office ID is required",
		"Office not found",
		"Unable to verify office",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := models.NewOfficeModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

// MustOfficeIfProvided ...
func MustOfficeIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustOfficeExist)
}

// MustPositionLevelExist ...
func MustPositionLevelExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"Position level ID is required",
		"Position level not found",
		"Unable to verify position level",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := models.NewPositionLevelModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

// MustPositionLevelIfProvided ...
func MustPositionLevelIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustPositionLevelExist)
}

// MustPositionExist ...
func MustPositionExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"Position ID is required",
		"Position not found",
		"Unable to verify position",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := models.NewPositionModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

// MustPositionIfProvided ...
func MustPositionIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustPositionExist)
}

// MustWorkScheduleExist ...
func MustWorkScheduleExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"Work schedule ID is required",
		"Work schedule not found",
		"Unable to verify work schedule",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := models.NewWorkScheduleModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

// MustWorkScheduleIfProvided ...
func MustWorkScheduleIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustWorkScheduleExist)
}
