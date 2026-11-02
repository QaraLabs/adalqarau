package analytics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	enstrupricedata "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1/analyticsv1connect"
)

// referencePriceAnalytics is a fake the analytics service that records the reference prices the
// adapter sends.
type referencePriceAnalytics struct {
	analyticsv1connect.UnimplementedIngestServiceHandler

	authorization []string
	batches       [][]*analyticsv1.ReferencePrice
	err           error
}

func (f *referencePriceAnalytics) IngestReferencePrices(
	_ context.Context,
	request *connect.Request[analyticsv1.IngestReferencePricesRequest],
) (*connect.Response[analyticsv1.IngestReferencePricesResponse], error) {
	f.authorization = append(f.authorization, request.Header().Get("Authorization"))
	if f.err != nil {
		return nil, f.err
	}
	f.batches = append(f.batches, request.Msg.GetPrices())
	return connect.NewResponse(&analyticsv1.IngestReferencePricesResponse{}), nil
}

func newReferencePriceClient(t *testing.T, fake *referencePriceAnalytics) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(analyticsv1connect.NewIngestServiceHandler(fake))
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL, testToken)
	require.NoError(t, err)
	return client
}

func TestIngestReferencePricesSendsMedianAndRecordCount(t *testing.T) {
	t.Parallel()
	fake := &referencePriceAnalytics{}
	client := newReferencePriceClient(t, fake)

	median := 1234.565
	require.NoError(t, client.IngestReferencePrices(t.Context(), []enstrupricedata.EnstruPriceData{
		{RefEnstruCode: "code", RefUnitsCode: "796", Year: 2025, RecordCount: 3, MedianPrice: &median},
		{RefEnstruCode: "other", RefUnitsCode: "166", Year: 2024, RecordCount: 1},
	}))

	assert.Equal(t, []string{"Bearer " + testToken}, fake.authorization)
	require.Len(t, fake.batches, 1)
	require.Len(t, fake.batches[0], 2)

	sent := fake.batches[0][0]
	assert.Equal(t, "code", sent.GetRefEnstruCode())
	assert.Equal(t, "796", sent.GetRefUnitsCode())
	assert.Equal(t, int32(2025), sent.GetYear())
	assert.Equal(t, int32(3), sent.GetRecordCount())
	assert.InDelta(t, 1234.565, sent.GetMedianPrice(), 0)

	withoutMedian := fake.batches[0][1]
	assert.Equal(t, "other", withoutMedian.GetRefEnstruCode())
	assert.Equal(t, "166", withoutMedian.GetRefUnitsCode())
	assert.Equal(t, int32(2024), withoutMedian.GetYear())
	assert.Equal(t, int32(1), withoutMedian.GetRecordCount())
	assert.Zero(t, withoutMedian.GetMedianPrice(), "a report without a median is sent as 0")
}

func TestIngestReferencePricesSplitsLargeBatches(t *testing.T) {
	t.Parallel()
	fake := &referencePriceAnalytics{}
	client := newReferencePriceClient(t, fake)

	prices := make([]enstrupricedata.EnstruPriceData, ingestBatchSize+1)
	for i := range prices {
		prices[i] = enstrupricedata.EnstruPriceData{
			RefEnstruCode: "code", RefUnitsCode: "796", Year: 2000 + i%20,
		}
	}
	require.NoError(t, client.IngestReferencePrices(t.Context(), prices))

	require.Len(t, fake.batches, 2)
	assert.Len(t, fake.batches[0], ingestBatchSize)
	assert.Len(t, fake.batches[1], 1)
}

func TestIngestReferencePricesReportsFailures(t *testing.T) {
	t.Parallel()

	t.Run("analytics rejects the call", func(t *testing.T) {
		t.Parallel()
		fake := &referencePriceAnalytics{err: connect.NewError(connect.CodeUnavailable, assert.AnError)}
		client := newReferencePriceClient(t, fake)

		err := client.IngestReferencePrices(t.Context(), []enstrupricedata.EnstruPriceData{
			{RefEnstruCode: "code", RefUnitsCode: "796", Year: 2025},
		})
		require.Error(t, err)
		assert.Equal(t, connect.CodeUnavailable, connect.CodeOf(err))
	})
}
