package goszakup

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/syncing"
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
	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL+"/", "secret-token", httpClient)
	contracts, err := client.FetchContracts(t.Context(), syncing.ProcurementFilter{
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

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Variables map[string]int64 }
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		if request.Variables["after"] > 0 {
			_, _ = w.Write([]byte(`{"data":{"TrdApp":[]}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"TrdApp":[{"id":7,"supplierBinIin":"123"}]}}`))
	}))
	t.Cleanup(server.Close)

	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
	participants, err := client.FetchTenderParticipants(t.Context(), 42, 200)

	require.NoError(t, err)
	require.Len(t, participants, 1)
	assert.Equal(t, int64(42), participants[0].TrdBuyID)
}

func TestProcurementClientFetchTenderParticipantsStopsWhenPageInfoConfirmsEnd(t *testing.T) {
	t.Parallel()

	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"data":{"TrdApp":[{"id":7,"supplierBinIin":"123"}]},"extensions":{"pageInfo":{"hasNextPage":false}}}`))
	}))
	t.Cleanup(server.Close)

	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
	participants, err := client.FetchTenderParticipants(t.Context(), 42, 200)

	require.NoError(t, err)
	assert.Equal(t, 1, calls, "must not issue a trailing request when pageInfo confirms end")
	require.Len(t, participants, 1)
	assert.Equal(t, int64(42), participants[0].TrdBuyID)
}

func TestProcurementClientFetchTenderParticipantsPaginates(t *testing.T) {
	t.Parallel()

	var afters []int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Variables map[string]int64 }
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		after := request.Variables["after"]
		afters = append(afters, after)
		switch after {
		case 0:
			_, _ = w.Write([]byte(`{"data":{"TrdApp":[{"id":1},{"id":200}]}}`))
		case 200:
			_, _ = w.Write([]byte(`{"data":{"TrdApp":[{"id":201},{"id":202}]}}`))
		default:
			_, _ = w.Write([]byte(`{"data":{"TrdApp":[]}}`))
		}
	}))
	t.Cleanup(server.Close)

	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
	participants, err := client.FetchTenderParticipants(t.Context(), 42, 200)

	require.NoError(t, err)
	assert.Equal(t, []int64{0, 200, 202}, afters)
	assert.Len(t, participants, 4)
}

func TestProcurementClientFetchTenderParticipantsRejectsCursorLoop(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"TrdApp":[{"id":7}]}}`))
	}))
	t.Cleanup(server.Close)

	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
	_, err := client.FetchTenderParticipants(t.Context(), 42, 200)

	require.ErrorContains(t, err, "pagination cursor did not advance")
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

	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
	contracts, err := client.FetchArchivalContracts(
		t.Context(),
		syncing.ProcurementFilter{Limit: 200, FinYear: 2019},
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

	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
	_, err := client.FetchContracts(t.Context(), syncing.ProcurementFilter{Limit: 1})

	require.EqualError(t, err, "fetch data: graphql errors: invalid filter")
	assert.True(t, syncing.IsProcurementRetryable(err))
}

func TestProcurementClientRejectsMissingCollections(t *testing.T) {
	t.Parallel()

	for _, collection := range []string{"Contract", "ObContract", "TrdApp"} {
		for _, data := range []string{`{}`, fmt.Sprintf(`{"%s":null}`, collection)} {
			t.Run(collection+"/"+data, func(t *testing.T) {
				t.Parallel()
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					_, _ = fmt.Fprintf(w, `{"data":%s}`, data)
				}))
				t.Cleanup(server.Close)

				client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
				var err error
				switch collection {
				case "Contract":
					_, err = client.FetchContracts(t.Context(), syncing.ProcurementFilter{Limit: 1})
				case "ObContract":
					_, err = client.FetchArchivalContracts(t.Context(), syncing.ProcurementFilter{Limit: 1})
				case "TrdApp":
					_, err = client.FetchTenderParticipants(t.Context(), 42, 1)
				}
				require.ErrorContains(t, err, "missing "+collection+" collection")
				assert.True(t, syncing.IsProcurementRetryable(err))
			})
		}
	}
}

func TestProcurementClientTreatsConfirmedNullCollectionAsEmptyPage(t *testing.T) {
	t.Parallel()

	// OWS answers the page after the last row with a null collection and page
	// info that says there is no next page.
	for _, collection := range []string{"Contract", "ObContract", "TrdApp"} {
		t.Run(collection, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = fmt.Fprintf(w,
					`{"data":{"%s":null},"extensions":{"pageInfo":{"totalCount":0,"hasNextPage":false,"lastId":0}}}`,
					collection)
			}))
			t.Cleanup(server.Close)

			client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
			switch collection {
			case "Contract":
				contracts, err := client.FetchContracts(t.Context(), syncing.ProcurementFilter{Limit: 1})
				require.NoError(t, err)
				assert.Empty(t, contracts)
				assert.NotNil(t, contracts)
			case "ObContract":
				contracts, err := client.FetchArchivalContracts(t.Context(), syncing.ProcurementFilter{Limit: 1})
				require.NoError(t, err)
				assert.Empty(t, contracts)
				assert.NotNil(t, contracts)
			case "TrdApp":
				participants, err := client.FetchTenderParticipants(t.Context(), 42, 1)
				require.NoError(t, err)
				assert.Empty(t, participants)
			}
		})
	}
}

func TestProcurementClientRejectsNullCollectionWhenMorePagesAreClaimed(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"Contract":null},"extensions":{"pageInfo":{"hasNextPage":true}}}`))
	}))
	t.Cleanup(server.Close)

	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
	_, err := client.FetchContracts(t.Context(), syncing.ProcurementFilter{Limit: 1})
	require.ErrorContains(t, err, "missing Contract collection")
}

func TestProcurementClientClassifiesPermanentAndRetryableFailures(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, body, retryAfter string
		status                 int
		retryable, auth        bool
	}{
		{name: "bad request", status: http.StatusBadRequest},
		{name: "expired token", status: http.StatusUnauthorized, auth: true},
		{name: "forbidden", status: http.StatusForbidden, auth: true},
		{name: "rate limited", status: http.StatusTooManyRequests, retryable: true, retryAfter: "17"},
		{name: "server error", status: http.StatusBadGateway, retryable: true},
		{name: "internal server error", status: http.StatusInternalServerError, retryable: true},
		{name: "graphql validation", status: http.StatusOK, body: `{"errors":[{"message":"Cannot query field x"}]}`},
		{name: "graphql expired token", status: http.StatusOK, body: `{"errors":[{"message":"Token expired"}]}`, auth: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tt.retryAfter != "" {
					w.Header().Set("Retry-After", tt.retryAfter)
				}
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(server.Close)

			client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
			_, err := client.FetchContracts(t.Context(), syncing.ProcurementFilter{Limit: 1})
			require.Error(t, err)
			assert.Equal(t, tt.retryable, syncing.IsProcurementRetryable(err))
			assert.Equal(t, tt.retryable, syncing.IsProcurementUnavailable(err))
			assert.Equal(t, tt.auth, syncing.IsProcurementAuthenticationError(err))
			if tt.retryAfter != "" {
				assert.Equal(t, 17*time.Second, syncing.ProcurementRetryAfter(err))
			}
		})
	}
}

func TestProcurementClientReportsWhyTheSourceRejectedTheToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, body string
		status     int
		want       string
	}{
		{
			name:   "reason from the body",
			status: http.StatusForbidden,
			body:   `{"name":"Forbidden","message":"Access denied","code":0,"status":403}`,
			want:   "unexpected HTTP status 403 Forbidden: Access denied",
		},
		{name: "no reason in the body", status: http.StatusForbidden, body: "<html>nginx</html>", want: "unexpected HTTP status 403 Forbidden"},
		{name: "other statuses keep no body", status: http.StatusBadGateway, body: `{"message":"upstream down"}`, want: "unexpected HTTP status 502 Bad Gateway"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(server.Close)

			client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
			_, err := client.FetchContracts(t.Context(), syncing.ProcurementFilter{Limit: 1})
			require.Error(t, err)
			assert.Equal(t, "fetch data: "+tt.want, err.Error())
		})
	}
}

func TestProcurementClientUsesInjectedHTTPTimeout(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
		_, _ = w.Write([]byte(`{"data":{"Contract":[]}}`))
	}))
	t.Cleanup(server.Close)

	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", &http.Client{Timeout: time.Millisecond})
	_, err := client.FetchContracts(context.Background(), syncing.ProcurementFilter{Limit: 1})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "Client.Timeout exceeded")
}

func TestProcurementClientFetchTenderParticipantsDescendingAndCycle(t *testing.T) {
	for _, cycle := range []bool{false, true} {
		t.Run(fmt.Sprintf("cycle=%t", cycle), func(t *testing.T) {
			var afters []int64
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct{ Variables map[string]int64 }
				require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
				after := request.Variables["after"]
				afters = append(afters, after)
				switch after {
				case 0:
					_, _ = w.Write([]byte(`{"data":{"TrdApp":[{"id":300},{"id":200}]}}`))
				case 200:
					_, _ = w.Write([]byte(`{"data":{"TrdApp":[{"id":100}]}}`))
				default:
					if cycle {
						_, _ = w.Write([]byte(`{"data":{"TrdApp":[{"id":200}]}}`))
					} else {
						_, _ = w.Write([]byte(`{"data":{"TrdApp":[]}}`))
					}
				}
			}))
			t.Cleanup(server.Close)
			participants, err := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client()).FetchTenderParticipants(t.Context(), 42, 200)
			if cycle {
				require.ErrorContains(t, err, "cursor loop detected")
				require.Nil(t, participants)
			} else {
				require.NoError(t, err)
				require.Len(t, participants, 3)
				for _, participant := range participants {
					require.Equal(t, int64(42), participant.TrdBuyID)
				}
			}
			require.Equal(t, []int64{0, 200, 100}, afters)
		})
	}
}
