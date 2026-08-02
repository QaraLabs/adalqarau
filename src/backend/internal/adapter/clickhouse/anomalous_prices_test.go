package clickhouse

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestAnomalousPricesUsesPinnedGenerationAndHydratesInPageOrder(t *testing.T) {
	var gotRequest *http.Request
	var gotBody string
	requests := 0
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requests++
		gotRequest = req.Clone(req.Context())
		body, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		gotBody = string(body)

		row, err := json.Marshal(anomalousPriceRow{ID: 7, ContractID: 9, ActualPrice: 12.5})
		require.NoError(t, err)
		var response strings.Builder
		encoder := json.NewEncoder(&response)
		if requests == 1 {
			require.NoError(t, encoder.Encode(anomalousPricesIndexResponse{Total: "41", ID: 7}))
		} else {
			require.NoError(t, encoder.Encode(anomalousPricesPayloadResponse{Payload: string(row)}))
		}
		return httpResponse(response.String()), nil
	})

	client, err := New(config.ClickHouseSettings{
		Endpoint: "http://clickhouse.test:8123", Database: "analytics", User: "reader", Password: "secret",
		QueryTimeout: time.Second,
	})
	require.NoError(t, err)
	client.httpClient.Transport = transport
	items, total, err := client.ListGeneration(t.Context(),
		"018f2ee4-8ca7-7c80-9f2b-715337bf03c8",
		anomalousprices.GetParams{Page: 2, Limit: 20, Years: []int32{2024, 2025}},
	)
	require.NoError(t, err)
	require.Equal(t, 41, total)
	require.Equal(t, int64(7), items[0].ID)
	require.Equal(t, "018f2ee4-8ca7-7c80-9f2b-715337bf03c8",
		gotRequest.URL.Query().Get("param_generation_id"))
	require.Equal(t, "20", gotRequest.URL.Query().Get("param_offset"))
	require.Contains(t, gotBody, "generation_id = {generation_id:UUID}")
	user, password, ok := gotRequest.BasicAuth()
	require.True(t, ok)
	require.Equal(t, "reader", user)
	require.Equal(t, "secret", password)
	require.Equal(t, 2, requests)
}

func TestAnomalousPricesDoesNotInterpolateFiltersOrSort(t *testing.T) {
	const malicious = `x'); DROP TABLE anomalous_prices_generations; --`
	var gotBody string
	var gotQueryValues url.Values
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		gotBody = string(body)
		gotQueryValues = req.URL.Query()
		return httpResponse(""), nil
	})

	client, err := New(config.ClickHouseSettings{
		Endpoint: "http://clickhouse.test:8123", Database: "analytics", QueryTimeout: time.Second,
	})
	require.NoError(t, err)
	client.httpClient.Transport = transport
	sortField := malicious
	_, _, err = client.ListGeneration(t.Context(),
		"018f2ee4-8ca7-7c80-9f2b-715337bf03c8",
		anomalousprices.GetParams{
			CustomerSearch: malicious, CustomerBIN: malicious,
			SupplierSearch: malicious, SupplierBIN: malicious,
			IDSearch: malicious, ContractID: malicious,
			TradeMethods: []string{malicious}, SortField: &sortField,
		},
	)
	require.NoError(t, err)
	require.NotContains(t, gotBody, malicious)
	require.Contains(t, gotBody, "{customer_search:String}")
	require.Contains(t, gotBody, "id ASC")
	require.Equal(t, malicious, gotQueryValues.Get("param_customer_search"))
	require.Contains(t, gotQueryValues.Get("param_trade_methods"), "DROP TABLE")
	require.False(t, strings.Contains(gotBody, "DROP TABLE"))
}

func TestAnomalousPricesDefaultOrderUsesProjectionKey(t *testing.T) {
	require.Equal(t, "deviation_sort_is_null ASC, deviation_sort ASC, id ASC", anomalousPricesOrder(nil, nil))
	sortField, sortOrder := "DEVIATION_PERCENTAGE", "DESC"
	require.Equal(t, "deviation_sort_is_null ASC, deviation_sort ASC, id ASC", anomalousPricesOrder(&sortField, &sortOrder))
}

func TestAnomalousPricesDoesNotExposeFilterValuesInTransportErrors(t *testing.T) {
	const sensitive = "sensitive-customer-search"
	transport := roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("request failed for URL containing " + sensitive)
	})

	client, err := New(config.ClickHouseSettings{
		Endpoint: "http://clickhouse.test:8123", Database: "analytics", QueryTimeout: time.Second,
	})
	require.NoError(t, err)
	client.httpClient.Transport = transport
	_, _, err = client.ListGeneration(t.Context(),
		"018f2ee4-8ca7-7c80-9f2b-715337bf03c8",
		anomalousprices.GetParams{CustomerSearch: sensitive, Page: 1, Limit: 20},
	)
	require.Error(t, err)
	require.NotContains(t, err.Error(), sensitive)
}

func TestAnomalousPricesEmptyLaterPageUsesCountFallback(t *testing.T) {
	requests := 0
	transport := roundTripFunc(func(*http.Request) (*http.Response, error) {
		requests++
		if requests == 1 {
			return httpResponse(""), nil
		}
		return httpResponse(`{"total":"41"}` + "\n"), nil
	})

	client, err := New(config.ClickHouseSettings{
		Endpoint: "http://clickhouse.test:8123", Database: "analytics", QueryTimeout: time.Second,
	})
	require.NoError(t, err)
	client.httpClient.Transport = transport
	items, total, err := client.ListGeneration(t.Context(),
		"018f2ee4-8ca7-7c80-9f2b-715337bf03c8",
		anomalousprices.GetParams{Page: 3, Limit: 20},
	)
	require.NoError(t, err)
	require.Empty(t, items)
	require.Equal(t, 41, total)
	require.Equal(t, 2, requests)
}

func TestAnomalousPricesIntegration(t *testing.T) {
	endpoint := os.Getenv("CLICKHOUSE_INTEGRATION_ENDPOINT")
	if endpoint == "" {
		t.Skip("CLICKHOUSE_INTEGRATION_ENDPOINT is not set")
	}

	client, err := New(config.ClickHouseSettings{
		Endpoint: endpoint, Database: os.Getenv("CLICKHOUSE_INTEGRATION_DATABASE"),
		User: "default", Password: os.Getenv("CLICKHOUSE_INTEGRATION_PASSWORD"),
		QueryTimeout: 10 * time.Second,
	})
	require.NoError(t, err)
	deviationType := 1
	minDeviation, maxDeviation := 20.0, 30.0
	truCode := "12"
	sortField, sortOrder := "ACTUAL_PRICE", "ASC"
	params := anomalousprices.GetParams{
		Page: 1, Limit: 20, Years: []int32{2024}, Months: []int32{1}, Regions: []int{1},
		TradeMethods: []string{"Open"}, CustomerSearch: "Customer A", CustomerBIN: "0001",
		SupplierSearch: "Supplier A", SupplierBIN: "0001", IDSearch: "1", ContractID: "10",
		DeviationType: &deviationType, TruCode: &truCode,
		MinDeviation: &minDeviation, MaxDeviation: &maxDeviation,
		SortField: &sortField, SortOrder: &sortOrder,
	}
	items, total, err := client.ListGeneration(
		t.Context(),
		"018f47d2-5b6c-4a8d-9e0f-123456789abc",
		params,
	)
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Len(t, items, 1)
	require.Equal(t, int64(1), items[0].ID)

	params.Page = 2
	params.Limit = 1
	items, total, err = client.ListGeneration(
		t.Context(),
		"018f47d2-5b6c-4a8d-9e0f-123456789abc",
		params,
	)
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Empty(t, items)
}

func httpResponse(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}
