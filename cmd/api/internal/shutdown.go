package internal

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"google.golang.org/grpc"
)

const serverShutdownTimeout = 5 * time.Second

func ShutdownServers(ctx context.Context, grpcServer *grpc.Server, httpServer *http.Server) {
	cancelApp := make(chan os.Signal, 1)
	signal.Notify(cancelApp, os.Interrupt)
	<-cancelApp

	logger.Info(ctx, "Shutting down servers...")

	grpcServer.GracefulStop()
	ctxShutdown, cancelShutdown := context.WithTimeout(ctx, serverShutdownTimeout)
	defer cancelShutdown()

	if err := httpServer.Shutdown(ctxShutdown); err != nil {
		logger.Error(ctx, "HTTP server Shutdown:", logger.WithError(err))
	}

	logger.Info(ctx, "Servers exited properly")
}
