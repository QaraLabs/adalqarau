package goszakup

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/syncing"
)

func TestFetchRNUPageKeepsOnlyVerifiedOrganizationBIN(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"Rnu":[
			{"id":1,"supplierBiin":"123456789012","supplier":{"bin":"123456789012","typeSupplier":1},"details":[{"id":"1-1","refReasonId":7}]},
			{"id":2,"supplierBiin":"999999999999","supplier":{"bin":"","typeSupplier":2},"details":[{"id":"2-1"}]}
		]}}`))
	}))
	t.Cleanup(server.Close)

	entries, next, more, err := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client()).FetchRNUPage(t.Context(), 0, 200)

	require.NoError(t, err)
	require.False(t, more)
	require.Equal(t, int64(2), next)
	require.Len(t, entries, 1)
	require.Equal(t, "123456789012", entries[0].SupplierBIN)
	require.Equal(t, int64(7), entries[0].ReasonID)
}

func TestFetchRNUPageCursor(t *testing.T) {
	for _, tc := range []struct {
		name      string
		next      int64
		wantError bool
	}{
		{name: "descending", next: 17053},
		{name: "repeated", next: 17253, wantError: true},
		{name: "invalid", next: 0, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = fmt.Fprintf(w, `{"data":{"Rnu":[{"id":%d}]}}`, tc.next)
			}))
			t.Cleanup(server.Close)
			entries, next, more, err := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client()).FetchRNUPage(t.Context(), 17253, 1)
			if tc.wantError {
				require.ErrorContains(t, err, "cursor did not advance")
				return
			}
			require.NoError(t, err)
			require.Empty(t, entries)
			require.Equal(t, tc.next, next)
			require.True(t, more, "a page filtered for privacy must still advance")
		})
	}
}

func TestFetchRNUPageRejectsMissingCollection(t *testing.T) {
	for _, body := range []string{
		`{"data":{}}`,
		`{"data":{"Rnu":null}}`,
		`{"data":{"Rnu":null},"extensions":{"pageInfo":{"hasNextPage":true}}}`,
	} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(body))
			}))
			t.Cleanup(server.Close)

			_, _, _, err := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client()).FetchRNUPage(t.Context(), 17253, 200)

			require.ErrorContains(t, err, "missing Rnu collection")
			require.True(t, syncing.IsProcurementRetryable(err))
		})
	}
}

func TestFetchRNUPageTreatsConfirmedNullCollectionAsEnd(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"Rnu":null},"extensions":{"pageInfo":{"hasNextPage":false}}}`))
	}))
	t.Cleanup(server.Close)

	entries, _, more, err := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client()).FetchRNUPage(t.Context(), 17253, 200)

	require.NoError(t, err)
	require.Empty(t, entries)
	require.False(t, more)
}
