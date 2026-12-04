package models

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/auth/responses"
)

func TestRefreshTokenRevocation_MiniredisLogoutAndRotationReplay(t *testing.T) {
	mr := miniredis.RunT(t)

	t.Setenv("REDIS_HOST", mr.Addr())
	t.Setenv("REDIS_USERNAME", "")
	t.Setenv("REDIS_PASSWORD", "")
	t.Setenv("ACCESS_SECRET", "test-access-secret-32-bytes-minimum")
	t.Setenv("REFRESH_SECRET", "test-refresh-secret-32-bytes-minimum")
	t.Setenv("JWT_ISSUER", "bielsoft-erp")
	t.Setenv("JWT_AUDIENCE", "bielsoft-erp-web")

	db.InitRedis()
	resetMemRevokedForTest()

	m := AuthModel{}
	ctx := context.Background()
	authRec := responses.AuthRecord{
		ID:       uuid.New(),
		Email:    "finance@erp-test.invalid",
		Role:     "FINANCE",
		IsActive: true,
	}

	// 1. Sign refresh token and log out -> must persist revocation key in Redis (miniredis)
	refreshTok, err := m.signRefreshToken(authRec)
	if err != nil {
		t.Fatalf("signRefreshToken failed: %v", err)
	}

	ok, reason := m.Logout(ctx, refreshTok, "127.0.0.1", "go-test")
	if !ok || reason != "revoked" {
		t.Fatalf("expected Logout ok=true reason=revoked, got ok=%v reason=%q", ok, reason)
	}

	redisKey := "auth:revoked_refresh:" + hashRefreshToken(refreshTok)
	if !mr.Exists(redisKey) {
		t.Fatalf("expected revocation key %s to exist in Redis", redisKey)
	}

	// Clear in-memory map to prove revocation is enforced purely via db.GetRedis() (multi-instance safe)
	resetMemRevokedForTest()

	// 2. Replaying the logged-out refresh token must be rejected with token_revoked
	_, _, _, err = m.Refresh(ctx, refreshTok)
	if err == nil || err.Error() != "token_revoked" {
		t.Fatalf("expected Refresh to fail with token_revoked after logout, got %v", err)
	}

	// 3. Rotation replay check: once a token is revoked during rotation, replaying it via Redis is rejected
	rotatedOldTok, err := m.signRefreshToken(authRec)
	if err != nil {
		t.Fatalf("signRefreshToken 2 failed: %v", err)
	}
	revokeRefreshToken(ctx, rotatedOldTok, 10*time.Minute)
	resetMemRevokedForTest()

	_, _, _, err = m.Refresh(ctx, rotatedOldTok)
	if err == nil || err.Error() != "token_revoked" {
		t.Fatalf("expected Refresh replay of rotated token to fail with token_revoked, got %v", err)
	}
}
