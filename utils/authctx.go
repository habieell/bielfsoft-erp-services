package utils

import (
	"database/sql"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
)

// GetAuthID returns auth_id from Gin context if present.
func GetAuthID(c *gin.Context) (uuid.UUID, bool) {
	if v, ok := c.Get("auth_id"); ok {
		if s, ok2 := v.(string); ok2 && strings.TrimSpace(s) != "" {
			u, err := uuid.Parse(s)
			if err == nil {
				return u, true
			}
		}
	}
	return uuid.Nil, false
}

// GetUserID returns user_id from Gin context if present.
func GetUserID(c *gin.Context) (uuid.UUID, bool) {
	if v, ok := c.Get("user_id"); ok {
		if s, ok2 := v.(string); ok2 && strings.TrimSpace(s) != "" {
			u, err := uuid.Parse(s)
			if err == nil {
				return u, true
			}
		}
	}
	return uuid.Nil, false
}

// ResolveUserID returns user_id using ctx → user_id or resolves by auth_id via DB.
func ResolveUserID(c *gin.Context) (uuid.UUID, error) {
	// prefer user_id from token if exists
	if uid, ok := GetUserID(c); ok {
		return uid, nil
	}
	// fallback: map auth_id -> users.id
	authID, ok := GetAuthID(c)
	if !ok || authID == uuid.Nil {
		return uuid.Nil, sql.ErrNoRows
	}
	var uid uuid.UUID
	err := db.GetDB().Db.QueryRowContext(c, `SELECT id FROM sc_user.users WHERE auth_id = $1 LIMIT 1`, authID).Scan(&uid)
	if err != nil {
		return uuid.Nil, err
	}
	return uid, nil
}

// MustResolveUserID wraps ResolveUserID and returns standardized 400 on error.
func MustResolveUserID(c *gin.Context) (uuid.UUID, bool) {
	uid, err := ResolveUserID(c)
	if err != nil || uid == uuid.Nil {
		StandarizedResponse(c, true, 400, "Missing user context", nil)
		return uuid.Nil, false
	}
	return uid, true
}
