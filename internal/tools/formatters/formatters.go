package formatters

import (
	"fmt"

	"github.com/dustin/go-humanize"
	"github.com/shopspring/decimal"
)

const (
	// DecimalPlaces defines the number of decimal places for financial calculations.
	DecimalPlaces = 2
	// PercentageMultiplier is used to convert decimal to percentage.
	PercentageMultiplier = 100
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
func HumanizeFloat(f *float64) string {
	if f != nil {
		// Convert to uint64 for humanize (assuming non-negative financial values)
		if *f >= 0 {
			return humanize.Comma(int64(*f))
		}
		return fmt.Sprintf("-%s", humanize.Comma(int64(-*f)))
	}
	return "-"
}

// DecimalFromFloat creates a decimal from float pointer for precise calculations.
func DecimalFromFloat(f *float64) decimal.Decimal {
	if f != nil {
		return decimal.NewFromFloat(*f)
	}
	return decimal.Zero
}

// FormatCurrency formats a decimal value as currency with proper precision.
func FormatCurrency(d decimal.Decimal, currencySymbol string) string {
	return fmt.Sprintf("%s %s", currencySymbol, humanize.Comma(d.IntPart()))
}

// FormatPercentage formats a float as a percentage with 2 decimal places.
func FormatPercentage(f *float64) string {
	if f != nil {
		d := decimal.NewFromFloat(*f * PercentageMultiplier)
		return d.StringFixed(DecimalPlaces) + "%"
	}
	return "-"
}

// FormatBytes formats bytes in human-readable format.
func FormatBytes(bytes uint64) string {
	return humanize.Bytes(bytes)
}

// FormatOrdinal formats a number as an ordinal (1st, 2nd, 3rd, etc.).
func FormatOrdinal(n int) string {
	return humanize.Ordinal(n)
}
