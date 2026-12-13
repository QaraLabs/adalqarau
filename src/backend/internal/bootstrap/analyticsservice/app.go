// Package analyticsservice composes the analytics process, the data service that owns
// ClickHouse: one path used by the binary and by tests alike.
package analyticsservice

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"connectrpc.com/grpchealth"
	"connectrpc.com/grpcreflect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/build"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/ingest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modules"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/query"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/rpc"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1/analyticsv1connect"
)

// maxRequestBytes bounds one request. An ingest call carries up to 5000
// contract snapshots with their plans.
const maxRequestBytes = 128 << 20

// Run starts the analytics service on cfg.ListenAddr and blocks until ctx is cancelled or the
// server fails. It applies schema migrations before accepting requests.
func Run(ctx context.Context, cfg Config, logger *slog.Logger) error {
	listener, err := new(net.ListenConfig).Listen(ctx, "tcp", cfg.ListenAddr)
	if err != nil {
		return fmt.Errorf("run analytics: listen: %w", err)
	}
	return Serve(ctx, cfg, logger, listener)
}

// Serve is Run on an existing listener, which lets tests bind port 0.
func Serve(ctx context.Context, cfg Config, logger *slog.Logger, listener net.Listener) error {
	db, err := chdb.Open(ctx, chdb.Options{
		Addr:     cfg.ClickHouseAddr,
		Username: cfg.ClickHouseUser,
		Password: cfg.ClickHousePassword,
		Database: cfg.ClickHouseDatabase,
	})
	if err != nil {
		_ = listener.Close()
		return fmt.Errorf("run analytics: %w", err)
	}
	// The database closes last: handlers use it until the server has drained.
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			logger.Error("close clickhouse", slog.String("error", closeErr.Error()))
		}
	}()

	if err = db.Migrate(ctx); err != nil {
		_ = listener.Close()
		return fmt.Errorf("run analytics: %w", err)
	}

	handler, err := newHandler(db, cfg, logger)
	if err != nil {
		_ = listener.Close()
		return fmt.Errorf("run analytics: %w", err)
	}

	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	// gRPC clients on the internal network speak HTTP/2 without TLS.
	protocols.SetUnencryptedHTTP2(true)
	server := &http.Server{
		Handler:           handler,
		Protocols:         protocols,
		ReadHeaderTimeout: 10 * time.Second,
		// No read or write timeout: build steps and exports legitimately run
		// for minutes. Callers bound them with deadlines.
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	logger.Info("analytics listening", slog.String("addr", listener.Addr().String()))

	select {
	case err = <-serveErr:
		return fmt.Errorf("run analytics: serve: %w", err)
	case <-ctx.Done():
	}

	logger.Info("analytics shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.ShutdownTimeout)
	defer cancel()
	if err = server.Shutdown(shutdownCtx); err != nil {
		// Requests still running after the grace period are cut off; their
		// build steps are idempotent and the caller retries them.
		_ = server.Close()
		return fmt.Errorf("run analytics: shutdown: %w", err)
	}
	if err = <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("run analytics: serve: %w", err)
	}
	return nil
}

func newHandler(db *chdb.DB, cfg Config, logger *slog.Logger) (http.Handler, error) {
	all := modules.All()
	if err := modules.Validate(all); err != nil {
		return nil, err
	}
	manager, err := build.NewManager(db, build.Options{
		Steps:        rpc.Steps(db, all),
		Retention:    cfg.BuildRetention,
		OpenBuildTTL: cfg.OpenBuildTTL,
		Logger:       logger,
	})
	if err != nil {
		return nil, err
	}

	options := []connect.HandlerOption{
		connect.WithInterceptors(rpc.NewAuthInterceptor(cfg.AuthToken)),
		connect.WithReadMaxBytes(maxRequestBytes),
		connect.WithCompressMinBytes(4096),
	}

	mux := http.NewServeMux()
	mux.Handle(analyticsv1connect.NewIngestServiceHandler(
		rpc.NewIngestHandler(ingest.NewStore(db), logger), options...))
	mux.Handle(analyticsv1connect.NewBuildServiceHandler(
		rpc.NewBuildHandler(db, manager, all, logger), options...))
	mux.Handle(analyticsv1connect.NewReadServiceHandler(
		rpc.NewReadHandler(query.NewReader(db), manager, all, logger), options...))

	services := []string{
		analyticsv1connect.IngestServiceName,
		analyticsv1connect.BuildServiceName,
		analyticsv1connect.ReadServiceName,
	}
	// Health is unauthenticated so the orchestrator can probe it; it reports
	// serving only while ClickHouse answers.
	mux.Handle(grpchealth.NewHandler(healthChecker{db: db}))
	reflector := grpcreflect.NewStaticReflector(services...)
	mux.Handle(grpcreflect.NewHandlerV1(reflector, options...))
	mux.Handle(grpcreflect.NewHandlerV1Alpha(reflector, options...))
	return mux, nil
}

type healthChecker struct {
	db *chdb.DB
}

func (h healthChecker) Check(ctx context.Context, _ *grpchealth.CheckRequest) (*grpchealth.CheckResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := h.db.Ping(ctx); err != nil {
		return &grpchealth.CheckResponse{Status: grpchealth.StatusNotServing}, nil
	}
	return &grpchealth.CheckResponse{Status: grpchealth.StatusServing}, nil
}
