package enstru_price_data

import (
	"encoding/json"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/adapter/goszakup"
)

// EnstruPriceData represents price data for an ENSTRU code.
type EnstruPriceData struct {
	ID            int64
	RefEnstruCode string
	RefUnitsCode  string
	Year          int
	Data          json.RawMessage // JSONB array of PriceRecords
	MedianPrice   *float64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// EnstruWithUnit represents an ENSTRU code with its unit.
type EnstruWithUnit struct {
	RefEnstruCode string
	RefUnitsCode  string
}

// CalculateMedian calculates the median from AvgPriceContract values.
func CalculateMedian(records []goszakup.PriceRecord) *float64 {
	var prices []float64

	for _, record := range records {
		if record.AvgPriceContract != nil && *record.AvgPriceContract > 0 {
			prices = append(prices, *record.AvgPriceContract)
		}
	}

	if len(prices) == 0 {
		return nil
	}

	// Sort prices
	for i := 0; i < len(prices); i++ {
		for j := i + 1; j < len(prices); j++ {
			if prices[i] > prices[j] {
				prices[i], prices[j] = prices[j], prices[i]
			}
		}
	}

	const divisorForEvenCount = 2.0

	// Calculate median
	n := len(prices)
	if n%2 == 0 {
		median := (prices[n/2-1] + prices[n/2]) / divisorForEvenCount
		return &median
	}
	median := prices[n/2]
	return &median
}
