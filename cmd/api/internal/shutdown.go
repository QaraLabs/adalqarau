package internal

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
)

const serverShutdownTimeout = 5 * time.Second

func ShutdownServers(ctx context.Context, grpcServer *grpc.Server, httpServer *http.Server) {
	cancelApp := make(chan os.Signal, 1)
	signal.Notify(cancelApp, os.Interrupt)
	<-cancelApp

	log.Info().Msg("Shutting down servers...")

	grpcServer.GracefulStop()
	ctxShutdown, cancelShutdown := context.WithTimeout(ctx, serverShutdownTimeout)
	defer cancelShutdown()

	if err := httpServer.Shutdown(ctxShutdown); err != nil {
		log.Error().Err(err).Msg("HTTP server Shutdown:")
	}

	log.Info().Msg("Servers exited properly")
}
