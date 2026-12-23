package collectenstruprices

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	enstrupricedata "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
)

// fakeRegistry records which codes were marked as collected.
type fakeRegistry struct {
	Queries

	marked []string
}

func (r *fakeRegistry) MarkRefEnstruCollected(_ context.Context, code string) error {
	r.marked = append(r.marked, code)
	return nil
}

// fakeCollector records what it was asked to refresh, and fails for one code.
type fakeCollector struct {
	priceCollector

	refreshed []string
	failing   string
}

func (c *fakeCollector) Refresh(_ context.Context, code, unit string, collectedAt time.Time) error {
	c.refreshed = append(c.refreshed, fmt.Sprintf("%s/%s/%d", code, unit, collectedAt.Year()))
	if code == c.failing {
		return errors.New("portal unavailable")
	}
	return nil
}

func registeredIn(year int, code string) db.ListRefEnstruCodesRow {
	return db.ListRefEnstruCodesRow{
		RefEnstruCode: code,
		CollectedAt:   pgtype.Timestamptz{Time: time.Date(year, time.June, 1, 0, 0, 0, 0, time.UTC), Valid: true},
	}
}

func TestRegisteredCodesAreRefreshedInTheOrderOfTheRegistry(t *testing.T) {
	t.Parallel()

	registry := &fakeRegistry{}
	collector := &fakeCollector{failing: "B"}
	refreshRegistered(t.Context(), slog.New(slog.DiscardHandler), registry, collector,
		[]enstrupricedata.EnstruWithUnit{
			{RefEnstruCode: "A", RefUnitsCode: "796"},
			{RefEnstruCode: "B", RefUnitsCode: "166"},
			{RefEnstruCode: "C", RefUnitsCode: "112"},
		},
		[]db.ListRefEnstruCodesRow{
			registeredIn(2024, "C"), registeredIn(2024, "UNUSED"), registeredIn(2025, "B"), registeredIn(2026, "A"),
		})

	if got, want := fmt.Sprint(collector.refreshed), "[C/112/2024 B/166/2025 A/796/2026]"; got != want {
		t.Errorf("refreshed %s, want %s", got, want)
	}
	// The code that failed keeps its date and comes first in the next run.
	if got, want := fmt.Sprint(registry.marked), "[C A]"; got != want {
		t.Errorf("marked %s, want %s", got, want)
	}
}

func TestRefreshStopsBeforeTheJobTimesOut(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), minRemainingTime/2)
	defer cancel()
	registry, collector := &fakeRegistry{}, &fakeCollector{}
	refreshRegistered(ctx, slog.New(slog.DiscardHandler), registry, collector,
		[]enstrupricedata.EnstruWithUnit{{RefEnstruCode: "A", RefUnitsCode: "796"}},
		[]db.ListRefEnstruCodesRow{registeredIn(2025, "A")})

	if len(collector.refreshed) != 0 {
		t.Errorf("refreshed %v without time left", collector.refreshed)
	}
}
