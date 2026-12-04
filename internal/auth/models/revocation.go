package models

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"

	"example.com/jkerp/erp/backend/db"
)

var (
	memRevokedMu sync.RWMutex
	memRevoked   = make(map[string]time.Time)
)

func hashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func revokeRefreshToken(ctx context.Context, raw string, ttl time.Duration) {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	key := "auth:revoked_refresh:" + hashRefreshToken(raw)

	memRevokedMu.Lock()
	memRevoked[key] = time.Now().Add(ttl)
	memRevokedMu.Unlock()

	if rc := db.GetRedis(); rc != nil {
		_ = rc.Set(ctx, key, "1", ttl).Err()
	}
}

func isRefreshTokenRevoked(ctx context.Context, raw string) bool {
	key := "auth:revoked_refresh:" + hashRefreshToken(raw)

	memRevokedMu.RLock()
	exp, found := memRevoked[key]
	memRevokedMu.RUnlock()
	if found {
		if time.Now().Before(exp) {
			return true
		}
		memRevokedMu.Lock()
		delete(memRevoked, key)
		memRevokedMu.Unlock()
	}

	if rc := db.GetRedis(); rc != nil {
		n, err := rc.Exists(ctx, key).Result()
		if err == nil && n > 0 {
			return true
		}
	}
	return false
}

func resetMemRevokedForTest() {
	memRevokedMu.Lock()
	memRevoked = make(map[string]time.Time)
	memRevokedMu.Unlock()
}
