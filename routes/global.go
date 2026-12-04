package routes

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func resolvePostmanFile(filename string) string {
	candidates := []string{
		filepath.Join("..", "docs", "postman", filename),
		filepath.Join("docs", "postman", filename),
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return candidates[0]
}

// addGlobalRoutes ...
func addGlobalRoutes(route *gin.Engine) {
	route.GET("", func(c *gin.Context) {
		c.JSON(http.StatusOK, "Welcome To PT Nusantara Teknologi & Distribusi Tbk - JKerp Enterprise HRIS & ERP")
	})

	route.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, "PONG!!!")
	})

	route.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "service healthy",
		})
	})

	route.GET("/postman/collection.json", func(c *gin.Context) {
		c.File(resolvePostmanFile("JKerp_Enterprise_ERP.postman_collection.json"))
	})

	route.GET("/postman/environment.json", func(c *gin.Context) {
		c.File(resolvePostmanFile("JKerp_Local.postman_environment.json"))
	})
}
