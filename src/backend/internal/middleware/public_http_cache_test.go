package middleware_test

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type publicCacheQueriesStub struct {
	cached      db.IndicatorResponseCache
	getErr      error
	getCalls    atomic.Int32
	getKeys     []string
	upsertCalls []db.UpsertIndicatorResponseCacheParams
}

func (s *publicCacheQueriesStub) GetIndicatorResponseCache(
	_ context.Context,
	key string,
) (db.IndicatorResponseCache, error) {
	s.getCalls.Add(1)
	s.getKeys = append(s.getKeys, key)
	return s.cached, s.getErr
}

func (s *publicCacheQueriesStub) UpsertIndicatorResponseCache(
	_ context.Context,
	params db.UpsertIndicatorResponseCacheParams,
) error {
	s.upsertCalls = append(s.upsertCalls, params)
	return nil
}

func TestPublicHTTPCacheMiddleware_CacheHitPreservesResponse(t *testing.T) {
	t.Parallel()

	queries := &publicCacheQueriesStub{cached: db.IndicatorResponseCache{Response: []byte(
		`{"statusCode":201,"header":{"Set-Cookie":["a=1","b=2"],"Content-Length":["999"]},"body":"` +
			base64.StdEncoding.EncodeToString([]byte("cached")) + `"}`,
	)}}
	var downstreamCalls atomic.Int32
	handler := middleware.PublicHTTPCacheMiddleware(queries)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		downstreamCalls.Add(1)
	}))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase", nil))

	require.Zero(t, downstreamCalls.Load())
	require.Len(t, queries.getKeys, 1)
	assert.True(t, strings.HasPrefix(queries.getKeys[0], "v2:"))
	assert.Equal(t, http.StatusCreated, response.Code)
	assert.Equal(t, "cached", response.Body.String())
	assert.Empty(t, response.Header().Values("Set-Cookie"))
	assert.NotEqual(t, "999", response.Header().Get("Content-Length"))
	assert.Equal(t, "hit", response.Header().Get(middleware.CacheStatusHeader))
	assert.Equal(t, "interactive", response.Header().Get(middleware.SLOClassHeader))
}

func TestPublicHTTPCacheMiddleware_MissReplaysBodyAndStoresSuccess(t *testing.T) {
	t.Parallel()

	queries := &publicCacheQueriesStub{getErr: pgx.ErrNoRows}
	handler := middleware.PublicHTTPCacheMiddleware(queries)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		w.Header().Add("X-Value", "one")
		w.Header().Add("X-Value", "two")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write(body)
	}))
	request := httptest.NewRequest(http.MethodPost,
		"/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreases",
		strings.NewReader(`{"page":1}`))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	assert.Equal(t, http.StatusAccepted, response.Code)
	assert.Equal(t, `{"page":1}`, response.Body.String())
	assert.Equal(t, []string{"one", "two"}, response.Header().Values("X-Value"))
	require.Len(t, queries.upsertCalls, 1)
	assert.Equal(t, "contract_sum_increase", queries.upsertCalls[0].Indicator)
	assert.True(t, queries.upsertCalls[0].ExpiresAt.Valid)
}

func TestPublicHTTPCacheMiddleware_CorruptHitFallsThroughAndNonSuccessIsNotStored(t *testing.T) {
	t.Parallel()

	queries := &publicCacheQueriesStub{cached: db.IndicatorResponseCache{Response: []byte(`not-json`)}}
	var downstreamCalls atomic.Int32
	handler := middleware.PublicHTTPCacheMiddleware(queries)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		downstreamCalls.Add(1)
		http.Error(w, "failure", http.StatusBadGateway)
	}))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase", nil))

	assert.Equal(t, int32(1), downstreamCalls.Load())
	assert.Equal(t, http.StatusBadGateway, response.Code)
	assert.Empty(t, queries.upsertCalls)
}

func TestPublicHTTPCacheMiddleware_SkipsWhenStoreIsMissing(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	handler := middleware.PublicHTTPCacheMiddleware(nil)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			count := calls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"count":` + strconv.FormatInt(int64(count), 10) + `}`))
		}),
	)

	first := httptest.NewRecorder()
	handler.ServeHTTP(
		first,
		httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase?year=2019&page=1", nil),
	)
	second := httptest.NewRecorder()
	handler.ServeHTTP(
		second,
		httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase?year=2019&page=1", nil),
	)

	require.Equal(t, int32(2), calls.Load())
	assert.NotEqual(t, first.Body.String(), second.Body.String())
	assert.Equal(t, http.StatusOK, second.Code)
}

func TestPublicHTTPCacheMiddleware_SeparatesQueryAndBody(t *testing.T) {
	t.Parallel()

	var getCalls atomic.Int32
	getHandler := middleware.PublicHTTPCacheMiddleware(nil)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			count := getCalls.Add(1)
			_, _ = w.Write([]byte{byte('0' + count)})
		}),
	)

	getHandler.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase?year=2019", nil),
	)
	getHandler.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase?year=2018", nil),
	)
	require.Equal(t, int32(2), getCalls.Load())

	var postCalls atomic.Int32
	postHandler := middleware.PublicHTTPCacheMiddleware(nil)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			count := postCalls.Add(1)
			_, _ = w.Write([]byte{byte('0' + count)})
		}),
	)

	firstReq := httptest.NewRequest(
		http.MethodPost,
		"/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreases",
		strings.NewReader(`{"page":1,"query":"abc"}`),
	)
	firstReq.Header.Set("Content-Type", "application/json")
	secondReq := httptest.NewRequest(
		http.MethodPost,
		"/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreases",
		strings.NewReader(`{"page":1,"query":"xyz"}`),
	)
	secondReq.Header.Set("Content-Type", "application/json")

	postHandler.ServeHTTP(httptest.NewRecorder(), firstReq)
	postHandler.ServeHTTP(httptest.NewRecorder(), secondReq)
	require.Equal(t, int32(2), postCalls.Load())
}

func TestPublicHTTPCacheMiddleware_SkipsAuthorizedRequests(t *testing.T) {
	t.Parallel()

	queries := &publicCacheQueriesStub{getErr: pgx.ErrNoRows}
	var calls atomic.Int32
	handler := middleware.PublicHTTPCacheMiddleware(queries)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			count := calls.Add(1)
			_, _ = w.Write([]byte{byte('0' + count)})
		}),
	)

	firstReq := httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase?year=2019", nil)
	firstReq.Header.Set("Authorization", "Bearer token")
	secondReq := httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase?year=2019", nil)
	secondReq.Header.Set("Authorization", "Bearer token")

	handler.ServeHTTP(httptest.NewRecorder(), firstReq)
	handler.ServeHTTP(httptest.NewRecorder(), secondReq)

	require.Equal(t, int32(2), calls.Load())
	assert.Zero(t, queries.getCalls.Load())
	assert.Empty(t, queries.upsertCalls)
}

func TestPublicHTTPCacheMiddleware_SkipsCookieRequestsWithoutCacheIO(t *testing.T) {
	t.Parallel()

	queries := &publicCacheQueriesStub{getErr: pgx.ErrNoRows}
	var downstreamCalls atomic.Int32
	handler := middleware.PublicHTTPCacheMiddleware(queries)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			downstreamCalls.Add(1)
			w.WriteHeader(http.StatusOK)
		}),
	)
	req := httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase", nil)
	req.Header.Set("Cookie", "adalqarau.authula=session")

	handler.ServeHTTP(httptest.NewRecorder(), req)

	assert.Equal(t, int32(1), downstreamCalls.Load())
	assert.Zero(t, queries.getCalls.Load())
	assert.Empty(t, queries.upsertCalls)
}

func TestPublicHTTPCacheMiddleware_SkipsRoleVaryingPathsWithoutCacheIO(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{
			name:   "status distribution rest",
			method: http.MethodGet,
			path:   "/v1/visualization/indicator-status-distribution?year=2025",
		},
		{
			name:   "status distribution connect",
			method: http.MethodPost,
			path:   "/visualization.v1.VisualizationService/GetIndicatorStatusDistribution",
			body:   `{"year":2025}`,
		},
		{
			name:   "home summary rest",
			method: http.MethodGet,
			path:   "/v1/home/indicators-summary?year=2025",
		},
		{
			name:   "home summary connect",
			method: http.MethodPost,
			path:   "/home.v1.HomeService/GetIndicatorsSummary",
			body:   `{"year":2025}`,
		},
		{
			name:   "indicators by year rest",
			method: http.MethodGet,
			path:   "/v1/visualization/indicators-by-year?fromYear=2024&toYear=2025",
		},
		{
			name:   "indicators by year connect",
			method: http.MethodPost,
			path:   "/visualization.v1.VisualizationService/GetIndicatorsByYear",
			body:   `{"fromYear":2024,"toYear":2025}`,
		},
		{
			name:   "indicators by region rest",
			method: http.MethodGet,
			path:   "/v1/visualization/indicators-by-region?year=2025",
		},
		{
			name:   "indicators by region connect",
			method: http.MethodPost,
			path:   "/visualization.v1.VisualizationService/GetIndicatorsByRegion",
			body:   `{"year":2025}`,
		},
		{
			name:   "regional trends rest",
			method: http.MethodGet,
			path:   "/v1/visualization/regional-trends?regionId=1",
		},
		{
			name:   "regional trends connect",
			method: http.MethodPost,
			path:   "/visualization.v1.VisualizationService/GetRegionalTrends",
			body:   `{"regionId":1}`,
		},
		{
			name:   "company graph rest",
			method: http.MethodGet,
			path:   "/v1/visualization/company-graph?year=2025",
		},
		{
			name:   "company graph connect",
			method: http.MethodPost,
			path:   "/visualization.v1.VisualizationService/GetCompanyGraph",
			body:   `{"year":2025}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queries := &publicCacheQueriesStub{getErr: pgx.ErrNoRows}
			var downstreamCalls atomic.Int32
			handler := middleware.PublicHTTPCacheMiddleware(queries)(
				http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					downstreamCalls.Add(1)
					w.WriteHeader(http.StatusOK)
				}),
			)
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.method == http.MethodPost {
				req.Header.Set("Content-Type", "application/json")
			}

			handler.ServeHTTP(httptest.NewRecorder(), req)

			assert.Equal(t, int32(1), downstreamCalls.Load())
			assert.Zero(t, queries.getCalls.Load())
			assert.Empty(t, queries.upsertCalls)
		})
	}
}

func TestPublicHTTPCacheMiddleware_BypassesEverySessionCookie(t *testing.T) {
	t.Parallel()

	queries := &publicCacheQueriesStub{cached: db.IndicatorResponseCache{Response: []byte(
		`{"statusCode":200,"header":{},"body":"Y2FjaGVk"}`,
	)}}
	var calls atomic.Int32
	handler := middleware.PublicHTTPCacheMiddleware(queries)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(strconv.FormatInt(int64(calls.Add(1)), 10)))
		}),
	)

	cookies := []string{
		"authula_session=alice-region-1",
		"authula_session=bob-region-2",
		"authula_session=invalid",
	}
	for _, cookie := range cookies {
		request := httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase", nil)
		request.Header.Set("Cookie", cookie)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		assert.Equal(t, "bypass", response.Header().Get(middleware.CacheStatusHeader))
	}

	assert.Equal(t, int32(len(cookies)), calls.Load())
	assert.Empty(t, queries.getKeys)
	assert.Empty(t, queries.upsertCalls)
}

func TestPublicHTTPCacheMiddleware_StripsVolatileHeadersFromHit(t *testing.T) {
	t.Parallel()

	queries := &publicCacheQueriesStub{cached: db.IndicatorResponseCache{Response: []byte(
		`{"statusCode":200,"header":{` +
			`"Server-Timing":["app;dur=999.000"],` +
			`"X-AdalQarau-SLO-Class":["interactive"],` +
			`"X-Request-ID":["stale-request"],` +
			`"X-Correlation-ID":["stale-correlation"],` +
			`"traceparent":["stale-trace"],` +
			`"X-Safe":["preserved"]},"body":"Y2FjaGVk"}`,
	)}}
	handler := middleware.PublicHTTPCacheMiddleware(queries)(http.NotFoundHandler())
	response := httptest.NewRecorder()
	handler.ServeHTTP(
		response,
		httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase", nil),
	)

	assert.Empty(t, response.Header().Values(middleware.ServerTimingHeader))
	assert.Equal(t, "interactive", response.Header().Get(middleware.SLOClassHeader))
	assert.Empty(t, response.Header().Get(middleware.RequestIDHeader))
	assert.Empty(t, response.Header().Get(middleware.CorrelationIDHeader))
	assert.Empty(t, response.Header().Get("traceparent"))
	assert.Equal(t, "preserved", response.Header().Get("X-Safe"))
	assert.Equal(t, "hit", response.Header().Get(middleware.CacheStatusHeader))
}

func TestPublicHTTPCacheMiddleware_DoesNotPersistVolatileHeadersOnMiss(t *testing.T) {
	t.Parallel()

	queries := &publicCacheQueriesStub{getErr: pgx.ErrNoRows}
	handler := middleware.PublicHTTPCacheMiddleware(queries)(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set(middleware.ServerTimingHeader, `app;dur=1.000;desc="interactive"`)
			w.Header().Set(middleware.SLOClassHeader, "interactive")
			w.Header().Set(middleware.RequestIDHeader, "current-request")
			w.Header().Set("Set-Cookie", "fresh-session=1")
			w.Header().Set("traceparent", "current-trace")
			w.Header().Set("X-Safe", "preserved")
			_, _ = w.Write([]byte("fresh"))
		},
	))
	response := httptest.NewRecorder()
	handler.ServeHTTP(
		response,
		httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase", nil),
	)

	assert.Equal(t, "miss", response.Header().Get(middleware.CacheStatusHeader))
	assert.NotEmpty(t, response.Header().Get(middleware.ServerTimingHeader))
	assert.Equal(t, "current-request", response.Header().Get(middleware.RequestIDHeader))
	assert.Equal(t, "fresh-session=1", response.Header().Get("Set-Cookie"))
	require.Len(t, queries.upsertCalls, 1)
	persisted := string(queries.upsertCalls[0].Response)
	assert.NotContains(t, persisted, "Server-Timing")
	assert.NotContains(t, persisted, "X-AdalQarau-SLO-Class")
	assert.NotContains(t, persisted, "X-Request-ID")
	assert.NotContains(t, persisted, "Set-Cookie")
	assert.NotContains(t, persisted, "traceparent")
	assert.Contains(t, persisted, "X-Safe")
}

func TestPublicHTTPCacheMiddleware_SkipsAnomalousPricesList(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	handler := middleware.PublicHTTPCacheMiddleware(nil)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			count := calls.Add(1)
			_, _ = w.Write([]byte{byte('0' + count)})
		}),
	)

	for range 2 {
		req := httptest.NewRequest(
			http.MethodPost,
			"/anomalous_prices.v1.AnomalousPricesService/GetAnomalousPrices",
			strings.NewReader(
				`{"pagination":{"page":1,"limit":20},"deviationType":"DEVIATION_TYPE_UNDERPRICED"}`,
			),
		)
		req.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(httptest.NewRecorder(), req)
	}

	require.Equal(t, int32(2), calls.Load())
}

func TestPublicHTTPCacheMiddleware_AuthenticatedAnalyticsPathsBypassCacheIO(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{
			name:   "anomalous prices years rest",
			method: http.MethodGet,
			path:   "/v1/anomalous_prices/years",
		},
		{
			name:   "contract fragmentation rest",
			method: http.MethodGet,
			path:   "/v1/contract_fragmentation?year=2025",
		},
		{
			name:   "joint bidders rest",
			method: http.MethodGet,
			path:   "/v1/joint_bidders?year=2025",
		},
		{
			name:   "partnership intensity rest",
			method: http.MethodGet,
			path:   "/v1/partnership_intensity?year=2025",
		},
		{
			name:   "visualization rest",
			method: http.MethodGet,
			path:   "/v1/visualization/market-stats?fromYear=2024&toYear=2025",
		},
		{
			name:   "anomalous prices years connect",
			method: http.MethodPost,
			path:   "/anomalous_prices.v1.AnomalousPricesService/GetAnomalousPricesYears",
			body:   "{}",
		},
		{
			name:   "contract fragmentation connect",
			method: http.MethodPost,
			path:   "/contract_fragmentation.v1.ContractFragmentationService/GetContractFragmentations",
			body:   `{"pagination":{"page":1,"limit":20}}`,
		},
		{
			name:   "joint bidders connect",
			method: http.MethodPost,
			path:   "/joint_bidders.v1.JointBiddersService/GetJointBidders",
			body:   `{"pagination":{"page":1,"limit":20}}`,
		},
		{
			name:   "partnership intensity connect",
			method: http.MethodPost,
			path:   "/partnership_intensity.v1.PartnershipIntensityService/GetPartnershipIntensities",
			body:   `{"pagination":{"page":1,"limit":20}}`,
		},
		{
			name:   "visualization connect",
			method: http.MethodPost,
			path:   "/visualization.v1.VisualizationService/GetMarketStats",
			body:   `{"fromYear":2024,"toYear":2025}`,
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			queries := &publicCacheQueriesStub{getErr: pgx.ErrNoRows}
			var calls atomic.Int32
			handler := middleware.PublicHTTPCacheMiddleware(queries)(
				http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					count := calls.Add(1)
					_, _ = w.Write([]byte{byte('0' + count)})
				}),
			)

			for range 2 {
				req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
				req.Header.Set("Cookie", "adalqarau.authula=session")
				if tc.method == http.MethodPost {
					req.Header.Set("Content-Type", "application/json")
				}
				handler.ServeHTTP(httptest.NewRecorder(), req)
			}

			require.Equal(t, int32(2), calls.Load())
			assert.Zero(t, queries.getCalls.Load())
			assert.Empty(t, queries.upsertCalls)
		})
	}
}
