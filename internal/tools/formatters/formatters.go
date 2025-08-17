package formatters

import (
	"github.com/shopspring/decimal"
)

const (
	// DecimalPlaces defines the number of decimal places for financial calculations.
	DecimalPlaces = 2
)

// FloatValueOrDash formats a float pointer as a string or returns "-" if nil.
// Now uses decimal for precise financial calculations.
func FloatValueOrDash(f *float64) string {
	if f != nil {
		// Use decimal for precise financial formatting
		d := decimal.NewFromFloat(*f)
		return d.StringFixed(DecimalPlaces)
	}
	return "-"
}

// StringValueOrDash returns the string value or "-" if nil or empty.
func StringValueOrDash(s *string) string {
	if s != nil && *s != "" {
		return *s
	}
	return "-"
}

// HumanizeFloat formats a float value in human-readable format (e.g., "1.2K", "1.5M").

// DecimalFromFloat creates a decimal from float pointer for precise calculations.

// FormatCurrency formats a decimal value as currency with proper precision.

// FormatPercentage formats a float as a percentage with 2 decimal places.

// FormatBytes formats bytes in human-readable format.

// FormatOrdinal formats a number as an ordinal (1st, 2nd, 3rd, etc.).
