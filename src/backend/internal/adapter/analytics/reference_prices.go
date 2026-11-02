package analytics

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/samber/lo"

	enstrupricedata "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// IngestReferencePrices sends reference prices to the analytics service. The analytics service stores a price
// once however often it is sent, so a failed call is safe to retry.
//
// The analytics service receives what its indicators read: the median and the number of
// records of the price report.
func (c *Client) IngestReferencePrices(ctx context.Context, prices []enstrupricedata.EnstruPriceData) error {
	for start := 0; start < len(prices); start += ingestBatchSize {
		end := min(start+ingestBatchSize, len(prices))
		batch := make([]*analyticsv1.ReferencePrice, 0, end-start)
		for i := start; i < end; i++ {
			batch = append(batch, referencePrice(&prices[i]))
		}
		request := connect.NewRequest(&analyticsv1.IngestReferencePricesRequest{Prices: batch})
		if _, err := c.ingest.IngestReferencePrices(ctx, request); err != nil {
			return fmt.Errorf("analytics: ingest reference prices: %w", err)
		}
	}
	return nil
}

func referencePrice(p *enstrupricedata.EnstruPriceData) *analyticsv1.ReferencePrice {
	return &analyticsv1.ReferencePrice{
		RefEnstruCode: p.RefEnstruCode,
		RefUnitsCode:  p.RefUnitsCode,
		Year:          int32(p.Year),
		RecordCount:   int32(p.RecordCount),
		// A report without a usable price has no median; analytics reads 0 as none.
		MedianPrice: lo.FromPtr(p.MedianPrice),
	}
}

// ExistingYears returns the years of a code and unit with a reference price
// in the published build.
func (c *Client) ExistingYears(ctx context.Context, enstru, unit string) ([]int, error) {
	page, err := c.query(ctx, &analyticsv1.QueryRequest{
		Table: "reference_prices", Scope: allRegions(),
		Where: []*analyticsv1.Clause{
			anyOf(condition("ref_enstru_code", analyticsv1.Operator_OPERATOR_IN, textValues(enstru)...)),
			anyOf(condition("ref_units_code", analyticsv1.Operator_OPERATOR_IN, textValues(unit)...)),
		},
		Columns: []string{"year"},
		Page:    &analyticsv1.Page{Limit: maxPageSize},
	})
	if err != nil {
		return nil, err
	}
	years := make([]int, 0, len(page.records))
	for _, row := range page.records {
		years = append(years, int(row.integer("year")))
	}
	return years, nil
}

// EnstruCodes returns every catalogue code with the unit its reference prices
// are collected in.
func (c *Client) EnstruCodes(ctx context.Context) ([]enstrupricedata.EnstruWithUnit, error) {
	codes := []enstrupricedata.EnstruWithUnit{}
	err := c.export(ctx, &analyticsv1.ExportRequest{Table: "enstru_codes", Scope: allRegions()}, func(row record) error {
		codes = append(codes, enstrupricedata.EnstruWithUnit{
			RefEnstruCode: row.text("ref_enstru_code"), RefUnitsCode: row.text("ref_units_code"),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return codes, nil
}
