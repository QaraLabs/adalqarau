package excel

import "github.com/shopspring/decimal"

const decimalPlaces = 2

func floatValueOrDash(f *float64) string {
	if f != nil {
		d := decimal.NewFromFloat(*f)
		return d.StringFixed(decimalPlaces)
	}
	return "-"
}

func stringValueOrDash(s *string) string {
	if s != nil && *s != "" {
		return *s
	}
	return "-"
}
