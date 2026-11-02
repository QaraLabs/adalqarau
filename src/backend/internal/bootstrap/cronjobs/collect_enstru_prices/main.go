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
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	enstrupricedata "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
	enstrupricecollector "github.com/QaraLabs/adalqarau/src/backend/internal/service/enstru_price_collector"
)

const minRemainingTime = 10 * time.Minute

// RunCollectEnstruPricesCron registers the catalogue codes of the published
// build that are new and collects their reference prices.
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

	collected := 0
	for _, code := range newEnstruCodes(codes, registered) {
		if !hasEnoughTime(ctx) {
			logger.InfoContext(ctx, "Stopping ENSTRU collection before job timeout", "new_enstru_codes", collected)
			return nil
		}
		// A code stays registered whatever its prices did: a year that cannot
		// be fetched is not retried on later runs.
		if _, err = queries.CreateRefEnstruRegistry(ctx, code.RefEnstruCode); err != nil {
			logger.ErrorContext(ctx, "Error inserting ENSTRU into registry", "enstru", code.RefEnstruCode, logging.WithError(err))
			continue
		}
		if err = collector.CollectForSingleEnstru(ctx, code.RefEnstruCode, code.RefUnitsCode); err != nil {
			logger.ErrorContext(ctx, "Error collecting prices for new ENSTRU",
				"enstru", code.RefEnstruCode, "unit", code.RefUnitsCode, logging.WithError(err))
			continue
		}
		collected++
	}

	logger.InfoContext(ctx, "Cron job completed: syncing ENSTRU registry from the published build",
		"new_enstru_codes", collected)
	return nil
}

// newEnstruCodes returns the codes the registry does not hold yet.
func newEnstruCodes(codes []enstrupricedata.EnstruWithUnit, registered []string) []enstrupricedata.EnstruWithUnit {
	known := make(map[string]struct{}, len(registered))
	for _, code := range registered {
		known[code] = struct{}{}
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
