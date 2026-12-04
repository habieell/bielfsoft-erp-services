package controllers

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/internal/user/models"
	"example.com/jkerp/erp/backend/utils"
)

// MustUserExist ...
func MustUserExist(c *gin.Context, id uuid.UUID) bool {
	return utils.MustExist(
		c, id,
		"User ID is required",
		"User not found",
		"Unable to verify user",
		func(ctx context.Context, id uuid.UUID) error {
			_, err := models.NewUserModel(utils.CacheValidator()).GetOne(ctx, id)
			return err
		},
	)
}

// MustUserIfProvided ...
func MustUserIfProvided(c *gin.Context, id *uuid.UUID) bool {
	return utils.MustIfProvided(c, id, MustUserExist)
}
