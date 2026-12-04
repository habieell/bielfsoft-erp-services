package utils

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"example.com/jkerp/erp/backend/db"
)

// CacheValidator ...
func CacheValidator() Cache { return Cache{R: db.GetRedis()} }

// MustExist is a tiny template that handles nil/empty checks, DB lookup, and error responses.
func MustExist(
	c *gin.Context,
	id uuid.UUID,
	requiredMsg string,
	notFoundMsg string,
	verifyErrMsg string,
	fetch func(ctx context.Context, id uuid.UUID) error,
) bool {
	if id == uuid.Nil {
		StandarizedResponse(c, true, http.StatusUnprocessableEntity, requiredMsg, nil)
		return false
	}
	if err := fetch(c.Request.Context(), id); err != nil {
		if IsNoRowsErr(err) {
			StandarizedResponse(c, true, http.StatusUnprocessableEntity, notFoundMsg, nil)
		} else {
			FailErr(c, http.StatusInternalServerError, verifyErrMsg, err)
		}
		return false
	}
	return true
}

// MustIfProvided wraps a checker for optional UUID fields (PATCH/UPDATE forms).
func MustIfProvided(c *gin.Context, id *uuid.UUID, must func(*gin.Context, uuid.UUID) bool) bool {
	if id == nil {
		return true
	}
	return must(c, *id)
}
