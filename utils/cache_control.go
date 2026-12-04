package utils

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

// SetPrivateCache ...
func SetPrivateCache(c *gin.Context, seconds int) {
	c.Header("Cache-Control", fmt.Sprintf("private, max-age=%d", seconds))
	c.Header("Vary", "Authorization, Cookie")
}
