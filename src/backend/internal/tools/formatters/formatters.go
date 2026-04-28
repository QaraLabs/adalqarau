package formatters

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	decimalPlaces = 2

	kazakhstanTimezoneOffset = 6 * time.Hour

	defaultTimeFormat = "2006-01-02 15:04:05"
)

func FloatValueOrDash(f *float64) string {
	if f != nil {
		d := decimal.NewFromFloat(*f)
		return d.StringFixed(decimalPlaces)
	}
	return "-"
}

func StringValueOrDash(s *string) string {
	if s != nil && *s != "" {
		return *s
	}
	return "-"
}

func FormatTimeInKazakhstanTZ(t time.Time) string {
	location, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		return t.UTC().Add(kazakhstanTimezoneOffset).Format(defaultTimeFormat)
	}
	return t.In(location).Format(defaultTimeFormat)
}
