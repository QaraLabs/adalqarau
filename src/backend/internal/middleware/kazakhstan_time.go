package middleware

import "time"

const (
	kazakhstanTimezoneOffset = 5 * time.Hour

	defaultTimeFormat = "2006-01-02 15:04:05"
)

var kazakhstanLocation = loadKazakhstanLocation()

func loadKazakhstanLocation() *time.Location {
	location, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		return time.FixedZone("Asia/Almaty", int(kazakhstanTimezoneOffset/time.Second))
	}
	return location
}

func formatTimeInKazakhstanTZ(t time.Time) string {
	return t.In(kazakhstanLocation).Format(defaultTimeFormat)
}
