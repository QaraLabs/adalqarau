package companyindicators

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"

	"github.com/jackc/pgx/v5"
)

// companyIndicatorCountsRow is the model's counts under the name the
// queries of this package use.
type companyIndicatorCountsRow = company_indicators.SignalCounts

func (r *Repository) GetCompanyIndicatorsSummary(
	ctx context.Context,
	bin string,
	year int32,
) (*company_indicators.IndicatorSummary, error) {
	const op = "company_indicators.Repository.GetCompanyIndicatorsSummary"

	cacheKey := fmt.Sprintf("%s:%t:%v", companyIndicatorsSummaryCacheKey(bin, year), companyHasAllRegions(ctx), companyRegionIDs(ctx))
	if summary := r.cachedCompanyIndicatorsSummary(cacheKey); summary != nil {
		return summary, nil
	}

	var aggregate companyIndicatorCountsRow
	var yearly []companyIndicatorCountsRow
	var err error
	if companyHasAllRegions(ctx) {
		aggregate, err = r.getCompanyIndicatorAggregateCounts(ctx, bin)
		if err != nil {
			return nil, fmt.Errorf("%s: aggregate: %w", op, err)
		}
		yearly, err = r.getCompanyIndicatorYearlyCounts(ctx, bin)
		if err != nil {
			return nil, fmt.Errorf("%s: yearly: %w", op, err)
		}
		_, activeYearly, activeErr := r.getActiveStandaloneIndicatorCounts(ctx, bin)
		if activeErr != nil {
			return nil, fmt.Errorf("%s: standalone: %w", op, activeErr)
		}
		yearly = mergeActiveStandaloneYearlyCounts(yearly, activeYearly)
	} else {
		aggregate, yearly, err = r.regionalCompanyIndicatorCounts(ctx, bin)
		if err != nil {
			return nil, fmt.Errorf("%s: regional counts: %w", op, err)
		}
	}
	summary := company_indicators.NewIndicatorSummary(aggregate, yearly, year)
	r.setCompanyIndicatorsSummaryCache(cacheKey, summary)

	return summary, nil
}

func companyIndicatorsSummaryCacheKey(
	bin string,
	year int32,
) string {
	return fmt.Sprintf("%s:%d", bin, year)
}

func (r *Repository) cachedCompanyIndicatorsSummary(
	key string,
) *company_indicators.IndicatorSummary {
	r.summaryCacheMu.RLock()
	cached, ok := r.summaryCache[key]
	r.summaryCacheMu.RUnlock()
	if !ok || time.Now().After(cached.expiresAt) {
		return nil
	}

	return cached.summary
}

func (r *Repository) setCompanyIndicatorsSummaryCache(
	key string,
	summary *company_indicators.IndicatorSummary,
) {
	r.summaryCacheMu.Lock()
	if r.summaryCache == nil {
		r.summaryCache = make(map[string]cachedIndicatorSummary)
	}
	r.summaryCache[key] = cachedIndicatorSummary{
		summary:   summary,
		expiresAt: time.Now().Add(indicatorSummaryCacheTTL),
	}
	r.summaryCacheMu.Unlock()
}

func (r *Repository) getCompanyIndicatorAggregateCounts(
	ctx context.Context,
	bin string,
) (companyIndicatorCountsRow, error) {
	row, err := r.queries.GetCompanyIndicatorAggregateCounts(ctx, bin)
	if errors.Is(err, pgx.ErrNoRows) {
		return companyIndicatorCountsRow{}, nil
	}
	if err != nil {
		return companyIndicatorCountsRow{}, err
	}

	return companyIndicatorCountsRowFromAggregate(row), nil
}

func (r *Repository) getCompanyIndicatorYearlyCounts(
	ctx context.Context,
	bin string,
) ([]companyIndicatorCountsRow, error) {
	rows, err := r.queries.ListCompanyIndicatorYearlyCounts(ctx, bin)
	if err != nil {
		return nil, err
	}

	counts := make([]companyIndicatorCountsRow, 0, len(rows))
	for _, row := range rows {
		counts = append(counts, companyIndicatorCountsRowFromYearly(row))
	}

	return counts, nil
}

func companyIndicatorCountsRowFromAggregate(
	row db.GetCompanyIndicatorAggregateCountsRow,
) companyIndicatorCountsRow {
	return companyIndicatorCountsRow{
		ContractSumIncrease:        row.ContractSumIncrease,
		PartnershipIntensity:       row.PartnershipIntensity,
		AcceleratedPayments:        row.AcceleratedPayments,
		SuperDumping:               row.SuperDumping,
		MinimalDumping:             row.MinimalDumping,
		JointBidders:               row.JointBidders,
		JointBiddersPairs:          row.JointBiddersPairs,
		JointBiddersTriples:        row.JointBiddersTriples,
		AnomalousPrices:            row.AnomalousPrices,
		ContractFragmentation:      row.ContractFragmentation,
		SeasonalYearEndSpike:       row.SeasonalYearEndSpike,
		DuplicatePlanCosts:         row.DuplicatePlanCosts,
		UnitQuantityAnomalies:      row.UnitQuantityAnomalies,
		DirectAwardConcentration:   row.DirectAwardConcentration,
		RepeatedNeed:               row.RepeatedNeed,
		MultiSupplierFragmentation: row.MultiSupplierFragmentation,
		PaymentWithoutAct:          row.PaymentWithoutAct,
		SharedSupplierContacts:     row.SharedSupplierContacts,
		AnomalousPrepayment:        row.AnomalousPrepayment,
		TotalCount:                 row.TotalCount,
	}
}

func companyIndicatorCountsRowFromYearly(
	row db.ListCompanyIndicatorYearlyCountsRow,
) companyIndicatorCountsRow {
	return companyIndicatorCountsRow{
		Year:                  row.Year,
		ContractSumIncrease:   row.ContractSumIncrease,
		PartnershipIntensity:  row.PartnershipIntensity,
		AcceleratedPayments:   row.AcceleratedPayments,
		SuperDumping:          row.SuperDumping,
		MinimalDumping:        row.MinimalDumping,
		JointBidders:          row.JointBidders,
		JointBiddersPairs:     row.JointBiddersPairs,
		JointBiddersTriples:   row.JointBiddersTriples,
		AnomalousPrices:       row.AnomalousPrices,
		ContractFragmentation: row.ContractFragmentation,
		TotalCount:            row.TotalCount,
	}
}

func addActiveStandalone(r *companyIndicatorCountsRow,
	active companyIndicatorCountsRow,
) {
	r.SeasonalYearEndSpike += active.SeasonalYearEndSpike
	r.DuplicatePlanCosts += active.DuplicatePlanCosts
	r.UnitQuantityAnomalies += active.UnitQuantityAnomalies
	r.DirectAwardConcentration += active.DirectAwardConcentration
	r.RepeatedNeed += active.RepeatedNeed
	r.MultiSupplierFragmentation += active.MultiSupplierFragmentation
	r.PaymentWithoutAct += active.PaymentWithoutAct
	r.SharedSupplierContacts += active.SharedSupplierContacts
	r.AnomalousPrepayment += active.AnomalousPrepayment
	r.TotalCount += active.TotalCount
}

func mergeActiveStandaloneYearlyCounts(
	yearly []companyIndicatorCountsRow,
	activeYearly map[int32]companyIndicatorCountsRow,
) []companyIndicatorCountsRow {
	for year, active := range activeYearly {
		found := false
		for idx := range yearly {
			if yearly[idx].Year != year {
				continue
			}
			addActiveStandalone(&yearly[idx], active)
			found = true
			break
		}
		if !found {
			yearly = append(yearly, companyIndicatorCountsRow{Year: year})
			addActiveStandalone(&yearly[len(yearly)-1], active)
		}
	}
	sort.Slice(yearly, func(i, j int) bool {
		return yearly[i].Year > yearly[j].Year
	})
	return yearly
}
