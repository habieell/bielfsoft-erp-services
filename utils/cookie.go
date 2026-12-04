package utils

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func ParseTTLForCookie(s string) time.Duration {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" || len(s) < 2 {
		return 30 * 24 * time.Hour
	}
	unit := s[len(s)-1]
	val := s[:len(s)-1]
	var n int
	_, _ = fmt.Sscanf(val, "%d", &n)
	if n <= 0 {
		return 30 * 24 * time.Hour
	}
	switch unit {
	case 's':
		return time.Duration(n) * time.Second
	case 'm':
		return time.Duration(n) * time.Minute
	case 'h':
		return time.Duration(n) * time.Hour
	case 'd':
		return time.Duration(n) * 24 * time.Hour
	default:
		return 30 * 24 * time.Hour
	}
}

func SetRefreshCookie(c *gin.Context, token string) {
	ttlStr := Env("REFRESH_TOKEN_TTL", Env("JWT_REFRESH_TTL", "30d"))
	ttl := ParseTTLForCookie(ttlStr)
	maxAge := int(ttl.Seconds())

	domain := strings.TrimSpace(Env("COOKIE_DOMAIN", ""))

	env := strings.ToUpper(strings.TrimSpace(Env("ENV", "LOCAL")))
	isProd := env == "PRODUCTION"

	secureEnv := strings.ToLower(strings.TrimSpace(Env("COOKIE_SECURE", "")))
	secure := secureEnv == "true"
	if !secure && isProd {
		secure = true
	}

	sameSite := http.SameSiteLaxMode
	if isProd {
		sameSite = http.SameSiteNoneMode
	}

	cookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    token,
		Path:     "/",
		Domain:   domain,
		MaxAge:   maxAge,
		Expires:  time.Now().Add(ttl),
		HttpOnly: true,
		Secure:   secure,
		SameSite: sameSite,
	}

	http.SetCookie(c.Writer, cookie)
}

func ClearRefreshCookie(c *gin.Context) {
	domain := strings.TrimSpace(Env("COOKIE_DOMAIN", ""))

	env := strings.ToUpper(strings.TrimSpace(Env("ENV", "LOCAL")))
	isProd := env == "PRODUCTION"

	secureEnv := strings.ToLower(strings.TrimSpace(Env("COOKIE_SECURE", "")))
	secure := secureEnv == "true"
	if !secure && isProd {
		secure = true
	}

	sameSite := http.SameSiteLaxMode
	if isProd {
		sameSite = http.SameSiteNoneMode
	}

	cookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		Domain:   domain,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   secure,
		SameSite: sameSite,
	}

	http.SetCookie(c.Writer, cookie)
}
