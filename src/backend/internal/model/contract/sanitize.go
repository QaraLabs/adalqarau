package contract

import (
	"strings"
	"unicode/utf8"
)

// sanitizeUTF8String removes null bytes and invalid UTF-8 sequences from a string.
// This is useful for sanitizing data from external APIs that may contain
// invalid characters that PostgreSQL rejects.
func sanitizeUTF8String(s string) string {
	// Remove null bytes (0x00)
	s = strings.ReplaceAll(s, "\x00", "")

	// If the string is already valid UTF-8, return it as-is
	if utf8.ValidString(s) {
		return s
	}

	// Build a new string with only valid UTF-8 runes
	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			// Invalid byte sequence, skip it
			i++
			continue
		}
		b.WriteRune(r)
		i += size
	}

	return b.String()
}
