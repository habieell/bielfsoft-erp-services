package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"example.com/jkerp/erp/backend/responses"
)

// StandarizedResponse ...
func StandarizedResponse(c *gin.Context, abort bool, code int, msg string, data interface{}) {
	res := responses.StandardResponse{Status: code, Message: msg, Data: data}
	if abort {
		c.AbortWithStatusJSON(code, res)
		return
	}
	c.JSON(code, res)
}

// PaginationResponse ...
func PaginationResponse(c *gin.Context, abort bool, code int, msg string, meta interface{}, data interface{}) {
	res := responses.StandardResponsePagination{Status: code, Message: msg, Meta: meta, Data: data}
	if abort {
		c.AbortWithStatusJSON(code, res)
		return
	}
	c.JSON(code, res)
}

func OK(c *gin.Context, msg string, data interface{}) {
	StandarizedResponse(c, false, http.StatusOK, msg, data)
}
func Fail(c *gin.Context, code int, msg string) { StandarizedResponse(c, true, code, msg, nil) }
