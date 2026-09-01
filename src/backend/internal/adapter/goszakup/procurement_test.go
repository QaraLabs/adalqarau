package goszakup

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcurementClientFetchContractsBuildsAuthenticatedGraphQLRequest(t *testing.T) {
	t.Parallel()

	var request struct {
		Query     string
		Variables map[string]any
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v3/graphql", r.URL.Path)
		assert.Equal(t, "Bearer secret-token", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		_, _ = w.Write([]byte(`{"data":{"Contract":[{"id":17,"trdBuyId":91}]}}`))
	}))
	t.Cleanup(server.Close)

	httpClient := server.Client()
	httpClient.Timeout = time.Second
	client := NewProcurementClient(server.URL+"/", "secret-token", httpClient)
	contracts, err := client.FetchContracts(t.Context(), contractservice.ProcurementFilter{
		Limit:          25,
		After:          10,
		LastUpdateDate: []string{"2026-01-01", "2026-01-02"},
	})

	require.NoError(t, err)
	require.Len(t, contracts, 1)
	assert.Equal(t, int64(17), contracts[0].ID)
	assert.Contains(t, request.Query, "query Contract")
	assert.Equal(t, float64(25), request.Variables["limit"])
	assert.Equal(t, float64(10), request.Variables["after"])
}

func TestProcurementClientFetchTenderParticipantsSetsTenderID(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"TrdApp":[{"id":7,"supplierBinIin":"123"}]}}`))
	}))
	t.Cleanup(server.Close)

	client := NewProcurementClient(server.URL, "token", server.Client())
	participants, err := client.FetchTenderParticipants(t.Context(), 42, 200)

	require.NoError(t, err)
	require.Len(t, participants, 1)
	assert.Equal(t, int64(42), participants[0].TrdBuyID)
}

func TestProcurementClientFetchArchivalContractsDecodesObContract(t *testing.T) {
	t.Parallel()

	var request struct {
		Query string
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		_, _ = w.Write([]byte(`{"data":{"ObContract":[{"id":23,"finYear":2019}]}}`))
	}))
	t.Cleanup(server.Close)

	client := NewProcurementClient(server.URL, "token", server.Client())
	contracts, err := client.FetchArchivalContracts(
		t.Context(),
		contractservice.ProcurementFilter{Limit: 200, FinYear: 2019},
	)

	require.NoError(t, err)
	require.Len(t, contracts, 1)
	assert.Equal(t, int64(23), contracts[0].ID)
	assert.Contains(t, request.Query, "query ObContract")
}

func TestProcurementClientReturnsGraphQLErrors(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"errors":[{"message":"invalid filter"}]}`))
	}))
	t.Cleanup(server.Close)

	client := NewProcurementClient(server.URL, "token", server.Client())
	_, err := client.FetchContracts(t.Context(), contractservice.ProcurementFilter{Limit: 1})

	require.EqualError(t, err, "fetch data: graphql errors: invalid filter")
}

func TestProcurementClientUsesInjectedHTTPTimeout(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
		_, _ = w.Write([]byte(`{"data":{"Contract":[]}}`))
	}))
	t.Cleanup(server.Close)

	client := NewProcurementClient(server.URL, "token", &http.Client{Timeout: time.Millisecond})
	_, err := client.FetchContracts(context.Background(), contractservice.ProcurementFilter{Limit: 1})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "Client.Timeout exceeded")
}
