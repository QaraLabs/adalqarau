package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	processunloadrequests "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_unload_requests"
	"github.com/QaraLabs/adalqarau/src/backend/config"
	unloadexcelrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/unload_excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

const unloadListenerRetryDelay = 5 * time.Second

type unloadRequestListener struct {
	repo    *unloadexcelrepo.Repository
	service *unload_excel.Service
	pool    *database.Pool
}

func startUnloadRequestListener(
	ctx context.Context,
	cfg *config.Config,
	pool *database.Pool,
) error {
	if !cfg.Cron.Jobs.ProcessUnloadRequests.Enabled {
		logger.Info(ctx, "Background unload processing disabled")
		return nil
	}

	service, err := processunloadrequests.NewUnloadExcelService(ctx, cfg, pool)
	if err != nil {
		return fmt.Errorf("create unload service: %w", err)
	}

	listener := &unloadRequestListener{
		repo:    unloadexcelrepo.NewUnloadExcelRepository(pool),
		service: service,
		pool:    pool,
	}

	go listener.run(ctx)
	return nil
}

func (l *unloadRequestListener) run(ctx context.Context) {
	logger.Info(ctx, "Starting background unload processor")

	for ctx.Err() == nil {
		if err := l.listen(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}
			logger.Error(ctx, "Background unload listener failed", logger.WithError(err))
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(unloadListenerRetryDelay):
		}
	}
}

func (l *unloadRequestListener) listen(ctx context.Context) error {
	conn, err := l.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire listener connection: %w", err)
	}
	defer conn.Release()

	if _, err = conn.Exec(ctx, "LISTEN "+unloadexcelrepo.UnloadCreatedNotifyChannel); err != nil {
		return fmt.Errorf("listen unload notifications: %w", err)
	}

	if err = l.drain(ctx); err != nil {
		return err
	}

	for ctx.Err() == nil {
		waitCtx, cancel := context.WithTimeout(ctx, time.Minute)
		_, err = conn.Conn().WaitForNotification(waitCtx)
		cancel()

		if err != nil && !errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return fmt.Errorf("wait for unload notification: %w", err)
		}

		if err = l.drain(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (l *unloadRequestListener) drain(ctx context.Context) error {
	for ctx.Err() == nil {
		unload, err := l.repo.ClaimNextUnloadRequest(ctx)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return fmt.Errorf("claim next unload request: %w", err)
		}

		if err = l.service.ProcessSingleUnloadRequestByID(ctx, unload.ID); err != nil {
			logger.Error(ctx, "Background unload processing failed", logger.WithError(err), logger.WithInt64("unload_id", unload.ID))
			continue
		}
	}

	return ctx.Err()
}
