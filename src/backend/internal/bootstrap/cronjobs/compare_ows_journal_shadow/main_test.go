package compareowsjournalshadow

import (
	"context"
	"log/slog"
	"testing"
	"time"
)

func TestCheckTokenExpiry(t *testing.T) {
	t.Parallel()
	location, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 9, 4, 12, 0, 0, 0, location)
	for _, test := range []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "not configured"},
		{name: "valid date", value: "2027-02-28"},
		{name: "valid timestamp", value: "2027-02-28T00:00:00+06:00"},
		{name: "expired", value: "2026-09-03", wantErr: true},
		{name: "invalid", value: "next year", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			checkErr := checkTokenExpiry(context.Background(), slog.New(slog.DiscardHandler), test.value, now, location)
			if (checkErr != nil) != test.wantErr {
				t.Fatalf("error = %v, wantErr %v", checkErr, test.wantErr)
			}
		})
	}
}
