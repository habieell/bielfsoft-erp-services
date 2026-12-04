package utils

import (
	"database/sql"
	"strings"
	"time"

	"github.com/google/uuid"
)

func TxSafeRollback(tx *sql.Tx) error {
	if tx == nil {
		return nil
	}
	_ = tx.Rollback()
	return nil
}

func StrPtrTrim(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func StrPtrUpper(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.ToUpper(strings.TrimSpace(*s))
	if t == "" {
		return nil
	}
	return &t
}

func UUIDPtrString(v *uuid.UUID) string {
	if v == nil || *v == uuid.Nil {
		return ""
	}
	return strings.TrimSpace(v.String())
}

func UUIDPtrFromString(raw string) *uuid.UUID {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	id, err := uuid.Parse(s)
	if err != nil || id == uuid.Nil {
		return nil
	}
	return &id
}

func DateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
