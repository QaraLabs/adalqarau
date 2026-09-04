package contract

import (
	"strings"
	"time"
)

var owsLocation, _ = time.LoadLocation("Asia/Almaty")

// ParseOWSTime parses portal timestamps. Explicit offsets are authoritative;
// timestamps without an offset are Kazakhstan portal local time.
func ParseOWSTime(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, false
	}
	if parsedAt, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsedAt, true
	}
	if owsLocation == nil {
		return time.Time{}, false
	}

	for _, layout := range []string{
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		time.DateOnly,
	} {
		if parsedAt, err := time.ParseInLocation(layout, value, owsLocation); err == nil {
			return parsedAt, true
		}
	}
	return time.Time{}, false
}

// NormalizeOWSTime returns a database-safe timestamp with an explicit offset.
func NormalizeOWSTime(value string) string {
	parsedAt, ok := ParseOWSTime(value)
	if !ok {
		return ""
	}
	return parsedAt.Format(time.RFC3339Nano)
}
