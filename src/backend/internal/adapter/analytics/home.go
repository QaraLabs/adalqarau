package analytics

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// Projections of the home page and the visualizations. Each holds a handful
// of rows per year, so every read takes one page.
const (
	marketStatsTable              = "market_stats"
	marketTotalsTable             = "market_totals"
	tenderCompetitionTable        = "tender_competition"
	participantDistributionTable  = "participant_distribution"
	partnershipByTradeMethodTable = "partnership_by_trade_method"
	regionalTrendsTable           = "regional_trends"
	indicatorCountsByYearTable    = "indicator_counts_by_year"
	indicatorCountsByRegionTable  = "indicator_counts_by_region"

	// homeRowsLimit bounds a projection read: a few dozen trade methods over
	// at most a few dozen years.
	homeRowsLimit = maxPageSize
)

// HomeReads serves the projections of the home page and the visualizations
// from the analytics service. They are figures PostgreSQL shows to every caller, the counts of
// any region included, so they are read across all regions; a
// region-restricted summary narrows by region_id instead.
type HomeReads struct {
	client *Client
}

func (c *Client) HomeReads() *HomeReads {
	return &HomeReads{client: c}
}

// GetAnalyticsLastUpdatedAt returns when the build serving the projections
// was published, or nil when nothing has been published yet.
func (r *HomeReads) GetAnalyticsLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

func (r *HomeReads) GetMarketStatsByYear(ctx context.Context, fromYear, toYear int32) (*home.MarketStatsResult, error) {
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   marketStatsTable,
		Scope:   allRegions(),
		Where:   yearsBetween(fromYear, toYear),
		OrderBy: []*analyticsv1.Order{order("fin_year", false)},
		Page:    &analyticsv1.Page{Limit: homeRowsLimit},
	})
	if err != nil {
		return nil, err
	}
	result := &home.MarketStatsResult{Years: make([]home.MarketYearStats, 0, len(rows))}
	for _, row := range rows {
		year := home.MarketYearStats{
			Year:                 int32(row.integer("fin_year")),
			ContractCount:        row.integer("contract_count"),
			UniqueSuppliers:      row.integer("unique_suppliers"),
			UniqueCustomers:      row.integer("unique_customers"),
			Contracts10MCount:    row.integer("contracts_10m_count"),
			DirectContractsCount: row.integer("direct_contracts_count"),
			Items100KCount:       row.integer("items_100k_count"),
			UniquePairsCount:     row.integer("unique_pairs_count"),
		}
		result.Years = append(result.Years, year)
		result.TotalContracts += year.ContractCount
	}
	if len(result.Years) == 0 {
		return result, nil
	}
	// Organizations are counted once however many years they appear in, so
	// the totals come from their own table, not from the yearly counts. Its
	// rows are keyed by the years the data covers: the range asked for,
	// clipped to the years that have contracts (rows come back by year).
	first, last := result.Years[0].Year, result.Years[len(result.Years)-1].Year
	totals, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: marketTotalsTable,
		Scope: allRegions(),
		Where: []*analyticsv1.Clause{yearIs("from_year", first), yearIs("to_year", last)},
		Page:  &analyticsv1.Page{Limit: 1},
	})
	if err != nil {
		return nil, err
	}
	if len(totals) != 1 {
		return nil, fmt.Errorf("analytics: market totals for %d-%d: want one row, got %d", first, last, len(totals))
	}
	result.TotalSuppliers = totals[0].integer("unique_suppliers")
	result.TotalCustomers = totals[0].integer("unique_customers")
	return result, nil
}

func (r *HomeReads) GetTenderCompetitionByYear(
	ctx context.Context,
	fromYear, toYear int32,
	excludeDirectProcurement bool,
) ([]home.TenderCompetitionYearStats, error) {
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: tenderCompetitionTable,
		Scope: allRegions(),
		Where: append(yearsBetween(fromYear, toYear),
			anyOf(condition("exclude_direct_procurement", analyticsv1.Operator_OPERATOR_IN, flagValue(excludeDirectProcurement)))),
		OrderBy: []*analyticsv1.Order{order("fin_year", false)},
		Page:    &analyticsv1.Page{Limit: homeRowsLimit},
	})
	if err != nil {
		return nil, err
	}
	result := make([]home.TenderCompetitionYearStats, 0, len(rows))
	for _, row := range rows {
		result = append(result, home.TenderCompetitionYearStats{
			Year:            int32(row.integer("fin_year")),
			AvgParticipants: row.number("avg_participants"),
			TotalTenders:    row.integer("total_tenders"),
		})
	}
	return result, nil
}

// GetTenderParticipantDistribution ignores the year and the participant cap
// of the request, as PostgreSQL does: the distribution covers every year and
// its cap is a build parameter.
func (r *HomeReads) GetTenderParticipantDistribution(
	ctx context.Context,
	_ *int32,
	_ int32,
	excludeDirectProcurement bool,
) (*home.TenderParticipantDistributionResult, error) {
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: participantDistributionTable,
		Scope: allRegions(),
		Where: []*analyticsv1.Clause{
			anyOf(condition("exclude_direct_procurement", analyticsv1.Operator_OPERATOR_IN, flagValue(excludeDirectProcurement))),
		},
		OrderBy: []*analyticsv1.Order{order("participant_count", false)},
		Page:    &analyticsv1.Page{Limit: homeRowsLimit},
	})
	if err != nil {
		return nil, err
	}
	result := &home.TenderParticipantDistributionResult{
		Buckets: make([]home.ParticipantCountBucket, 0, len(rows)),
	}
	for _, row := range rows {
		result.Buckets = append(result.Buckets, home.ParticipantCountBucket{
			ParticipantCount: int32(row.integer("participant_count")),
			TenderCount:      row.integer("tender_count"),
			Label:            row.text("label"),
		})
		result.TotalTenders = row.integer("total_tenders")
	}
	return result, nil
}

func (r *HomeReads) GetPartnershipByTradeMethod(
	ctx context.Context,
	fromYear, toYear int32,
) (*home.PartnershipByTradeMethodResult, error) {
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   partnershipByTradeMethodTable,
		Scope:   allRegions(),
		Where:   yearsBetween(fromYear, toYear),
		OrderBy: []*analyticsv1.Order{order("trade_method", false), order("fin_year", false)},
		Page:    &analyticsv1.Page{Limit: homeRowsLimit},
	})
	if err != nil {
		return nil, err
	}
	positions := make(map[string]int)
	result := &home.PartnershipByTradeMethodResult{}
	for _, row := range rows {
		method := row.text("trade_method")
		position, seen := positions[method]
		if !seen {
			position = len(result.TradeMethods)
			positions[method] = position
			result.TradeMethods = append(result.TradeMethods, home.TradeMethodPartnershipData{TradeMethod: method})
			result.AvailableTradeMethods = append(result.AvailableTradeMethods, method)
		}
		data := &result.TradeMethods[position]
		if kk := row.text("trade_method_kk"); kk != "" {
			data.TradeMethodKk = kk
		}
		data.Years = append(data.Years, home.PartnershipYearData{
			Year:  int32(row.integer("fin_year")),
			Count: row.integer("pair_count"),
		})
	}
	return result, nil
}

// yearsBetween keeps the financial years from fromYear through toYear.
// Financial years are whole numbers, so the inclusive bounds of the request
// carry over unchanged.
func yearsBetween(fromYear, toYear int32) []*analyticsv1.Clause {
	return columnBetween("fin_year", fromYear, toYear)
}

// unknownRegionName is the name PostgreSQL stores for a region the regions
// table does not name (analyticsRegionNameFallback in the analytics
// repository).
const unknownRegionName = "Unknown"

// ErrQuadruplesNotServed means groups of four were asked for: The analytics service computes
// pairs and triples only.
var ErrQuadruplesNotServed = errors.New("analytics: joint bidders: groups of four are not computed")

// indicatorLabel returns the label the catalog gives an indicator.
func indicatorLabel(indicator string) string {
	definition, _ := indicatormodel.Lookup(indicator)
	return definition.Label
}

func yearIs(column string, year int32) *analyticsv1.Clause {
	return anyOf(condition(column, analyticsv1.Operator_OPERATOR_IN, integerValues([]int32{year})...))
}

// columnBetween keeps rows whose column is from fromYear through toYear.
func columnBetween(column string, fromYear, toYear int32) []*analyticsv1.Clause {
	return []*analyticsv1.Clause{
		anyOf(condition(column, analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, integerValues([]int32{fromYear})...)),
		anyOf(condition(column, analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL, integerValues([]int32{toYear})...)),
	}
}

// signalCounts returns the signals of each indicator in a year: the country's
// when regionIDs is empty, otherwise the sum over those regions. Either read
// holds at most one row per indicator and region.
//
// A direct-award signal has a count in every region of its contracts, and a
// shared-contacts signal in every region of its supplier's contracts, so the
// sum over several regions would repeat them. They are counted from their own
// tables then.
func (r *HomeReads) signalCounts(ctx context.Context, year int32, regionIDs []int32) (map[string]int64, error) {
	request := &analyticsv1.QueryRequest{
		Table:   indicatorCountsByYearTable,
		Scope:   allRegions(),
		Where:   []*analyticsv1.Clause{yearIs("year", year)},
		Columns: []string{"indicator", "signal_count"},
		Page:    &analyticsv1.Page{Limit: homeRowsLimit},
	}
	if len(regionIDs) > 0 {
		request.Table = indicatorCountsByRegionTable
		request.Where = append(request.Where,
			anyOf(condition("region_id", analyticsv1.Operator_OPERATOR_IN, integerValues(regionIDs)...)))
	}
	rows, err := r.client.queryRows(ctx, request)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.text("indicator")] += row.integer("signal_count")
	}
	if len(regionIDs) > 1 {
		scope := &analyticsv1.Scope{Regions: &analyticsv1.Scope_Allowed{Allowed: &analyticsv1.RegionList{RegionIds: regionIDs}}}
		signals, countErr := r.client.query(ctx, &analyticsv1.QueryRequest{
			Table:     indicatormodel.KeyDirectAwardConcentration,
			Scope:     scope,
			Where:     []*analyticsv1.Clause{yearIs("fin_year", year)},
			Columns:   []string{"id"},
			Page:      &analyticsv1.Page{Limit: 1},
			WithTotal: true,
		})
		if countErr != nil {
			return nil, countErr
		}
		counts[indicatormodel.DirectAwardConcentration] = int64(signals.total)

		contacts, countErr := r.client.aggregate(ctx, &analyticsv1.AggregateRequest{
			Table: "shared_supplier_contact_dimensions",
			Scope: scope,
			Where: []*analyticsv1.Clause{
				yearIs("year", year),
				anyOf(condition("supplier_present", analyticsv1.Operator_OPERATOR_IN, flagValue(true))),
			},
			GroupBy: []string{"year"},
			Measures: []*analyticsv1.Measure{{
				Name: "signals", Function: analyticsv1.AggregateFunction_AGGREGATE_FUNCTION_COUNT_DISTINCT,
				Columns: []string{"id"},
			}},
			Page: &analyticsv1.Page{Limit: 1},
		})
		if countErr != nil {
			return nil, countErr
		}
		counts[indicatormodel.SharedSupplierContacts] = 0
		for _, row := range contacts.records {
			counts[indicatormodel.SharedSupplierContacts] = row.integer("signals")
		}
	}
	return counts, nil
}

// GetIndicatorsSummary returns the signals of each overview indicator in a
// year within the regions the caller may read. An indicator's last update is
// the publication of the build when the build has any signal of it, as
// PostgreSQL has a time only for indicators with a counted year.
func (r *HomeReads) GetIndicatorsSummary(
	ctx context.Context,
	regions region.Regions,
	year int32,
) ([]home.IndicatorSummary, error) {
	regionIDs, _ := regions.AccessFilterInt32s()
	var (
		counts  map[string]int64
		counted result
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		counts, err = r.signalCounts(gctx, year, regionIDs)
		return err
	})
	g.Go(func() error {
		var err error
		counted, err = r.client.query(gctx, &analyticsv1.QueryRequest{
			Table:    indicatorCountsByYearTable,
			Scope:    allRegions(),
			Columns:  []string{"indicator"},
			Distinct: true,
			Page:     &analyticsv1.Page{Limit: homeRowsLimit},
		})
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}
	hasSignals := make(map[string]bool, len(counted.records))
	for _, row := range counted.records {
		hasSignals[row.text("indicator")] = true
	}

	definitions := home.DashboardIndicators()
	result := make([]home.IndicatorSummary, 0, len(definitions))
	for _, definition := range definitions {
		summary := home.IndicatorSummary{
			Indicator: definition.Indicator, Label: definition.Label,
			Route: definition.Route, Total: counts[definition.Indicator],
		}
		if hasSignals[definition.Indicator] {
			summary.LastUpdated = counted.publishedAt
		}
		result = append(result, summary)
	}
	return result, nil
}

// GetVisualizationIndicatorsSummary returns the country's signals of every
// catalog indicator in a year, in catalog order.
func (r *HomeReads) GetVisualizationIndicatorsSummary(
	ctx context.Context,
	year int32,
) ([]home.IndicatorSummary, error) {
	counts, err := r.signalCounts(ctx, year, nil)
	if err != nil {
		return nil, err
	}
	definitions := home.IndicatorCatalog()
	result := make([]home.IndicatorSummary, 0, len(definitions))
	for _, definition := range definitions {
		result = append(result, home.IndicatorSummary{
			Indicator: definition.Indicator, Label: definition.Label, Total: counts[definition.Indicator],
		})
	}
	return result, nil
}

// GetAvailableYears returns the years with contract-sum-increase signals,
// newest first. A year without signals has no row.
func (r *HomeReads) GetAvailableYears(ctx context.Context) ([]int32, error) {
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: indicatorCountsByYearTable,
		Scope: allRegions(),
		Where: []*analyticsv1.Clause{
			anyOf(condition("indicator", analyticsv1.Operator_OPERATOR_IN, textValues(home.IndicatorContractSumIncrease)...)),
			anyOf(condition("year", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int32{0})...)),
		},
		Columns: []string{"year"},
		OrderBy: []*analyticsv1.Order{order("year", true)},
		Page:    &analyticsv1.Page{Limit: homeRowsLimit},
	})
	if err != nil {
		return nil, err
	}
	years := make([]int32, 0, len(rows))
	for _, row := range rows {
		years = append(years, int32(row.integer("year")))
	}
	return years, nil
}

// yearlyIndicators reads the country's signals per indicator and year and
// groups them by indicator. Indicators come in identifier order, as
// PostgreSQL sorts them, and only years with signals appear.
func (r *HomeReads) yearlyIndicators(ctx context.Context, where []*analyticsv1.Clause) ([]home.IndicatorYearData, error) {
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   indicatorCountsByYearTable,
		Scope:   allRegions(),
		Where:   where,
		OrderBy: []*analyticsv1.Order{order("indicator", false), order("year", false)},
		Page:    &analyticsv1.Page{Limit: homeRowsLimit},
	})
	if err != nil {
		return nil, err
	}
	var result []home.IndicatorYearData
	for _, row := range rows {
		indicator := row.text("indicator")
		if len(result) == 0 || result[len(result)-1].Indicator != indicator {
			result = append(result, home.IndicatorYearData{Indicator: indicator, Label: indicatorLabel(indicator)})
		}
		last := &result[len(result)-1]
		last.Years = append(last.Years, home.YearCount{Year: int32(row.integer("year")), Count: row.integer("signal_count")})
	}
	return result, nil
}

// GetIndicatorsByYear returns the country's signals of every indicator per
// year from fromYear through toYear, or nil when there are none.
func (r *HomeReads) GetIndicatorsByYear(ctx context.Context, fromYear, toYear int32) ([]home.IndicatorYearData, error) {
	return r.yearlyIndicators(ctx, columnBetween("year", fromYear, toYear))
}

// GetProtectedIndicatorsByYear returns the yearly signals of the indicators
// behind an admin feature that the caller may read, in catalog order.
func (r *HomeReads) GetProtectedIndicatorsByYear(
	ctx context.Context,
	fromYear, toYear int32,
	allowedIndicatorIDs []string,
) ([]home.IndicatorYearData, error) {
	var protected []string
	for _, definition := range indicatormodel.Catalog() {
		if definition.Access == indicatormodel.AccessAdminFeature && slices.Contains(allowedIndicatorIDs, definition.Indicator) {
			protected = append(protected, definition.Indicator)
		}
	}
	result := make([]home.IndicatorYearData, 0, len(protected))
	if len(protected) == 0 {
		return result, nil
	}
	where := append(columnBetween("year", fromYear, toYear),
		anyOf(condition("indicator", analyticsv1.Operator_OPERATOR_IN, textValues(protected...)...)))
	byIndicator, err := r.yearlyIndicators(ctx, where)
	if err != nil {
		return nil, err
	}
	for _, indicator := range protected {
		position := slices.IndexFunc(byIndicator, func(data home.IndicatorYearData) bool { return data.Indicator == indicator })
		if position >= 0 {
			result = append(result, byIndicator[position])
		}
	}
	return result, nil
}

// regionalTrend is one region's market statistics in one year.
type regionalTrend struct {
	contracts, contracts10M, directContracts, items100K, uniquePairs int64
}

func regionalTrendOf(row record) regionalTrend {
	return regionalTrend{
		contracts:       row.integer("contracts_count"),
		contracts10M:    row.integer("contracts_10m_count"),
		directContracts: row.integer("direct_contracts_count"),
		items100K:       row.integer("items_100k_count"),
		uniquePairs:     row.integer("unique_pairs_count"),
	}
}

// GetIndicatorsByRegion returns, for the regional map, the signals of each
// indicator and the market statistics of every region in a year. regions
// are the regions of the regions table with their names, which PostgreSQL
// keeps.
//
// The shape is PostgreSQL's, which has two paths:
//   - For a year its projection covers, from the first financial year
//     through the current one, every named region is listed with the
//     indicators of the nightly computation, zeros included, and the roadmap
//     signals where there are any. A region only roadmap signals name, such
//     as 0 for contracts without a region, is listed with those alone, under
//     the fallback name and without statistics. Indicators are in identifier
//     order.
//   - For any other year every region is listed with every indicator in
//     catalog order and only its contract count, all of them zero.
//
// Both reads hold at most one row per indicator and region of the year.
func (r *HomeReads) GetIndicatorsByRegion(
	ctx context.Context,
	year int32,
	regions []home.RegionName,
) ([]home.RegionIndicatorData, error) {
	var (
		countRows []record
		trendRows []record
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		countRows, err = r.client.queryRows(gctx, &analyticsv1.QueryRequest{
			Table:   indicatorCountsByRegionTable,
			Scope:   allRegions(),
			Where:   []*analyticsv1.Clause{yearIs("year", year)},
			Columns: []string{"indicator", "region_id", "signal_count"},
			Page:    &analyticsv1.Page{Limit: homeRowsLimit},
		})
		return err
	})
	g.Go(func() error {
		var err error
		trendRows, err = r.client.queryRows(gctx, &analyticsv1.QueryRequest{
			Table: regionalTrendsTable,
			Scope: allRegions(),
			Where: []*analyticsv1.Clause{yearIs("fin_year", year)},
			Page:  &analyticsv1.Page{Limit: homeRowsLimit},
		})
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}
	counts := make(map[int32]map[string]int64)
	for _, row := range countRows {
		regionID := int32(row.integer("region_id"))
		if counts[regionID] == nil {
			counts[regionID] = make(map[string]int64)
		}
		counts[regionID][row.text("indicator")] = row.integer("signal_count")
	}
	trends := make(map[int32]regionalTrend, len(trendRows))
	for _, row := range trendRows {
		trends[int32(row.integer("region_id"))] = regionalTrendOf(row)
	}

	currentYear := int32(time.Now().In(calendarZone).Year())
	if year < contract.MinFinYear || year > currentYear {
		return regionsOutsideProjection(regions, counts, trends), nil
	}
	return regionsInProjection(regions, counts, trends), nil
}

func regionsInProjection(
	regions []home.RegionName,
	counts map[int32]map[string]int64,
	trends map[int32]regionalTrend,
) []home.RegionIndicatorData {
	names := make(map[int32]string, len(regions))
	for _, named := range regions {
		if named.Name != "" {
			names[named.ID] = named.Name
		}
	}
	regionIDs := make([]int32, 0, len(names)+1)
	for regionID := range names {
		regionIDs = append(regionIDs, regionID)
	}
	for regionID := range counts {
		if _, named := names[regionID]; !named {
			regionIDs = append(regionIDs, regionID)
		}
	}
	slices.Sort(regionIDs)

	definitions := home.IndicatorCatalog()
	slices.SortFunc(definitions, func(a, b indicatormodel.Definition) int {
		switch {
		case a.Indicator < b.Indicator:
			return -1
		case a.Indicator > b.Indicator:
			return 1
		}
		return 0
	})
	result := make([]home.RegionIndicatorData, 0, len(regionIDs))
	for _, regionID := range regionIDs {
		name, named := names[regionID]
		data := home.RegionIndicatorData{RegionID: regionID, RegionName: name}
		if named {
			trend := trends[regionID]
			data.TotalContracts, data.Contracts10MCount = trend.contracts, trend.contracts10M
			data.DirectContractsCount, data.Items100KCount = trend.directContracts, trend.items100K
			data.UniquePairsCount = trend.uniquePairs
		} else {
			data.RegionName = unknownRegionName
		}
		for _, definition := range definitions {
			count := counts[regionID][definition.Indicator]
			// The nightly computation (the task indicators) stores every
			// named region, zeros included; the roadmap signals are stored
			// where they occur, in any region.
			if definition.Task && named || !definition.Task && count > 0 {
				data.Indicators = append(data.Indicators, home.IndicatorCount{
					Indicator: definition.Indicator, Label: definition.Label, Count: count,
				})
			}
		}
		if len(data.Indicators) > 0 {
			result = append(result, data)
		}
	}
	return result
}

func regionsOutsideProjection(
	regions []home.RegionName,
	counts map[int32]map[string]int64,
	trends map[int32]regionalTrend,
) []home.RegionIndicatorData {
	definitions := home.IndicatorCatalog()
	result := make([]home.RegionIndicatorData, 0, len(regions))
	for _, named := range regions {
		data := home.RegionIndicatorData{
			RegionID: named.ID, RegionName: named.Name,
			Indicators:     make([]home.IndicatorCount, 0, len(definitions)),
			TotalContracts: trends[named.ID].contracts,
		}
		for _, definition := range definitions {
			data.Indicators = append(data.Indicators, home.IndicatorCount{
				Indicator: definition.Indicator, Label: definition.Label, Count: counts[named.ID][definition.Indicator],
			})
		}
		result = append(result, data)
	}
	return result
}

// GetHighRiskCobiddersByYear counts, per year from fromYear through toYear,
// the pairs, or the triples when participantCount asks for them, whose
// largest share of joint tenders reaches threshold percent (70 when not
// set). Years without such a group are left out. Every region counts, as in
// PostgreSQL.
//
// A group's count is the total of a query, so no group is read: one query
// finds the years and one per year counts.
func (r *HomeReads) GetHighRiskCobiddersByYear(
	ctx context.Context,
	fromYear, toYear int32,
	threshold float64,
	participantCount int32,
) ([]home.HighRiskCobiddersYearStats, error) {
	if participantCount == analysis.ParticipantCountQuadruples {
		return nil, ErrQuadruplesNotServed
	}
	if threshold <= 0 {
		threshold = 70
	}
	table := jointBiddersPairsTable
	if participantCount == analysis.ParticipantCountTriples {
		table = jointBiddersTriplesTable
	}
	where := append(columnBetween("year", fromYear, toYear),
		anyOf(condition("max_percentage", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, numberValues(threshold)...)))
	years, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:    table,
		Scope:    allRegions(),
		Where:    where,
		Columns:  []string{"year"},
		Distinct: true,
		OrderBy:  []*analyticsv1.Order{order("year", false)},
		Page:     &analyticsv1.Page{Limit: homeRowsLimit},
	})
	if err != nil {
		return nil, err
	}
	result := make([]home.HighRiskCobiddersYearStats, len(years))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(6)
	for idx, row := range years {
		year := int32(row.integer("year"))
		g.Go(func() error {
			counted, countErr := r.client.query(gctx, &analyticsv1.QueryRequest{
				Table:     table,
				Scope:     allRegions(),
				Where:     append(slices.Clone(where), yearIs("year", year)),
				WithTotal: true,
			})
			if countErr != nil {
				return countErr
			}
			result[idx] = home.HighRiskCobiddersYearStats{Year: year, PairCount: int64(counted.total)}
			return nil
		})
	}
	if err = g.Wait(); err != nil {
		return nil, err
	}
	return result, nil
}

// GetIndicatorsByYearAndRegion returns one region's signals per indicator
// and year, the indicators in catalog order and only years with signals, and
// its market statistics per year. Every caller may read every region, as in
// PostgreSQL.
func (r *HomeReads) GetIndicatorsByYearAndRegion(
	ctx context.Context,
	regionID int32,
	fromYear, toYear int32,
) (*home.RegionalTrendsResult, error) {
	inRegion := anyOf(condition("region_id", analyticsv1.Operator_OPERATOR_IN, integerValues([]int32{regionID})...))
	var (
		countRows []record
		trendRows []record
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		countRows, err = r.client.queryRows(gctx, &analyticsv1.QueryRequest{
			Table:   indicatorCountsByRegionTable,
			Scope:   allRegions(),
			Where:   append(columnBetween("year", fromYear, toYear), inRegion),
			OrderBy: []*analyticsv1.Order{order("indicator", false), order("year", false)},
			Page:    &analyticsv1.Page{Limit: homeRowsLimit},
		})
		return err
	})
	g.Go(func() error {
		var err error
		trendRows, err = r.client.queryRows(gctx, &analyticsv1.QueryRequest{
			Table:   regionalTrendsTable,
			Scope:   allRegions(),
			Where:   append(columnBetween("fin_year", fromYear, toYear), inRegion),
			OrderBy: []*analyticsv1.Order{order("fin_year", false)},
			Page:    &analyticsv1.Page{Limit: homeRowsLimit},
		})
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}
	years := make(map[string][]home.YearCount)
	for _, row := range countRows {
		indicator := row.text("indicator")
		years[indicator] = append(years[indicator],
			home.YearCount{Year: int32(row.integer("year")), Count: row.integer("signal_count")})
	}
	result := &home.RegionalTrendsResult{
		RegionID: regionID, RegionName: region.NameByID(regionID),
		Indicators:      []home.IndicatorYearData{},
		ContractsByYear: []home.YearCount{}, Contracts10MByYears: []home.YearCount{},
		DirectContractsByYears: []home.YearCount{}, Items100KByYears: []home.YearCount{},
		UniquePairsByYears: []home.YearCount{},
	}
	for _, definition := range home.IndicatorCatalog() {
		if counted, ok := years[definition.Indicator]; ok {
			result.Indicators = append(result.Indicators,
				home.IndicatorYearData{Indicator: definition.Indicator, Label: definition.Label, Years: counted})
		}
	}

	for _, row := range trendRows {
		year, trend := int32(row.integer("fin_year")), regionalTrendOf(row)
		result.ContractsByYear = append(result.ContractsByYear, home.YearCount{Year: year, Count: trend.contracts})
		result.Contracts10MByYears = append(result.Contracts10MByYears, home.YearCount{Year: year, Count: trend.contracts10M})
		result.DirectContractsByYears = append(result.DirectContractsByYears, home.YearCount{Year: year, Count: trend.directContracts})
		result.Items100KByYears = append(result.Items100KByYears, home.YearCount{Year: year, Count: trend.items100K})
		result.UniquePairsByYears = append(result.UniquePairsByYears, home.YearCount{Year: year, Count: trend.uniquePairs})
	}
	return result, nil
}
