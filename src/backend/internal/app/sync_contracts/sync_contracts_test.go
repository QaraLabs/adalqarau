package sync_contracts

import (
	"testing"
	"time"
)

func TestYearSyncerGetSyncFrom(t *testing.T) {
	t.Parallel()

	syncer := &yearSyncer{
		yearStart: time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	lastSyncTime := time.Date(2019, 2, 1, 0, 0, 0, 0, time.UTC)
	want := time.Date(2019, 1, 29, 0, 0, 0, 0, time.UTC)

	if got := syncer.getSyncFrom(lastSyncTime); !got.Equal(want) {
		t.Fatalf("getSyncFrom() = %s, want %s", got, want)
	}
}

func TestYearSyncerGetSyncUntilCapsWindowToOneMonth(t *testing.T) {
	t.Parallel()

	syncer := &yearSyncer{}
	lastSyncTime := time.Date(2019, 2, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	want := time.Date(2019, 3, 1, 0, 0, 0, 0, time.UTC)

	if got := syncer.getSyncUntil(lastSyncTime, endDate); !got.Equal(want) {
		t.Fatalf("getSyncUntil() = %s, want %s", got, want)
	}
}

func TestYearSyncerGetSyncUntilUsesYearEndForLastChunk(t *testing.T) {
	t.Parallel()

	syncer := &yearSyncer{}
	lastSyncTime := time.Date(2019, 12, 20, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	if got := syncer.getSyncUntil(lastSyncTime, endDate); !got.Equal(endDate) {
		t.Fatalf("getSyncUntil() = %s, want %s", got, endDate)
	}
}
