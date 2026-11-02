package analytics

import (
	"context"
	"time"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
)

// RiskIndicatorReads serves the nine risk indicators the risk-indicators
// service lists: three with tables of their own and six roadmap signals.
// Reads that serve several indicators dispatch on the indicator key.
type RiskIndicatorReads struct {
	*SeasonalYearEndSpikeReads
	*DuplicatePlanCostsReads
	*UnitQuantityAnomaliesReads
	*RoadmapSignalReads
}

// RiskIndicatorReads returns the risk indicators' read adapter.
func (c *Client) RiskIndicatorReads() *RiskIndicatorReads {
	return &RiskIndicatorReads{
		SeasonalYearEndSpikeReads:  c.SeasonalYearEndSpikeReads(),
		DuplicatePlanCostsReads:    c.DuplicatePlanCostsReads(),
		UnitQuantityAnomaliesReads: c.UnitQuantityAnomaliesReads(),
		RoadmapSignalReads:         c.RoadmapSignalReads(),
	}
}

// ListYears returns the financial years in which the indicator has rows.
func (r *RiskIndicatorReads) ListYears(ctx context.Context, indicator string) ([]int32, error) {
	switch indicator {
	case indicatormodel.KeySeasonalYearEndSpike:
		return r.SeasonalYearEndSpikeReads.ListYears(ctx, indicator)
	case indicatormodel.KeyDuplicatePlanCosts:
		return r.DuplicatePlanCostsReads.ListYears(ctx, indicator)
	case indicatormodel.KeyUnitQuantityAnomalies:
		return r.UnitQuantityAnomaliesReads.ListYears(ctx, indicator)
	default:
		return r.RoadmapSignalReads.ListYears(ctx, indicator)
	}
}

// ListTradeMethods returns the trade methods the indicator's rows carry. A
// roadmap signal carries none.
func (r *RiskIndicatorReads) ListTradeMethods(ctx context.Context, indicator string) ([]string, error) {
	switch indicator {
	case indicatormodel.KeySeasonalYearEndSpike:
		return r.SeasonalYearEndSpikeReads.ListTradeMethods(ctx, indicator)
	case indicatormodel.KeyDuplicatePlanCosts:
		return r.DuplicatePlanCostsReads.ListTradeMethods(ctx, indicator)
	case indicatormodel.KeyUnitQuantityAnomalies:
		return r.UnitQuantityAnomaliesReads.ListTradeMethods(ctx, indicator)
	default:
		return []string{}, nil
	}
}

// LastUpdated returns when the build serving the indicator was published.
func (r *RiskIndicatorReads) LastUpdated(ctx context.Context, indicator string) (*time.Time, error) {
	switch indicator {
	case indicatormodel.KeySeasonalYearEndSpike:
		return r.SeasonalYearEndSpikeReads.LastUpdated(ctx, indicator)
	case indicatormodel.KeyDuplicatePlanCosts:
		return r.DuplicatePlanCostsReads.LastUpdated(ctx, indicator)
	case indicatormodel.KeyUnitQuantityAnomalies:
		return r.UnitQuantityAnomaliesReads.LastUpdated(ctx, indicator)
	default:
		return r.RoadmapSignalReads.LastUpdated(ctx, indicator)
	}
}
