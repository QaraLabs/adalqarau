package collectenstruprices

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/goszakup"
	analyticsbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/analytics"
	enstru_price_data "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
	enstru_price_collector "github.com/QaraLabs/adalqarau/src/backend/internal/service/enstru_price_collector"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const minRemainingTime = 10 * time.Minute

// RunCollectEnstruPricesCron registers the catalogue codes of the published
// build that are new and collects their reference prices.
func RunCollectEnstruPricesCron(
	ctx context.Context,
	cfg *config.Config,
	queries Queries,
) error {
	const op = "collect_enstru_prices.RunCollectEnstruPricesCron"

	if !cfg.Cron.Jobs.CollectEnstruPrices.Enabled {
		return fmt.Errorf("%s: cron job disabled: collecting ENSTRU prices", op)
	}

	logger.Info(ctx, "Cron job started: syncing ENSTRU registry from the published build", "op", op)

	analyticsClient, err := analyticsbootstrap.Connect(cfg)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	collector := enstru_price_collector.NewService(analyticsClient, goszakup.NewClient(), queries)

	codes, err := analyticsClient.EnstruCodes(ctx)
	if err != nil {
		return fmt.Errorf("%s: list codes: %w", op, err)
	}
	registered, err := queries.ListRefEnstruCodes(ctx)
	if err != nil {
		return fmt.Errorf("%s: list registry: %w", op, err)
	}

	collected := 0
	for _, code := range newEnstruCodes(codes, registered) {
		if !hasEnoughTime(ctx) {
			logger.Info(ctx, "Stopping ENSTRU collection before job timeout", "op", op, "new_enstru_codes", collected)
			return nil
		}
		// A code stays registered whatever its prices did: a year that cannot
		// be fetched is not retried on later runs.
		if _, err = queries.CreateRefEnstruRegistry(ctx, code.RefEnstruCode); err != nil {
			logger.Error(ctx, "Error inserting ENSTRU into registry", "enstru", code.RefEnstruCode, logger.WithError(err))
			continue
		}
		if err = collector.CollectForSingleEnstru(ctx, code.RefEnstruCode, code.RefUnitsCode); err != nil {
			logger.Error(ctx, "Error collecting prices for new ENSTRU",
				"enstru", code.RefEnstruCode, "unit", code.RefUnitsCode, logger.WithError(err))
			continue
		}
		collected++
	}

	logger.Info(ctx, "Cron job completed: syncing ENSTRU registry from the published build",
		"op", op, "new_enstru_codes", collected)
	return nil
}

// newEnstruCodes returns the codes the registry does not hold yet.
func newEnstruCodes(codes []enstru_price_data.EnstruWithUnit, registered []string) []enstru_price_data.EnstruWithUnit {
	known := make(map[string]struct{}, len(registered))
	for _, code := range registered {
		known[code] = struct{}{}
	}
	result := make([]enstru_price_data.EnstruWithUnit, 0)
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
