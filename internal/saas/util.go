package saas

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

func isNoRows(err error) bool {
	return err != nil && errors.Is(err, sql.ErrNoRows)
}

func trim(s string) string {
	return strings.TrimSpace(s)
}

func trimLower(s string) string {
	return strings.TrimSpace(strings.ToLower(s))
}

func nowMilli() int64 {
	return time.Now().UnixMilli()
}

func millisToTime(ms int64) time.Time {
	return time.UnixMilli(ms)
}

// isUniqueViolation detects SQLite unique constraint violation (and common patterns for other DBs).
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "UNIQUE constraint") ||
		strings.Contains(s, "unique constraint") ||
		strings.Contains(s, "Duplicate entry") ||
		strings.Contains(s, "23505") // PostgreSQL unique_violation
}
