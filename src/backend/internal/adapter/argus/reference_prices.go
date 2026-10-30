package argus

import (
	"context"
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
// records of the price report.
func (c *Client) IngestReferencePrices(ctx context.Context, prices []enstrupricedata.EnstruPriceData) error {
	for start := 0; start < len(prices); start += ingestBatchSize {
		end := min(start+ingestBatchSize, len(prices))
		batch := make([]*argusv1.ReferencePrice, 0, end-start)
		for i := start; i < end; i++ {
			batch = append(batch, referencePrice(&prices[i]))
		}
		request := connect.NewRequest(&argusv1.IngestReferencePricesRequest{Prices: batch})
		if _, err := c.ingest.IngestReferencePrices(ctx, request); err != nil {
			return fmt.Errorf("argus: ingest reference prices: %w", err)
		}
	}
	return nil
}

func referencePrice(p *enstrupricedata.EnstruPriceData) *argusv1.ReferencePrice {
	return &argusv1.ReferencePrice{
		RefEnstruCode: p.RefEnstruCode,
		RefUnitsCode:  p.RefUnitsCode,
		Year:          int32(p.Year),
		RecordCount:   int32(p.RecordCount),
		// A report without a usable price has no median; Argus reads 0 as none.
		MedianPrice: lo.FromPtr(p.MedianPrice),
	}
}

// ExistingYears returns the years of a code and unit with a reference price
// in the published build.
func (c *Client) ExistingYears(ctx context.Context, enstru, unit string) ([]int, error) {
	page, err := c.query(ctx, &argusv1.QueryRequest{
		Table: "reference_prices", Scope: allRegions(),
		Where: []*argusv1.Clause{
			anyOf(condition("ref_enstru_code", argusv1.Operator_OPERATOR_IN, textValues(enstru)...)),
			anyOf(condition("ref_units_code", argusv1.Operator_OPERATOR_IN, textValues(unit)...)),
		},
		Columns: []string{"year"},
		Page:    &argusv1.Page{Limit: maxPageSize},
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
	err := c.export(ctx, &argusv1.ExportRequest{Table: "enstru_codes", Scope: allRegions()}, func(row record) error {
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
