package internal

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestGracefulShutdownManagerRunsHooksInReverseOrder(t *testing.T) {
	manager := NewGracefulShutdownManager()
	var order []string
	manager.AddShutdownFunction(func(context.Context) error {
		order = append(order, "database")
		return nil
	})
	manager.AddShutdownFunction(func(context.Context) error {
		order = append(order, "cancel")
		return nil
	})
	manager.AddShutdownFunction(func(context.Context) error {
		order = append(order, "http")
		return nil
	})

	manager.Shutdown(context.Background())
	want := []string{"http", "cancel", "database"}
	if len(order) != len(want) {
		t.Fatalf("shutdown order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("shutdown order = %v, want %v", order, want)
		}
	}
}

func TestShutdownConnectServerPropagatesServeError(t *testing.T) {
	serveErrors := make(chan error, 1)
	want := errors.New("serve failed")
	serveErrors <- want

	err := ShutdownConnectServer(context.Background(), &http.Server{}, serveErrors, nil)
	if !errors.Is(err, want) {
		t.Fatalf("ShutdownConnectServer() error = %v, want %v", err, want)
	}
}

func TestShutdownConnectServerUsesBoundedContext(t *testing.T) {
	serveErrors := make(chan error, 1)
	serveErrors <- http.ErrServerClosed
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_ = ShutdownConnectServer(ctx, &http.Server{}, serveErrors, nil)
}
