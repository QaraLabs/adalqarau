package argus

import (
	"context"
	"encoding/json"
	"fmt"

	"connectrpc.com/connect"
	"github.com/samber/lo"

	enstrupricedata "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
)

// IngestReferencePrices sends reference prices to Argus. Argus stores a price
// once however often it is sent, so a failed call is safe to retry.
//
// Argus receives what its indicators read: the median and the number of
// records of the price report. The records themselves stay in PostgreSQL.
func (c *Client) IngestReferencePrices(ctx context.Context, prices []enstrupricedata.EnstruPriceData) error {
	for start := 0; start < len(prices); start += ingestBatchSize {
		end := min(start+ingestBatchSize, len(prices))
		batch := make([]*argusv1.ReferencePrice, 0, end-start)
		for i := start; i < end; i++ {
			price, err := referencePrice(&prices[i])
			if err != nil {
				return fmt.Errorf("argus: ingest reference prices: %w", err)
			}
			batch = append(batch, price)
		}
		request := connect.NewRequest(&argusv1.IngestReferencePricesRequest{Prices: batch})
		if _, err := c.ingest.IngestReferencePrices(ctx, request); err != nil {
			return fmt.Errorf("argus: ingest reference prices: %w", err)
		}
	}
	return nil
}

// referencePrice maps a stored price report. The record count is the length
// of the stored records array, which is what PostgreSQL computations count.
func referencePrice(p *enstrupricedata.EnstruPriceData) (*argusv1.ReferencePrice, error) {
	var records []json.RawMessage
	if err := json.Unmarshal(p.Data, &records); err != nil {
		return nil, fmt.Errorf("records of %s, unit %s, year %d: %w", p.RefEnstruCode, p.RefUnitsCode, p.Year, err)
	}
	return &argusv1.ReferencePrice{
		RefEnstruCode: p.RefEnstruCode,
		RefUnitsCode:  p.RefUnitsCode,
		Year:          int32(p.Year),
		RecordCount:   int32(len(records)),
		// A report without a usable price has no median; Argus reads 0 as none.
		MedianPrice: lo.FromPtr(p.MedianPrice),
	}, nil
}
