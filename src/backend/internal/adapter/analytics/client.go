// Package analytics is the outbound adapter to the analytics service, which
// owns ClickHouse. It maps domain models to the analytics contract and back; nothing
// outside this package imports the generated analytics types.
package analytics

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1/analyticsv1connect"
)

// Client holds the analytics service service clients. It is safe for concurrent use.
type Client struct {
	ingest analyticsv1connect.IngestServiceClient
	build  analyticsv1connect.BuildServiceClient
	read   analyticsv1connect.ReadServiceClient
	// pinned is the build every read names; see Pinned.
	pinned pin
}

// NewClient returns a client for the analytics instance at baseURL that
// authenticates every call with token.
//
// The HTTP client has no overall timeout because build steps and exports run
// for minutes; callers bound each call with a context deadline.
func NewClient(baseURL, token string) (*Client, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("new analytics client: invalid URL %q", baseURL)
	}
	if token == "" {
		return nil, fmt.Errorf("new analytics client: auth token is required")
	}

	var transport *http.Transport
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = base.Clone()
	} else {
		transport = &http.Transport{}
	}
	transport.MaxIdleConns = 64
	transport.MaxIdleConnsPerHost = 64
	transport.IdleConnTimeout = 90 * time.Second
	httpClient := &http.Client{Transport: transport}
	auth := connect.WithInterceptors(bearer(token))
	return &Client{
		ingest: analyticsv1connect.NewIngestServiceClient(httpClient, baseURL, auth),
		build:  analyticsv1connect.NewBuildServiceClient(httpClient, baseURL, auth),
		read:   analyticsv1connect.NewReadServiceClient(httpClient, baseURL, auth),
	}, nil
}

// bearer adds the shared token to unary and streaming calls.
type bearer string

func (b bearer) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, request connect.AnyRequest) (connect.AnyResponse, error) {
		request.Header().Set("Authorization", "Bearer "+string(b))
		return next(ctx, request)
	}
}

func (b bearer) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return func(ctx context.Context, spec connect.Spec) connect.StreamingClientConn {
		conn := next(ctx, spec)
		conn.RequestHeader().Set("Authorization", "Bearer "+string(b))
		return conn
	}
}

func (b bearer) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return next
}
