package utils

import (
	"context"
	"strings"

	"github.com/google/uuid"
)

func DetailKey(prefix string, id uuid.UUID) string {
	return prefix + ":" + id.String()
}

func ListKey(prefix string, parts ...string) string {
	ss := make([]string, 0, len(parts)+1)
	ss = append(ss, prefix)
	for _, p := range parts {
		ss = append(ss, strings.ToLower(strings.TrimSpace(p)))
	}
	return strings.Join(ss, ":")
}

func CountListKey(prefix string, parts ...string) string {
	ss := make([]string, 0, len(parts)+2)
	ss = append(ss, prefix, "count")
	for _, p := range parts {
		ss = append(ss, strings.ToLower(strings.TrimSpace(p)))
	}
	return strings.Join(ss, ":")
}

func InvalidateDetail(c Cache, ctx context.Context, key string) {
	c.Del(ctx, key)
}

func InvalidateLists(c Cache, ctx context.Context, prefix string) {
	c.DelPattern(ctx, prefix+":*")
	c.DelPattern(ctx, prefix+":count:*")
}
