package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"

	"example.com/jkerp/erp/backend/utils"
)

// TokenAuthMiddleware ...
type TokenAuthMiddleware struct{}

// Validate ...
func (mid TokenAuthMiddleware) Validate() gin.HandlerFunc {
	return func(c *gin.Context) {
		accessSecret := utils.MustEnv("ACCESS_SECRET")
		bear := c.GetHeader("Authorization")
		if !strings.HasPrefix(strings.ToLower(bear), "bearer ") {
			utils.StandarizedResponse(c, true, http.StatusUnauthorized, "Please login first", nil)
			c.Abort()
			return
		}
		raw := strings.TrimSpace(bear[7:])
		tkn, err := jwt.Parse(raw, func(token *jwt.Token) (interface{}, error) {
			return []byte(accessSecret), nil
		})
		if err != nil || !tkn.Valid {
			utils.StandarizedResponse(c, true, http.StatusUnauthorized, "Please login first", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireRoles ...
func (mid TokenAuthMiddleware) RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[strings.ToUpper(strings.TrimSpace(r))] = struct{}{}
	}
	return func(c *gin.Context) {
		accessSecret := utils.MustEnv("ACCESS_SECRET")
		bear := c.GetHeader("Authorization")
		if !strings.HasPrefix(strings.ToLower(bear), "bearer ") {
			utils.StandarizedResponse(c, true, http.StatusUnauthorized, "Please login first", nil)
			c.Abort()
			return
		}
		raw := strings.TrimSpace(bear[7:])

		claims := jwt.MapClaims{}
		tkn, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(accessSecret), nil
		})
		if err != nil || !tkn.Valid {
			utils.StandarizedResponse(c, true, http.StatusUnauthorized, "Please login first", nil)
			c.Abort()
			return
		}

		roleVal, _ := claims["role_client"].(string)
		if roleVal == "" {
			roleVal, _ = claims["role"].(string)
		}
		if roleVal == "" {
			utils.StandarizedResponse(c, true, http.StatusForbidden, "Forbidden access", nil)
			c.Abort()
			return
		}
		if _, ok := allowed[strings.ToUpper(roleVal)]; !ok {
			utils.StandarizedResponse(c, true, http.StatusForbidden, "Forbidden access", nil)
			c.Abort()
			return
		}

		// Inject minimal user context
		if v, _ := claims["sub"].(string); v != "" {
			c.Set("auth_id", v)
		} else if v, _ := claims["id"].(string); v != "" {
			c.Set("auth_id", v)
		}
		if v, _ := claims["email"].(string); v != "" {
			c.Set("email", v)
		}
		if v, _ := claims["user_id"].(string); v != "" {
			c.Set("user_id", v)
		}
		c.Set("role", roleVal)

		c.Next()
	}
}

// ValidateAdmin ...
func (mid TokenAuthMiddleware) ValidateAdmin() gin.HandlerFunc {
	return mid.RequireRoles("ADMIN")
}

// ValidateOwner ...
func (mid TokenAuthMiddleware) ValidateOwner() gin.HandlerFunc {
	return mid.RequireRoles("OWNER")
}

// ValidateHR ...
func (mid TokenAuthMiddleware) ValidateHR() gin.HandlerFunc {
	return mid.RequireRoles("HR", "OWNER")
}

// ValidateFinance ...
func (mid TokenAuthMiddleware) ValidateFinance() gin.HandlerFunc {
	return mid.RequireRoles("FINANCE")
}

// ValidateEmployee ...
func (mid TokenAuthMiddleware) ValidateEmployee() gin.HandlerFunc {
	return mid.RequireRoles("EMPLOYEE")
}

// ValidateAdminOrHR ...
func (mid TokenAuthMiddleware) ValidateAdminOrHR() gin.HandlerFunc {
	return mid.RequireRoles("ADMIN", "HR", "OWNER")
}

// ValidateAdminOrFinance ...
func (mid TokenAuthMiddleware) ValidateAdminOrFinance() gin.HandlerFunc {
	return mid.RequireRoles("ADMIN", "FINANCE")
}

// ValidateAdminOrEmployee ...
func (mid TokenAuthMiddleware) ValidateAdminOrEmployee() gin.HandlerFunc {
	return mid.RequireRoles("ADMIN", "EMPLOYEE")
}

// ValidateAdminOrHROrFinance ...
func (mid TokenAuthMiddleware) ValidateAdminOrHROrFinance() gin.HandlerFunc {
	return mid.RequireRoles("ADMIN", "HR", "FINANCE", "OWNER")
}

// ValidateEmployeeOrHROrFinance ...
func (mid TokenAuthMiddleware) ValidateEmployeeOrHROrFinance() gin.HandlerFunc {
	return mid.RequireRoles("EMPLOYEE", "HR", "FINANCE", "OWNER")
}

// ValidateAll ...
func (mid TokenAuthMiddleware) ValidateAll() gin.HandlerFunc {
	return mid.RequireRoles("ADMIN", "HR", "EMPLOYEE", "FINANCE", "OWNER")
}
