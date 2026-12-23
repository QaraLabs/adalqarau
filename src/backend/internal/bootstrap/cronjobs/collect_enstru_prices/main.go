package collectenstruprices

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/goszakup"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/analytics"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	enstrupricedata "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
	enstrupricecollector "github.com/QaraLabs/adalqarau/src/backend/internal/service/enstru_price_collector"
)

const minRemainingTime = 10 * time.Minute

// RunCollectEnstruPricesCron registers the catalogue codes of the published
// build that are new and collects their reference prices, then refreshes the
// prices of the codes registered before in the time that is left.
func RunCollectEnstruPricesCron(
	ctx context.Context,
	logger *slog.Logger,
	cfg *config.Config,
	queries Queries,
) error {
	if !cfg.Cron.Jobs.CollectEnstruPrices.Enabled {
		return errors.New("cron job disabled: collecting ENSTRU prices")
	}

	logger.InfoContext(ctx, "Cron job started: syncing ENSTRU registry from the published build")

	analyticsClient, err := analytics.Connect(cfg)
	if err != nil {
		return fmt.Errorf("connect to analytics: %w", err)
	}
	collector := enstrupricecollector.NewService(logger, analyticsClient, goszakup.NewClient(logger), queries)

	codes, err := analyticsClient.EnstruCodes(ctx)
	if errors.Is(err, apperror.ErrAnalyticsNotBuilt) {
		// The codes come from a build, so there is nothing to collect yet. The
		// first run after the first build collects them.
		logger.WarnContext(ctx, "ENSTRU registry sync skipped: analytics has no published build yet")
		return nil
	}
	if err != nil {
		return fmt.Errorf("list codes: %w", err)
	}
	registered, err := queries.ListRefEnstruCodes(ctx)
	if err != nil {
		return fmt.Errorf("list registry: %w", err)
	}

	collectNew(ctx, logger, queries, collector, newEnstruCodes(codes, registered))
	refreshRegistered(ctx, logger, queries, collector, codes, registered)
	return nil
}

// priceCollector collects the reference prices of one code and unit.
type priceCollector interface {
	CollectForSingleEnstru(ctx context.Context, enstruCode, unitCode string) error
	Refresh(ctx context.Context, enstruCode, unitCode string, collectedAt time.Time) error
}

func collectNew(
	ctx context.Context,
	logger *slog.Logger,
	queries Queries,
	collector priceCollector,
	codes []enstrupricedata.EnstruWithUnit,
) {
	collected := 0
	for _, code := range codes {
		if !hasEnoughTime(ctx) {
			break
		}
		// A code stays registered whatever its prices did: an ended year that
		// cannot be fetched is not retried on later runs.
		if err := queries.CreateRefEnstruRegistry(ctx, code.RefEnstruCode); err != nil {
			logger.ErrorContext(ctx, "Error inserting ENSTRU into registry", "enstru", code.RefEnstruCode, logging.WithError(err))
			continue
		}
		if err := collector.CollectForSingleEnstru(ctx, code.RefEnstruCode, code.RefUnitsCode); err != nil {
			logger.ErrorContext(ctx, "Error collecting prices for new ENSTRU",
				"enstru", code.RefEnstruCode, "unit", code.RefUnitsCode, logging.WithError(err))
			continue
		}
		collected++
	}
	logger.InfoContext(ctx, "Collected the prices of new ENSTRU codes", "new", len(codes), "collected", collected)
}

// refreshRegistered collects again the current year of the codes registered
// before, in the order of the registry: collected or attempted longest ago first.
// The codes that one run has no time for are the first ones of the next run.
func refreshRegistered(
	ctx context.Context,
	logger *slog.Logger,
	queries Queries,
	collector priceCollector,
	codes []enstrupricedata.EnstruWithUnit,
	registered []db.ListRefEnstruCodesRow,
) {
	units := make(map[string]string, len(codes))
	for _, code := range codes {
		units[code.RefEnstruCode] = code.RefUnitsCode
	}
	refreshed := 0
	for _, code := range registered {
		// The published build has no purchase of the code, so nothing shows
		// its price.
		unit, used := units[code.RefEnstruCode]
		if !used {
			continue
		}
		if !hasEnoughTime(ctx) {
			break
		}
		// Recorded before the prices are requested, so that a code that fails or
		// uses up the time of a run still goes behind the others in the next one.
		if err := queries.MarkRefEnstruAttempted(ctx, code.RefEnstruCode); err != nil {
			logger.ErrorContext(ctx, "Error marking ENSTRU as attempted", "enstru", code.RefEnstruCode, logging.WithError(err))
			continue
		}
		// A code that failed keeps the date of its last collection, so its next
		// refresh covers every year since.
		if err := collector.Refresh(ctx, code.RefEnstruCode, unit, code.CollectedAt.Time); err != nil {
			logger.ErrorContext(ctx, "Error refreshing prices of ENSTRU",
				"enstru", code.RefEnstruCode, "unit", unit, logging.WithError(err))
			continue
		}
		if err := queries.MarkRefEnstruCollected(ctx, code.RefEnstruCode); err != nil {
			logger.ErrorContext(ctx, "Error marking ENSTRU as collected", "enstru", code.RefEnstruCode, logging.WithError(err))
			continue
		}
		refreshed++
	}
	logger.InfoContext(ctx, "Refreshed the prices of registered ENSTRU codes",
		"registered", len(registered), "refreshed", refreshed)
}

// newEnstruCodes returns the codes the registry does not hold yet.
func newEnstruCodes(
	codes []enstrupricedata.EnstruWithUnit,
	registered []db.ListRefEnstruCodesRow,
) []enstrupricedata.EnstruWithUnit {
	known := make(map[string]struct{}, len(registered))
	for _, code := range registered {
		known[code.RefEnstruCode] = struct{}{}
	}
	result := make([]enstrupricedata.EnstruWithUnit, 0)
	for _, code := range codes {
		if _, ok := known[code.RefEnstruCode]; !ok {
			result = append(result, code)
		}
	}
	return result
}

func hasEnoughTime(ctx context.Context) bool {
	deadline, ok := ctx.Deadline()
	if !ok {
		return true
	}

	return time.Until(deadline) > minRemainingTime
}
