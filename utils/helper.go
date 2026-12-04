package utils

import (
	"crypto/sha1"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// Env returns value or default.
func Env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// MustEnv fatals if missing.
func MustEnv(k string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	log.Fatalf("missing env: %s", k)
	return ""
}

// NormalizeSort returns validated "column" and "ASC|DESC".
func NormalizeSort(sort, order string, allowed map[string]string, defaultCol string) (col, dir string) {
	col = allowed[strings.ToLower(strings.TrimSpace(sort))]
	if col == "" {
		col = defaultCol
	}
	dir = strings.ToUpper(strings.TrimSpace(order))
	if dir != "ASC" && dir != "DESC" {
		dir = "DESC"
	}
	return
}

// WithJitter ...
func WithJitter(ttl time.Duration, pct int) time.Duration {
	if pct <= 0 {
		return ttl
	}
	delta := time.Duration(int64(ttl) * int64(pct) / 100)
	if delta <= 0 {
		return ttl
	}
	j := time.Duration(rand.Int63n(int64(delta*2))) - delta
	return ttl + j
}

// ETag ...
func ETag(parts ...string) string {
	h := sha1.New()
	for _, p := range parts {
		_, _ = io.WriteString(h, p)
		_, _ = h.Write([]byte{0})
	}
	return fmt.Sprintf(`W/"%x"`, h.Sum(nil))
}

// IsPGUniqueErr ...
func IsPGUniqueErr(err error) bool {
	var pqe *pq.Error
	if errors.As(err, &pqe) {
		return string(pqe.Code) == "23505"
	}
	return false
}

// UUIDOrNil ...
func UUIDOrNil(u *uuid.UUID) string {
	if u == nil {
		return ""
	}
	return u.String()
}

// StrOrNil ...
func StrOrNil(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}

// TimeOrNil ...
func TimeOrNil(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format("2006-01-02")
}

// IntOrNil ...
func IntOrNil(i *int) string {
	if i == nil {
		return ""
	}
	return strconv.Itoa(*i)
}

// PtrStr ...
func PtrStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ValidLatLng ...
func ValidLatLng(lat, lng float64) bool {
	if lat < -90 || lat > 90 {
		return false
	}
	if lng < -180 || lng > 180 {
		return false
	}
	return true
}

// ParseTTL ...
func ParseTTL(s string) time.Duration {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" || len(s) < 2 {
		return 30 * 24 * time.Hour
	}
	unit := s[len(s)-1]
	val := s[:len(s)-1]
	n, _ := strconv.Atoi(val)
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

// ParseDate ...
func ParseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

// ParseDatePtr ...
func ParseDatePtr(s *string) (*time.Time, error) {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", strings.TrimSpace(*s))
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// IsNoRowsErr ...
func IsNoRowsErr(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

type NullableUUID struct {
	Set   bool
	Valid bool
	Value uuid.UUID
}

func (n *NullableUUID) UnmarshalJSON(b []byte) error {
	n.Set = true
	if string(b) == "null" {
		n.Valid = false
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return errors.New("invalid uuid format")
	}
	u, err := uuid.Parse(s)
	if err != nil {
		return errors.New("invalid uuid format")
	}
	n.Valid = true
	n.Value = u
	return nil
}

func StringValue(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}
