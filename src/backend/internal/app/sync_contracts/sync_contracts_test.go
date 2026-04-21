package sync_contracts

import (
	"testing"
	"time"
)

func TestSyncWindowIsOneDay(t *testing.T) {
	t.Parallel()

	if syncWindow != 24*time.Hour {
		t.Fatalf("syncWindow = %s, want %s", syncWindow, 24*time.Hour)
	}
}
