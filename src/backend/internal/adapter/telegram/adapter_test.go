package telegram

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestAdapterDoesNotCallTelegramForE2EContext(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	adapter := New("token-must-not-be-used", 42)
	adapter.client = &http.Client{
		Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			calls.Add(1)
			return nil, context.Canceled
		}),
	}
	ctx := context_info.SetE2EProvenance(
		t.Context(),
		123,
		"5d1c2c86-8529-44f7-8213-209059756f84",
	)

	require.NoError(t, adapter.SendMessage(ctx, "message", nil))
	require.NoError(t, adapter.SendMessageWithFormat(ctx, "message", nil, "Markdown"))
	require.Zero(t, calls.Load())
}
