package api

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"
)

// recordingCloser records the shutdown step that closes connections.
type recordingCloser struct {
	record func(string)
}

func (c recordingCloser) Close() { c.record("connections closed") }

func TestShutdownConnectServerDrainsRequestsBeforeClosingConnections(t *testing.T) {
	var mu sync.Mutex
	var order []string
	record := func(step string) {
		mu.Lock()
		defer mu.Unlock()
		order = append(order, step)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	server := &http.Server{
		ReadHeaderTimeout: time.Second,
		Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			close(started)
			<-release
			record("request drained")
		}),
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	serveErrors := make(chan error, 1)
	go func() { serveErrors <- server.Serve(listener) }()

	client := &http.Client{Timeout: 10 * time.Second}
	requestDone := make(chan error, 1)
	go func() {
		req, reqErr := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+listener.Addr().String(), nil)
		if reqErr != nil {
			requestDone <- reqErr
			return
		}
		resp, reqErr := client.Do(req)
		if reqErr == nil {
			_ = resp.Body.Close()
		}
		requestDone <- reqErr
	}()
	<-started

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	// Hold the request past the fixed delay so only the drain can wait for it.
	time.AfterFunc(gracefulShutdownDelay+200*time.Millisecond, func() { close(release) })

	if err = ShutdownConnectServer(ctx, slog.New(slog.DiscardHandler), server, make(chan error), recordingCloser{record}); err != nil {
		t.Fatalf("ShutdownConnectServer() error = %v", err)
	}
	if err = <-requestDone; err != nil {
		t.Fatalf("in-flight request failed: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	want := []string{"request drained", "connections closed"}
	if len(order) != len(want) || order[0] != want[0] || order[1] != want[1] {
		t.Fatalf("shutdown order = %v, want %v", order, want)
	}
}

func TestShutdownConnectServerPropagatesServeError(t *testing.T) {
	serveErrors := make(chan error, 1)
	want := errors.New("serve failed")
	serveErrors <- want

	closed := false
	err := ShutdownConnectServer(
		context.Background(),
		slog.New(slog.DiscardHandler),
		&http.Server{},
		serveErrors,
		recordingCloser{func(string) { closed = true }},
	)
	if !errors.Is(err, want) {
		t.Fatalf("ShutdownConnectServer() error = %v, want %v", err, want)
	}
	if !closed {
		t.Fatal("connections were not closed after the server failed")
	}
}

func TestShutdownConnectServerUsesBoundedContext(t *testing.T) {
	serveErrors := make(chan error, 1)
	serveErrors <- http.ErrServerClosed
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_ = ShutdownConnectServer(ctx, slog.New(slog.DiscardHandler), &http.Server{}, serveErrors, recordingCloser{func(string) {}})
}
