package middleware

import "time"

const (
	kazakhstanTimezoneOffset = 6 * time.Hour

	defaultTimeFormat = "2006-01-02 15:04:05"
)

func formatTimeInKazakhstanTZ(t time.Time) string {
	location, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		return t.UTC().Add(kazakhstanTimezoneOffset).Format(defaultTimeFormat)
	}
	return t.In(location).Format(defaultTimeFormat)
}
