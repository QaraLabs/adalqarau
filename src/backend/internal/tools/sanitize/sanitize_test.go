package sanitize_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sanitize"
	"github.com/stretchr/testify/assert"
)

func TestUTF8String(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "valid UTF-8 string unchanged",
			input:    "Hello, World!",
			expected: "Hello, World!",
		},
		{
			name:     "Russian text unchanged",
			input:    "Привет, мир!",
			expected: "Привет, мир!",
		},
		{
			name:     "removes null bytes",
			input:    "Hello\x00World",
			expected: "HelloWorld",
		},
		{
			name:     "removes multiple null bytes",
			input:    "\x00Test\x00String\x00",
			expected: "TestString",
		},
		{
			name:     "removes invalid UTF-8 sequence",
			input:    "Hello\x80World",
			expected: "HelloWorld",
		},
		{
			name:     "empty string unchanged",
			input:    "",
			expected: "",
		},
		{
			name:     "mixed valid and invalid bytes",
			input:    "Тест\x00\x80данных",
			expected: "Тестданных",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sanitize.UTF8String(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
