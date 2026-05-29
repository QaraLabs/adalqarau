package main

import (
	"testing"
	"time"
)

func TestParseContractResyncRangeDefaultsFrom(t *testing.T) {
	from, to, err := parseContractResyncRange(contractResyncInput{
		To: "2026-05-29",
	})
	if err != nil {
		t.Fatalf("parse range: %v", err)
	}

	if got, want := from.Format(time.DateOnly), contractResyncDefaultFrom; got != want {
		t.Fatalf("from = %s, want %s", got, want)
	}

	if got, want := to.Format(time.DateOnly), "2026-05-29"; got != want {
		t.Fatalf("to = %s, want %s", got, want)
	}
}

func TestParseContractResyncRangeRejectsInvertedRange(t *testing.T) {
	_, _, err := parseContractResyncRange(contractResyncInput{
		From: "2026-05-29",
		To:   "2026-05-28",
	})
	if err == nil {
		t.Fatal("expected inverted range error")
	}
}
