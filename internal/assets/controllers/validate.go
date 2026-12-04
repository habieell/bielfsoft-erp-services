package controllers

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	assetmodels "example.com/jkerp/erp/backend/internal/assets/models"
	companymodels "example.com/jkerp/erp/backend/internal/company/models"
	usermodels "example.com/jkerp/erp/backend/internal/user/models"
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
			_, err := companymodels.NewCompanyModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

// MustCompanyIfProvided ...
func MustCompanyIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustCompanyExist)
}

// MustOfficeExistForAssets ...
func MustOfficeExistForAssets(c *gin.Context, id uuid.UUID) bool {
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

// MustOfficeIfProvidedForAssets ...
func MustOfficeIfProvidedForAssets(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustOfficeExistForAssets)
}

// MustVehicleExist ...
func MustVehicleExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"Vehicle ID is required",
		"Vehicle not found",
		"Unable to verify vehicle",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := assetmodels.NewVehicleModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

// MustVehicleIfProvided ...
func MustVehicleIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustVehicleExist)
}

// MustUserExistForAssets ...
func MustUserExistForAssets(c *gin.Context, id uuid.UUID) bool {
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

// MustUserIfProvidedForAssets ...
func MustUserIfProvidedForAssets(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustUserExistForAssets)
}
