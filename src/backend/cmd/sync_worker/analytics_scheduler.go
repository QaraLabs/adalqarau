package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	serviceconfigmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	analyticsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/analytics"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

type analyticsRealtimeProcessor struct {
	analyticsService *analyticsservice.Service
	configService    *serviceconfigsvc.Service
	queries          *db.Queries
	triggerCh        chan struct{}
	doneCh           chan struct{}
	once             sync.Once
}

func newAnalyticsRealtimeProcessor(
	analyticsService *analyticsservice.Service,
	configService *serviceconfigsvc.Service,
	queries *db.Queries,
) *analyticsRealtimeProcessor {
	return &analyticsRealtimeProcessor{
		analyticsService: analyticsService,
		configService:    configService,
		queries:          queries,
		triggerCh:        make(chan struct{}, 1),
		doneCh:           make(chan struct{}),
	}
}

func (p *analyticsRealtimeProcessor) Start(ctx context.Context) {
	if p == nil || p.analyticsService == nil || p.configService == nil {
		logger.Error(ctx, "Cannot start analytics processor: missing dependencies")
		return
	}

	p.once.Do(func() {
		go p.run(ctx)
	})

	hasData, err := p.analyticsService.HasData(ctx)
	if err != nil {
		logger.Error(ctx, "Failed to check analytics data presence", logger.WithError(err))
		return
	}

	if !hasData {
		p.Trigger()
	}
}

func (p *analyticsRealtimeProcessor) Trigger() {
	if p == nil {
		return
	}

	select {
	case p.triggerCh <- struct{}{}:
	default:
	}
}

func (p *analyticsRealtimeProcessor) Wait(ctx context.Context) error {
	if p == nil {
		return nil
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-p.doneCh:
		return nil
	}
}

func (p *analyticsRealtimeProcessor) run(ctx context.Context) {
	defer close(p.doneCh)

	for {
		select {
		case <-ctx.Done():
			return
		case <-p.triggerCh:
			for {
				if err := p.refreshOnce(ctx); err != nil {
					logger.Error(ctx, "Analytics refresh failed", logger.WithError(err))
				}

				select {
				case <-ctx.Done():
					return
				case <-p.triggerCh:
				default:
					return
				}
			}
		}
	}
}

func (p *analyticsRealtimeProcessor) refreshOnce(ctx context.Context) error {
	if p == nil || p.analyticsService == nil || p.configService == nil {
		return fmt.Errorf("cannot refresh analytics: missing dependencies")
	}

	start := time.Now().UTC()
	logger.Info(ctx, "Refreshing analytics aggregates")

	businessCfg, err := p.configService.GetBusinessConfig(ctx)
	if err != nil {
		logger.Warn(
			ctx,
			"Failed to load business config, using defaults",
			logger.WithError(err),
		)
		businessCfg = serviceconfigmodel.DefaultBusinessConfig()
	}
	if !businessCfg.ContractSyncAnalyticsRefreshEnabled {
		logger.Info(ctx, "Analytics refresh skipped: disabled by service config")
		return nil
	}

	if p.queries != nil {
		hasActiveBackfill, checkErr := p.queries.HasActiveContractBackfill(ctx)
		if checkErr != nil {
			return fmt.Errorf("check active contract backfill: %w", checkErr)
		}
		if hasActiveBackfill {
			logger.Info(ctx, "Analytics refresh deferred: contract backfill is running")
			return nil
		}
	}

	if refreshErr := p.analyticsService.RefreshAll(ctx, businessCfg); refreshErr != nil {
		return fmt.Errorf("refresh analytics aggregates: %w", refreshErr)
	}

	logger.Info(
		ctx,
		"Analytics aggregates refreshed",
		"duration_ms",
		time.Since(start).Milliseconds(),
	)

	return nil
}
