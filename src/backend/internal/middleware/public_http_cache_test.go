package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

	var calls atomic.Int32
	handler := middleware.PublicHTTPCacheMiddleware(nil)(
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

func TestPublicHTTPCacheMiddleware_SkipsRealtimeAnalyticsPaths(t *testing.T) {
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

			var calls atomic.Int32
			handler := middleware.PublicHTTPCacheMiddleware(nil)(
				http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					count := calls.Add(1)
					_, _ = w.Write([]byte{byte('0' + count)})
				}),
			)

			for range 2 {
				req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
				if tc.method == http.MethodPost {
					req.Header.Set("Content-Type", "application/json")
				}
				handler.ServeHTTP(httptest.NewRecorder(), req)
			}

			require.Equal(t, int32(2), calls.Load())
		})
	}
}
