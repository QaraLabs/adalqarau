package error_notification

import (
	"regexp"
)

// DataRedactor handles redaction of sensitive information from error messages.
type DataRedactor struct {
	patterns []redactionPattern
}

type redactionPattern struct {
	regex       *regexp.Regexp
	replacement string
	description string
}

// NewDataRedactor creates a new DataRedactor with default sensitive data patterns.
func NewDataRedactor() *DataRedactor {
	patterns := []redactionPattern{
		// JWT tokens (typically base64 encoded strings that look like tokens)
		{
			regex: regexp.MustCompile(
				`\b[A-Za-z0-9\-_=]+\.[A-Za-z0-9\-_=]+\.[A-Za-z0-9\-_=]+\b`,
			),
			replacement: "[JWT_TOKEN_REDACTED]",
			description: "JWT tokens",
		},
		// Bearer tokens
		{
			regex:       regexp.MustCompile(`(?i)bearer\s+[a-zA-Z0-9\-_=+/]{20,}`),
			replacement: "Bearer [TOKEN_REDACTED]",
			description: "Bearer tokens",
		},
		// Email addresses
		{
			regex:       regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Z|a-z]{2,}\b`),
			replacement: "[EMAIL_REDACTED]",
			description: "Email addresses",
		},
		// Kazakhstan BIN/IIN (Business/Individual Identification Numbers)
		// BIN: 12 digits, IIN: 12 digits starting with specific patterns
		{
			regex:       regexp.MustCompile(`\b[0-9]{12}\b`),
			replacement: "[BIN_IIN_REDACTED]",
			description: "Kazakhstan BIN/IIN numbers",
		},
		// Credit card numbers (various formats)
		{
			regex:       regexp.MustCompile(`\b(?:\d{4}[\s\-]?){3}\d{4}\b`),
			replacement: "[CARD_NUMBER_REDACTED]",
			description: "Credit card numbers",
		},
		// Phone numbers (Kazakhstan format and international)
		{
			regex: regexp.MustCompile(
				`\+?7\s?\(?[0-9]{3}\)?\s?[0-9]{3}[\s\-]?[0-9]{2}[\s\-]?[0-9]{2}`,
			),
			replacement: "[PHONE_REDACTED]",
			description: "Phone numbers",
		},
		// IP addresses (basic pattern)
		{
			regex:       regexp.MustCompile(`\b(?:[0-9]{1,3}\.){3}[0-9]{1,3}\b`),
			replacement: "[IP_REDACTED]",
			description: "IP addresses",
		},
		// API keys (long alphanumeric strings that might be keys)
		{
			regex: regexp.MustCompile(
				`(?i)(?:api[_\-]?key|token|secret)[\"']?\s*[:=]\s*[\"']?([a-zA-Z0-9\-_=+/]{32,})[\"']?`,
			),
			replacement: "api_key=[API_KEY_REDACTED]",
			description: "API keys and secrets",
		},
		// Database connection strings
		{
			regex:       regexp.MustCompile(`(?i)(?:password|pwd)\s*=\s*[^\s;,)]+`),
			replacement: "password=[PASSWORD_REDACTED]",
			description: "Database passwords",
		},
		// Generic long alphanumeric strings that might be sensitive (50+ chars)
		{
			regex:       regexp.MustCompile(`\b[A-Za-z0-9\-_=+/]{50,}\b`),
			replacement: "[LONG_STRING_REDACTED]",
			description: "Long potentially sensitive strings",
		},
	}

	compiledPatterns := make([]redactionPattern, len(patterns))
	copy(compiledPatterns, patterns)

	return &DataRedactor{
		patterns: compiledPatterns,
	}
}

// RedactSensitiveData removes sensitive information from the given text.
func (r *DataRedactor) RedactSensitiveData(text string) string {
	result := text

	for _, pattern := range r.patterns {
		result = pattern.regex.ReplaceAllString(result, pattern.replacement)
	}

	return result
}

// RedactAndLimitSize redacts sensitive data and limits the message size.
func (r *DataRedactor) RedactAndLimitSize(text string, maxSize int) string {
	// First redact sensitive data
	redacted := r.RedactSensitiveData(text)

	// Then limit size
	if len(redacted) > maxSize {
		redacted = redacted[:maxSize] + "... [TRUNCATED]"
	}

	return redacted
}

// GetPatternDescriptions returns descriptions of all redaction patterns.
func (r *DataRedactor) GetPatternDescriptions() []string {
	descriptions := make([]string, len(r.patterns))
	for i, p := range r.patterns {
		descriptions[i] = p.description
	}
	return descriptions
}

// IsPotentiallySensitive checks if the text contains patterns that might be sensitive.
// This can be used for additional logging or alerts.
func (r *DataRedactor) IsPotentiallySensitive(text string) (bool, []string) {
	var matchedPatterns []string

	for _, pattern := range r.patterns {
		if pattern.regex.MatchString(text) {
			matchedPatterns = append(matchedPatterns, pattern.description)
		}
	}

	return len(matchedPatterns) > 0, matchedPatterns
}

// RedactJSONFields redacts sensitive data from JSON-like strings by field names.
func (r *DataRedactor) RedactJSONFields(text string, sensitiveFields []string) string {
	result := text

	for _, field := range sensitiveFields {
		// Pattern to match JSON field: "field": "value" or "field":"value"
		pattern := regexp.MustCompile(`"` + regexp.QuoteMeta(field) + `"\s*:\s*"[^"]*"`)
		result = pattern.ReplaceAllString(result, `"`+field+`": "[REDACTED]"`)

		// Pattern to match JSON field with no quotes: field: value
		pattern2 := regexp.MustCompile(regexp.QuoteMeta(field) + `\s*:\s*[^\s,}]+`)
		result = pattern2.ReplaceAllString(result, field+`: [REDACTED]`)
	}

	return result
}
