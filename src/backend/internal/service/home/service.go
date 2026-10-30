package home

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/samber/lo"

	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

const (
	indicatorsSummaryCacheTTL              = 2 * time.Minute
	visualizationSummaryCacheMaxEntries    = 32
	visualizationIndicatorsSummaryCacheTTL = 2 * time.Minute
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	GetIndicatorsSummary(
		ctx context.Context,
		regions region.Regions,
		year int32,
	) ([]homemodel.IndicatorSummary, error)
	GetVisualizationIndicatorsSummary(
		ctx context.Context,
		year int32,
	) ([]homemodel.IndicatorSummary, error)
	GetAvailableYears(ctx context.Context) ([]int32, error)
	GetIndicatorsByYear(
		ctx context.Context,
		fromYear, toYear int32,
	) ([]homemodel.IndicatorYearData, error)
	GetProtectedIndicatorsByYear(
		ctx context.Context,
		fromYear, toYear int32,
		allowedIndicatorIDs []string,
	) ([]homemodel.IndicatorYearData, error)
	GetIndicatorsByRegion(
		ctx context.Context,
		year int32,
		regions []homemodel.RegionName,
	) ([]homemodel.RegionIndicatorData, error)
	GetMarketStatsByYear(
		ctx context.Context,
		fromYear, toYear int32,
	) (*homemodel.MarketStatsResult, error)
	GetTenderCompetitionByYear(
		ctx context.Context,
		fromYear, toYear int32,
		excludeDirectProcurement bool,
	) ([]homemodel.TenderCompetitionYearStats, error)
	GetTenderParticipantDistribution(
		ctx context.Context,
		year *int32,
		maxParticipants int32,
		excludeDirectProcurement bool,
	) (*homemodel.TenderParticipantDistributionResult, error)
	GetHighRiskCobiddersByYear(
		ctx context.Context,
		fromYear, toYear int32,
		threshold float64,
		participantCount int32,
	) ([]homemodel.HighRiskCobiddersYearStats, error)
	GetPartnershipByTradeMethod(
		ctx context.Context,
		fromYear, toYear int32,
	) (*homemodel.PartnershipByTradeMethodResult, error)
	GetIndicatorsByYearAndRegion(
		ctx context.Context,
		regionID int32,
		fromYear, toYear int32,
	) (*homemodel.RegionalTrendsResult, error)
	GetAnalyticsLastUpdatedAt(ctx context.Context) (*time.Time, error)
	GetPartnershipGraphEdges(
		ctx context.Context,
		filter homemodel.CompanyGraphFilter,
	) ([]homemodel.CompanyGraphEdge, error)
	GetJointBiddersGraphEdges(
		ctx context.Context,
		filter homemodel.CompanyGraphFilter,
	) ([]homemodel.CompanyGraphEdge, error)
}

// NameRepository names regions and companies from the procurement facts.
//
//go:generate minimock -i NameRepository -o ./mocks -s "_mock.go"
type NameRepository interface {
	ListRegions(ctx context.Context) ([]homemodel.RegionName, error)
	GetCompanyNames(
		ctx context.Context,
		bins []string,
	) (map[string]string, error)
}

// Service provides business logic for home/dashboard functionality.
type Service struct {
	repo                      Repository
	names                     NameRepository
	cache                     *cache.Cache
	indicatorsSummaryCache    map[string]cachedIndicatorsSummary
	indicatorsSummaryMu       sync.RWMutex
	visualizationSummaryCache map[int32]cachedVisualizationSummary
	visualizationSummaryMu    sync.RWMutex
}

type cachedIndicatorsSummary struct {
	result    *GetIndicatorsSummaryResult
	expiresAt time.Time
}

type cachedVisualizationSummary struct {
	result    []IndicatorSummary
	expiresAt time.Time
}

// NewService creates a new home service instance.
func NewService(repo Repository, names NameRepository, cache *cache.Cache) *Service {
	return &Service{
		repo:                      repo,
		names:                     names,
		cache:                     cache,
		indicatorsSummaryCache:    make(map[string]cachedIndicatorsSummary),
		visualizationSummaryCache: make(map[int32]cachedVisualizationSummary),
	}
}

func (s *Service) GetAnalyticsLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "home.Service.GetAnalyticsLastUpdatedAt"

	lastUpdatedAt, err := s.repo.GetAnalyticsLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return lastUpdatedAt, nil
}

// IndicatorSummary represents summary data for an indicator.
type IndicatorSummary struct {
	Indicator   string
	Label       string
	Route       string
	Total       int64
	LastUpdated *time.Time
}

type GetIndicatorsSummaryResult struct {
	Indicators     []IndicatorSummary
	AvailableYears []int32
}

// GetIndicatorsSummary returns status counts for all indicators.
func (s *Service) GetIndicatorsSummary(
	ctx context.Context,
	regions region.Regions,
	year int32,
) (*GetIndicatorsSummaryResult, error) {
	const op = "home.Service.GetIndicatorsSummary"

	cacheKey := indicatorsSummaryCacheKey(regions, year)
	if result := s.getCachedIndicatorsSummary(cacheKey); result != nil {
		return result, nil
	}
	if result := s.getPersistentIndicatorsSummary(ctx, cacheKey); result != nil {
		s.setCachedIndicatorsSummary(cacheKey, result)
		return result, nil
	}

	var (
		summaries  []homemodel.IndicatorSummary
		years      []int32
		summaryErr error
		yearsErr   error
		wg         sync.WaitGroup
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		summaries, summaryErr = s.repo.GetIndicatorsSummary(ctx, regions, year)
	}()
	go func() {
		defer wg.Done()
		years, yearsErr = s.repo.GetAvailableYears(ctx)
	}()
	wg.Wait()

	if summaryErr != nil {
		return nil, fmt.Errorf("%s: %w", op, summaryErr)
	}

	if yearsErr != nil {
		years = []int32{}
	}

	result := &GetIndicatorsSummaryResult{
		Indicators: lo.Map(
			summaries,
			func(summary homemodel.IndicatorSummary, _ int) IndicatorSummary {
				return IndicatorSummary{
					Indicator:   summary.Indicator,
					Label:       summary.Label,
					Route:       summary.Route,
					Total:       summary.Total,
					LastUpdated: summary.LastUpdated,
				}
			},
		),
		AvailableYears: years,
	}
	s.setCachedIndicatorsSummary(cacheKey, result)
	s.cache.Set(ctx, cacheKey, result)

	return result, nil
}

func (s *Service) GetVisualizationIndicatorsSummary(
	ctx context.Context,
	year int32,
) ([]IndicatorSummary, error) {
	const op = "home.Service.GetVisualizationIndicatorsSummary"
	if result := s.getCachedVisualizationSummary(year); result != nil {
		return result, nil
	}

	summaries, err := s.repo.GetVisualizationIndicatorsSummary(ctx, year)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := lo.Map(
		summaries,
		func(summary homemodel.IndicatorSummary, _ int) IndicatorSummary {
			return IndicatorSummary{
				Indicator: summary.Indicator,
				Label:     summary.Label,
				Total:     summary.Total,
			}
		},
	)
	s.setCachedVisualizationSummary(year, result)
	return cloneIndicatorSummaries(result), nil
}

func (s *Service) getCachedVisualizationSummary(year int32) []IndicatorSummary {
	s.visualizationSummaryMu.RLock()
	cached, ok := s.visualizationSummaryCache[year]
	s.visualizationSummaryMu.RUnlock()
	if !ok || time.Now().After(cached.expiresAt) {
		return nil
	}
	return cloneIndicatorSummaries(cached.result)
}

func (s *Service) setCachedVisualizationSummary(year int32, result []IndicatorSummary) {
	s.visualizationSummaryMu.Lock()
	defer s.visualizationSummaryMu.Unlock()

	if len(s.visualizationSummaryCache) >= visualizationSummaryCacheMaxEntries {
		var oldestYear int32
		var oldestExpiry time.Time
		for cachedYear, cached := range s.visualizationSummaryCache {
			if oldestExpiry.IsZero() || cached.expiresAt.Before(oldestExpiry) {
				oldestYear = cachedYear
				oldestExpiry = cached.expiresAt
			}
		}
		delete(s.visualizationSummaryCache, oldestYear)
	}

	s.visualizationSummaryCache[year] = cachedVisualizationSummary{
		result:    cloneIndicatorSummaries(result),
		expiresAt: time.Now().Add(visualizationIndicatorsSummaryCacheTTL),
	}
}

func cloneIndicatorSummaries(values []IndicatorSummary) []IndicatorSummary {
	return append([]IndicatorSummary(nil), values...)
}

func (s *Service) InvalidateIndicatorSummaries() {
	s.indicatorsSummaryMu.Lock()
	clear(s.indicatorsSummaryCache)
	s.indicatorsSummaryMu.Unlock()

	s.visualizationSummaryMu.Lock()
	clear(s.visualizationSummaryCache)
	s.visualizationSummaryMu.Unlock()
}

func indicatorsSummaryCacheKey(regions region.Regions, year int32) string {
	regionIDs, _ := regions.AccessFilterInt32s()
	return cache.GenerateKey("home:indicators_summary:v2", struct {
		Year    int32
		Regions []int32
	}{
		Year:    year,
		Regions: regionIDs,
	})
}

func (s *Service) getCachedIndicatorsSummary(key string) *GetIndicatorsSummaryResult {
	s.indicatorsSummaryMu.RLock()
	cached, ok := s.indicatorsSummaryCache[key]
	s.indicatorsSummaryMu.RUnlock()
	if !ok || time.Now().After(cached.expiresAt) {
		return nil
	}

	return cloneIndicatorsSummaryResult(cached.result)
}

func (s *Service) getPersistentIndicatorsSummary(
	ctx context.Context,
	key string,
) *GetIndicatorsSummaryResult {
	var result GetIndicatorsSummaryResult
	if s.cache.Get(ctx, key, &result) {
		return &result
	}
	return nil
}

func (s *Service) setCachedIndicatorsSummary(key string, result *GetIndicatorsSummaryResult) {
	s.indicatorsSummaryMu.Lock()
	s.indicatorsSummaryCache[key] = cachedIndicatorsSummary{
		result:    cloneIndicatorsSummaryResult(result),
		expiresAt: time.Now().Add(indicatorsSummaryCacheTTL),
	}
	s.indicatorsSummaryMu.Unlock()
}

func cloneIndicatorsSummaryResult(result *GetIndicatorsSummaryResult) *GetIndicatorsSummaryResult {
	if result == nil {
		return nil
	}

	clone := &GetIndicatorsSummaryResult{
		Indicators:     slices.Clone(result.Indicators),
		AvailableYears: slices.Clone(result.AvailableYears),
	}
	for i := range clone.Indicators {
		if lastUpdated := clone.Indicators[i].LastUpdated; lastUpdated != nil {
			value := *lastUpdated
			clone.Indicators[i].LastUpdated = &value
		}
	}

	return clone
}

// IndicatorYearData holds counts per year for an indicator.
type IndicatorYearData struct {
	Indicator string
	Label     string
	Years     []YearCount
}

// YearCount holds the count for a specific year.
type YearCount struct {
	Year  int32
	Count int64
}

// RegionIndicatorData holds indicator counts for a region.
type RegionIndicatorData struct {
	RegionID             int32
	RegionName           string
	Indicators           []IndicatorCount
	TotalContracts       int64
	Contracts10MCount    int64
	DirectContractsCount int64
	Items100KCount       int64
	UniquePairsCount     int64
}

// IndicatorCount holds count for a specific indicator.
type IndicatorCount struct {
	Indicator string
	Label     string
	Count     int64
}

// GetIndicatorsByYear returns aggregated indicator counts grouped by year.
// If includeEarlyYearData is true and current month is 1-3 (Jan-Mar),
// the fromYear is adjusted to include the previous year's data.
func (s *Service) GetIndicatorsByYear(
	ctx context.Context,
	fromYear, toYear int32,
	includeEarlyYearData bool,
) ([]IndicatorYearData, error) {
	const op = "home.Service.GetIndicatorsByYear"

	if includeEarlyYearData {
		currentMonth := time.Now().Month()
		if currentMonth >= time.January && currentMonth <= time.March {
			fromYear = toYear - 1
		}
	}

	data, err := s.repo.GetIndicatorsByYear(ctx, fromYear, toYear)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := lo.Map(data, func(item homemodel.IndicatorYearData, _ int) IndicatorYearData {
		return IndicatorYearData{
			Indicator: item.Indicator,
			Label:     item.Label,
			Years: lo.Map(item.Years, func(y homemodel.YearCount, _ int) YearCount {
				return YearCount{Year: y.Year, Count: y.Count}
			}),
		}
	})

	return result, nil
}

func (s *Service) GetProtectedIndicatorsByYear(
	ctx context.Context,
	fromYear, toYear int32,
	allowedIndicatorIDs []string,
) ([]IndicatorYearData, error) {
	const op = "home.Service.GetProtectedIndicatorsByYear"
	if s.repo == nil {
		return nil, fmt.Errorf("%s: repository is unavailable", op)
	}

	data, err := s.repo.GetProtectedIndicatorsByYear(
		ctx,
		fromYear,
		toYear,
		allowedIndicatorIDs,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return lo.Map(data, func(item homemodel.IndicatorYearData, _ int) IndicatorYearData {
		return IndicatorYearData{
			Indicator: item.Indicator,
			Label:     item.Label,
			Years: lo.Map(item.Years, func(year homemodel.YearCount, _ int) YearCount {
				return YearCount{Year: year.Year, Count: year.Count}
			}),
		}
	}), nil
}

// errRegionalYearRequired reports regional counts asked for without a year.
var errRegionalYearRequired = errors.New("indicators by region: a positive year is required")

// GetIndicatorsByRegion returns aggregated indicator counts grouped by region.
func (s *Service) GetIndicatorsByRegion(
	ctx context.Context,
	year *int32,
) ([]RegionIndicatorData, error) {
	const op = "home.Service.GetIndicatorsByRegion"

	cacheKey := cache.GenerateKey("visualization:indicators_by_region", year)
	var cached []RegionIndicatorData
	if s.cache.Get(ctx, cacheKey, &cached) {
		return cached, nil
	}

	// Counts are stored per financial year; there is no total across years.
	if year == nil || *year <= 0 {
		return nil, fmt.Errorf("%s: %w", op, errRegionalYearRequired)
	}
	regions, err := s.names.ListRegions(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	data, err := s.repo.GetIndicatorsByRegion(ctx, *year, regions)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := lo.Map(data, func(item homemodel.RegionIndicatorData, _ int) RegionIndicatorData {
		return RegionIndicatorData{
			RegionID:   item.RegionID,
			RegionName: item.RegionName,
			Indicators: lo.Map(
				item.Indicators,
				func(ind homemodel.IndicatorCount, _ int) IndicatorCount {
					return IndicatorCount{
						Indicator: ind.Indicator,
						Label:     ind.Label,
						Count:     ind.Count,
					}
				},
			),
			TotalContracts:       item.TotalContracts,
			Contracts10MCount:    item.Contracts10MCount,
			DirectContractsCount: item.DirectContractsCount,
			Items100KCount:       item.Items100KCount,
			UniquePairsCount:     item.UniquePairsCount,
		}
	})

	s.cache.Set(ctx, cacheKey, result)
	return result, nil
}

// MarketYearStats holds market statistics for a single year.
type MarketYearStats struct {
	Year                 int32
	ContractCount        int64
	UniqueSuppliers      int64
	UniqueCustomers      int64
	Contracts10MCount    int64
	DirectContractsCount int64
	Items100KCount       int64
	UniquePairsCount     int64
}

// MarketStatsResult holds the full market statistics result.
type MarketStatsResult struct {
	Years          []MarketYearStats
	TotalContracts int64
	TotalCustomers int64
	TotalSuppliers int64
}

// GetMarketStatsByYear returns contract and supplier/customer counts by year.
func (s *Service) GetMarketStatsByYear(
	ctx context.Context,
	fromYear, toYear int32,
) (*MarketStatsResult, error) {
	const op = "home.Service.GetMarketStatsByYear"

	data, err := s.repo.GetMarketStatsByYear(ctx, fromYear, toYear)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := &MarketStatsResult{
		Years: lo.Map(data.Years, func(y homemodel.MarketYearStats, _ int) MarketYearStats {
			return MarketYearStats{
				Year:                 y.Year,
				ContractCount:        y.ContractCount,
				UniqueSuppliers:      y.UniqueSuppliers,
				UniqueCustomers:      y.UniqueCustomers,
				Contracts10MCount:    y.Contracts10MCount,
				DirectContractsCount: y.DirectContractsCount,
				Items100KCount:       y.Items100KCount,
				UniquePairsCount:     y.UniquePairsCount,
			}
		}),
		TotalContracts: data.TotalContracts,
		TotalCustomers: data.TotalCustomers,
		TotalSuppliers: data.TotalSuppliers,
	}

	return result, nil
}

// TenderCompetitionYearStats holds tender competition stats for a single year.
type TenderCompetitionYearStats struct {
	Year            int32
	AvgParticipants float64
	TotalTenders    int64
}

// GetTenderCompetitionByYear returns average participants per tender by year.
// If excludeDirectProcurement is true, excludes direct procurement methods.
func (s *Service) GetTenderCompetitionByYear(
	ctx context.Context,
	fromYear, toYear int32,
	excludeDirectProcurement bool,
) ([]TenderCompetitionYearStats, error) {
	const op = "home.Service.GetTenderCompetitionByYear"

	data, err := s.repo.GetTenderCompetitionByYear(ctx, fromYear, toYear, excludeDirectProcurement)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := lo.Map(
		data,
		func(d homemodel.TenderCompetitionYearStats, _ int) TenderCompetitionYearStats {
			return TenderCompetitionYearStats{
				Year:            d.Year,
				AvgParticipants: d.AvgParticipants,
				TotalTenders:    d.TotalTenders,
			}
		},
	)

	return result, nil
}

// ParticipantCountBucket holds tender count for a participant count bucket.
type ParticipantCountBucket struct {
	ParticipantCount int32
	TenderCount      int64
	Label            string
}

// TenderParticipantDistributionResult holds the distribution result.
type TenderParticipantDistributionResult struct {
	Buckets      []ParticipantCountBucket
	TotalTenders int64
}

// GetTenderParticipantDistribution returns distribution of tenders by participant count.
// If excludeDirectProcurement is true, excludes direct procurement methods.
func (s *Service) GetTenderParticipantDistribution(
	ctx context.Context,
	year *int32,
	maxParticipants int32,
	excludeDirectProcurement bool,
) (*TenderParticipantDistributionResult, error) {
	const op = "home.Service.GetTenderParticipantDistribution"

	data, err := s.repo.GetTenderParticipantDistribution(
		ctx,
		year,
		maxParticipants,
		excludeDirectProcurement,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := &TenderParticipantDistributionResult{
		Buckets: lo.Map(
			data.Buckets,
			func(b homemodel.ParticipantCountBucket, _ int) ParticipantCountBucket {
				return ParticipantCountBucket{
					ParticipantCount: b.ParticipantCount,
					TenderCount:      b.TenderCount,
					Label:            b.Label,
				}
			},
		),
		TotalTenders: data.TotalTenders,
	}

	return result, nil
}

// HighRiskCobiddersYearStats holds count of high-risk pairs for a single year.
type HighRiskCobiddersYearStats struct {
	Year      int32
	PairCount int64
}

// HighRiskCobiddersResult holds the result with threshold.
type HighRiskCobiddersResult struct {
	Years     []HighRiskCobiddersYearStats
	Threshold float64
}

// GetHighRiskCobiddersByYear returns count of high-risk cobidder groups by year.
// participantCount is the group size: 2 or 3.
func (s *Service) GetHighRiskCobiddersByYear(
	ctx context.Context,
	fromYear, toYear int32,
	threshold float64,
	participantCount int32,
) (*HighRiskCobiddersResult, error) {
	const op = "home.Service.GetHighRiskCobiddersByYear"

	if threshold <= 0 {
		threshold = 70
	}
	if participantCount == 0 {
		participantCount = 2
	}

	data, err := s.repo.GetHighRiskCobiddersByYear(
		ctx,
		fromYear,
		toYear,
		threshold,
		participantCount,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := &HighRiskCobiddersResult{
		Years: lo.Map(
			data,
			func(d homemodel.HighRiskCobiddersYearStats, _ int) HighRiskCobiddersYearStats {
				return HighRiskCobiddersYearStats{Year: d.Year, PairCount: d.PairCount}
			},
		),
		Threshold: threshold,
	}

	return result, nil
}

// TradeMethodPartnershipData holds partnership data for a single trade method.
type TradeMethodPartnershipData struct {
	TradeMethod   string
	TradeMethodKk string
	Years         []PartnershipYearData
}

// PartnershipYearData holds partnership count for a single year.
type PartnershipYearData struct {
	Year  int32
	Count int64
}

// PartnershipByTradeMethodResult holds the full result.
type PartnershipByTradeMethodResult struct {
	TradeMethods          []TradeMethodPartnershipData
	AvailableTradeMethods []string
}

// GetPartnershipByTradeMethod returns partnership indicators by trade method and year.
func (s *Service) GetPartnershipByTradeMethod(
	ctx context.Context,
	fromYear, toYear int32,
) (*PartnershipByTradeMethodResult, error) {
	const op = "home.Service.GetPartnershipByTradeMethod"

	data, err := s.repo.GetPartnershipByTradeMethod(ctx, fromYear, toYear)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := &PartnershipByTradeMethodResult{
		TradeMethods: lo.Map(
			data.TradeMethods,
			func(tm homemodel.TradeMethodPartnershipData, _ int) TradeMethodPartnershipData {
				return TradeMethodPartnershipData{
					TradeMethod:   tm.TradeMethod,
					TradeMethodKk: tm.TradeMethodKk,
					Years: lo.Map(
						tm.Years,
						func(y homemodel.PartnershipYearData, _ int) PartnershipYearData {
							return PartnershipYearData{Year: y.Year, Count: y.Count}
						},
					),
				}
			},
		),
		AvailableTradeMethods: data.AvailableTradeMethods,
	}

	return result, nil
}

// RegionalTrendsResult holds indicator trends for a specific region.
type RegionalTrendsResult struct {
	RegionID               int32
	RegionName             string
	Indicators             []IndicatorYearData
	ContractsByYear        []YearCount
	Contracts10MByYears    []YearCount
	DirectContractsByYears []YearCount
	Items100KByYears       []YearCount
	UniquePairsByYears     []YearCount
}

// GetIndicatorsByYearAndRegion returns indicator trends for a specific region.
func (s *Service) GetIndicatorsByYearAndRegion(
	ctx context.Context,
	regionID int32,
	fromYear, toYear int32,
) (*RegionalTrendsResult, error) {
	const op = "home.Service.GetIndicatorsByYearAndRegion"

	data, err := s.repo.GetIndicatorsByYearAndRegion(ctx, regionID, fromYear, toYear)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	mapYearCounts := func(src []homemodel.YearCount) []YearCount {
		return lo.Map(src, func(c homemodel.YearCount, _ int) YearCount {
			return YearCount{Year: c.Year, Count: c.Count}
		})
	}

	result := &RegionalTrendsResult{
		RegionID:   data.RegionID,
		RegionName: data.RegionName,
		Indicators: lo.Map(
			data.Indicators,
			func(ind homemodel.IndicatorYearData, _ int) IndicatorYearData {
				return IndicatorYearData{
					Indicator: ind.Indicator,
					Label:     ind.Label,
					Years:     mapYearCounts(ind.Years),
				}
			},
		),
		ContractsByYear:        mapYearCounts(data.ContractsByYear),
		Contracts10MByYears:    mapYearCounts(data.Contracts10MByYears),
		DirectContractsByYears: mapYearCounts(data.DirectContractsByYears),
		Items100KByYears:       mapYearCounts(data.Items100KByYears),
		UniquePairsByYears:     mapYearCounts(data.UniquePairsByYears),
	}

	return result, nil
}
