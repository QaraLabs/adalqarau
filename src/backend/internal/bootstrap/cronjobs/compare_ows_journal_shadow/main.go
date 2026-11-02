package compareowsjournalshadow

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/goszakup"
	analyticsbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/analytics"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	shadowrepository "github.com/QaraLabs/adalqarau/src/backend/internal/repository/owsjournalshadow"
	shadowservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/owsjournalshadow"
)

const (
	requestTimeout = 30 * time.Second
	expiryWarning  = 30 * 24 * time.Hour
)

type Queries interface {
	shadowrepository.Queries
}

func Run(ctx context.Context, logger *slog.Logger, cfg *config.Config, queries Queries) error {
	const op = "compare_ows_journal_shadow.Run"
	job := cfg.Cron.Jobs.CompareOwsJournalShadow
	if !job.Enabled {
		return fmt.Errorf("%s: cron job disabled", op)
	}
	location, err := time.LoadLocation(cfg.Cron.Scheduler.Timezone)
	if err != nil {
		return fmt.Errorf("%s: load scheduler timezone: %w", op, err)
	}
	now := time.Now().In(location)
	if err = checkTokenExpiry(ctx, logger, cfg.Api.TokenExpiresAt, now, location); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	client, err := goszakup.NewJournalClient(
		logger,
		cfg.Api.BaseUrl,
		cfg.Api.Token,
		&http.Client{Timeout: requestTimeout},
	)
	if err != nil {
		return fmt.Errorf("%s: create journal client: %w", op, err)
	}
	analyticsClient, err := analyticsbootstrap.Connect(cfg)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	day := now.AddDate(0, 0, -1)
	summary, err := shadowservice.New(client, analyticsClient.FactReads(), shadowrepository.New(queries), location).CompareDay(
		ctx,
		day,
		job.MaxPages,
		job.RetentionDays,
	)
	if err != nil {
		logger.ErrorContext(ctx, "OWS journal shadow comparison failed",
			slog.Int("pages", summary.Pages),
			slog.Int64("events", summary.Events),
			slog.Int("network_retries", summary.NetworkRetries),
			slog.Int("timeout_retries", summary.TimeoutRetries),
			slog.Int("rate_limit_retries", summary.RateLimitRetries),
			slog.Int("server_retries", summary.ServerRetries),
			slog.Int("decode_retries", summary.DecodeRetries),
			logging.WithError(err),
		)
		return fmt.Errorf("%s: %w", op, err)
	}
	logger.InfoContext(ctx, "OWS journal shadow comparison completed",
		slog.String("observed_date", summary.ObservedDate.Format(time.DateOnly)),
		slog.Int("pages", summary.Pages),
		slog.Int64("events", summary.Events),
		slog.Int64("contract_events", summary.ContractEvents),
		slog.Int64("invalid_contract_events", summary.InvalidContractEvents),
		slog.Int64("updated_contracts", summary.UpdatedContracts),
		slog.Int64("deleted_contracts", summary.DeletedContracts),
		slog.Int64("current_contracts", summary.CurrentContracts),
		slog.Int64("stale_contracts", summary.StaleContracts),
		slog.Int64("missing_contracts", summary.MissingContracts),
		slog.Int64("unreconciled_deletions", summary.UnreconciledDeletions),
		slog.Int("network_retries", summary.NetworkRetries),
		slog.Int("timeout_retries", summary.TimeoutRetries),
		slog.Int("rate_limit_retries", summary.RateLimitRetries),
		slog.Int("server_retries", summary.ServerRetries),
		slog.Int("decode_retries", summary.DecodeRetries),
	)
	return nil
}

func checkTokenExpiry(ctx context.Context, logger *slog.Logger, value string, now time.Time, location *time.Location) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	expiresAt, err := time.Parse(time.RFC3339, value)
	if err != nil {
		if date, dateErr := time.ParseInLocation(time.DateOnly, value, location); dateErr == nil {
			expiresAt = date.Add(24*time.Hour - time.Nanosecond)
		} else {
			return fmt.Errorf("invalid OWS token expiry %q: use YYYY-MM-DD or RFC3339", value)
		}
	}
	remaining := expiresAt.Sub(now)
	if remaining <= 0 {
		return fmt.Errorf("OWS token expired at %s", expiresAt.Format(time.RFC3339))
	}
	if remaining <= expiryWarning {
		logger.WarnContext(ctx, "OWS token expires soon",
			slog.String("expires_at", expiresAt.Format(time.RFC3339)),
			slog.Int("days_remaining", int(remaining.Hours()/24)),
		)
	}
	return nil
}
