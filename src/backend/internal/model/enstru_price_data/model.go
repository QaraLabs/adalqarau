package enstrupricedata

import (
	"encoding/json"
	"time"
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

// PriceRecord represents a single row from the price report.
type PriceRecord struct {
	KtruCode         string   `json:"ktru_code"`
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	Unit             string   `json:"unit"`
	PlanItemsCount   int      `json:"plan_items_count"`
	PlanItemsSum     float64  `json:"plan_items_sum"`
	PurchaseMethod   string   `json:"purchase_method"`
	CustomerRegion   string   `json:"customer_region"`
	MinPrice         *float64 `json:"min_price"`
	MaxPrice         *float64 `json:"max_price"`
	AvgPricePlan     *float64 `json:"avg_price_plan"`
	AvgPriceSupplier *float64 `json:"avg_price_supplier"`
	AvgPriceContract *float64 `json:"avg_price_contract"`
	ForecastPrice    *float64 `json:"forecast_price"`
}

// PriceReport represents the full report response.
type PriceReport struct {
	Year     int           `json:"year"`
	Enstru   string        `json:"enstru"`
	UnitCode string        `json:"unit_code"`
	Unit     string        `json:"unit"`
	Records  []PriceRecord `json:"records"`
}

// EnstruWithUnit represents an ENSTRU code with its unit.
type EnstruWithUnit struct {
	RefEnstruCode string
	RefUnitsCode  string
}

// CalculateMedian calculates the median from a slice of price values.
func CalculateMedian(values []*float64) *float64 {
	prices := make([]float64, 0, len(values))

	for _, v := range values {
		if v != nil && *v > 0 {
			prices = append(prices, *v)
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
