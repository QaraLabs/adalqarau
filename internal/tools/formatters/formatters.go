package formatters

import "fmt"

// FloatValueOrDash formats a float pointer as a string or returns "-" if nil.
func FloatValueOrDash(f *float64) string {
	if f != nil {
		return fmt.Sprintf("%.2f", *f)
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
