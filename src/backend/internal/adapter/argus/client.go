// Package argus is the outbound adapter to Argus, the data service that owns
// ClickHouse. It maps domain models to the Argus contract and back; nothing
// outside this package imports the generated Argus types.
package argus

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1/argusv1connect"
)

// Client holds the Argus service clients. It is safe for concurrent use.
type Client struct {
	ingest argusv1connect.IngestServiceClient
	build  argusv1connect.BuildServiceClient
	read   argusv1connect.ReadServiceClient
	// pinned is the build every read names; see Pinned.
	pinned pin
}

// NewClient returns a client for the Argus instance at baseURL that
// authenticates every call with token.
//
// The HTTP client has no overall timeout because build steps and exports run
// for minutes; callers bound each call with a context deadline.
func NewClient(baseURL, token string) (*Client, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("new argus client: invalid URL %q", baseURL)
	}
	if token == "" {
		return nil, fmt.Errorf("new argus client: auth token is required")
	}

	httpClient := &http.Client{}
	auth := connect.WithInterceptors(bearer(token))
	return &Client{
		ingest: argusv1connect.NewIngestServiceClient(httpClient, baseURL, auth),
		build:  argusv1connect.NewBuildServiceClient(httpClient, baseURL, auth),
		read:   argusv1connect.NewReadServiceClient(httpClient, baseURL, auth),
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
