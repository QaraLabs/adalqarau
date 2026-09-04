package goszakup

import (
	"testing"
	"time"
)

func TestParseOWSTimeUsesKazakhstanTimezone(t *testing.T) {
	parsed, err := parseOWSTime("2026-09-04 18:00:00")
	if err != nil {
		t.Fatal(err)
	}
	if got := parsed.Format(time.RFC3339); got != "2026-09-04T18:00:00+05:00" {
		t.Fatalf("parsed OWS time = %s", got)
	}
}

func TestRegionFromKato(t *testing.T) {
	for code, want := range map[string]int32{"710000000": 1, "101010000": 4, "631010000": 9} {
		if got := regionFromKato([]string{code}); got != want {
			t.Fatalf("regionFromKato(%q) = %d, want %d", code, got, want)
		}
	}
}

func TestAcceptingApplicationsStatusFailsClosed(t *testing.T) {
	for _, name := range []string{
		"Опубликовано",
		"Опубликовано (прием заявок)",
		"Опубликовано (прием ценовых предложений)",
		"Опубликовано (дополнение заявок)",
	} {
		if !isAcceptingApplicationsStatus(name) {
			t.Fatalf("status %q must be active", name)
		}
	}
	for _, name := range []string{"Черновик", "Отменено", "Приостановлено", "Опубликовано (ожидание проведения аукциона)"} {
		if isAcceptingApplicationsStatus(name) {
			t.Fatalf("status %q must not be active", name)
		}
	}
}
