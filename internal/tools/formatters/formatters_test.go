package formatters_test

import (
	"testing"

	"github.com/DACA-Project/daca-api/internal/tools/formatters"
	"github.com/stretchr/testify/assert"
)

func TestFloatValueOrDash(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		f    *float64
		want string
	}{
		{
			name: "non-nil float value",
			f:    func() *float64 { v := 123.456; return &v }(),
			want: "123.46",
		},
		{
			name: "zero value",
			f:    func() *float64 { v := 0.0; return &v }(),
			want: "0.00",
		},
		{
			name: "negative value",
			f:    func() *float64 { v := -99.99; return &v }(),
			want: "-99.99",
		},
		{
			name: "nil float value",
			f:    nil,
			want: "-",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, formatters.FloatValueOrDash(tt.f))
		})
	}
}

func TestStringValueOrDash(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    *string
		want string
	}{
		{
			name: "non-nil non-empty string",
			s:    func() *string { v := "test value"; return &v }(),
			want: "test value",
		},
		{
			name: "empty string",
			s:    func() *string { v := ""; return &v }(),
			want: "-",
		},
		{
			name: "nil string",
			s:    nil,
			want: "-",
		},
		{
			name: "whitespace string",
			s:    func() *string { v := "   "; return &v }(),
			want: "   ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, formatters.StringValueOrDash(tt.s))
		})
	}
}
