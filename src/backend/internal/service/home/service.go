package home

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	homerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

const (
	MaxTasksLimit     = 100
	MaxDecisionsLimit = 50
	MaxActivityLimit  = 200

	indicatorsSummaryCacheTTL              = 2 * time.Minute
	visualizationSummaryCacheMaxEntries    = 32
	visualizationIndicatorsSummaryCacheTTL = 2 * time.Minute
)

type protectedIndicatorsByYearRepository interface {
	GetProtectedIndicatorsByYear(
		ctx context.Context,
		fromYear, toYear int32,
		allowedIndicatorIDs []string,
	) ([]homerepo.IndicatorYearData, error)
}

var _ protectedIndicatorsByYearRepository = (*homerepo.Repository)(nil)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	GetIndicatorsSummary(
		ctx context.Context,
		regions region.Regions,
		year int32,
	) ([]homerepo.IndicatorSummary, error)
	GetVisualizationIndicatorsSummary(
		ctx context.Context,
		year int32,
	) ([]homerepo.IndicatorSummary, error)
	GetMyTasks(
		ctx context.Context,
		username string,
		regions region.Regions,
		allowedIndicatorIDs []string,
		limit int32,
	) ([]homerepo.MyTask, int64, error)
	GetMyActivity(
		ctx context.Context,
		username string,
		regions region.Regions,
		indicatorIDs []int32,
		limit int32,
	) ([]homerepo.ActivityItem, error)
	GetRecentDecisions(
		ctx context.Context,
		regions region.Regions,
		indicatorIDs []int32,
		limit int32,
	) ([]homerepo.DecisionItem, error)
	GetAllTasks(
		ctx context.Context,
		regions region.Regions,
		allowedIndicatorIDs []string,
		assignedTo *string,
		limit int32,
	) ([]homerepo.MyTask, int64, error)
	GetTeamActivity(
		ctx context.Context,
		username *string,
		regions region.Regions,
		indicatorIDs []int32,
		limit int32,
	) ([]homerepo.ActivityItem, error)
	GetAvailableYears(ctx context.Context) ([]int32, error)
	GetIndicatorsByYear(
		ctx context.Context,
		fromYear, toYear int32,
	) ([]homerepo.IndicatorYearData, error)
	GetIndicatorsByRegion(
		ctx context.Context,
		year *int32,
	) ([]homerepo.RegionIndicatorData, error)
	GetMarketStatsByYear(
		ctx context.Context,
		fromYear, toYear int32,
	) (*homerepo.MarketStatsResult, error)
	GetTenderCompetitionByYear(
		ctx context.Context,
		fromYear, toYear int32,
		excludeDirectProcurement bool,
	) ([]homerepo.TenderCompetitionYearStats, error)
	GetTenderParticipantDistribution(
		ctx context.Context,
		year *int32,
		maxParticipants int32,
		excludeDirectProcurement bool,
	) (*homerepo.TenderParticipantDistributionResult, error)
	GetHighRiskCobiddersByYear(
		ctx context.Context,
		fromYear, toYear int32,
		threshold float64,
		participantCount int32,
	) ([]homerepo.HighRiskCobiddersYearStats, error)
	GetPartnershipByTradeMethod(
		ctx context.Context,
		fromYear, toYear int32,
	) (*homerepo.PartnershipByTradeMethodResult, error)
	GetIndicatorsByYearAndRegion(
		ctx context.Context,
		regionID int32,
		fromYear, toYear int32,
	) (*homerepo.RegionalTrendsResult, error)
	GetAnalyticsLastUpdatedAt(ctx context.Context) (*time.Time, error)
	GetPartnershipGraphEdges(
		ctx context.Context,
		filter homerepo.CompanyGraphFilter,
	) ([]homerepo.CompanyGraphEdge, error)
	GetJointBiddersGraphEdges(
		ctx context.Context,
		filter homerepo.CompanyGraphFilter,
	) ([]homerepo.CompanyGraphEdge, error)
	GetCompanyNames(
		ctx context.Context,
		bins []string,
	) (map[string]string, error)
}

// Service provides business logic for home/dashboard functionality.
type Service struct {
	repo                      Repository
	protectedIndicatorsByYear protectedIndicatorsByYearRepository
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
func NewService(repo Repository, cache *cache.Cache) *Service {
	protectedRepo, _ := repo.(protectedIndicatorsByYearRepository)
	return &Service{
		repo:                      repo,
		protectedIndicatorsByYear: protectedRepo,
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
	Pending     int64
	InProgress  int64
	Resolved    int64
	Rejected    int64
	LastUpdated *time.Time
}

// MyTask represents a task in progress.
type MyTask struct {
	Indicator   string
	EntityID    int64
	Description string
	MainValue   string
	AssignedAt  time.Time
	RegionName  string
}

// ActivityItem represents an activity event.
type ActivityItem struct {
	ID          int64
	Timestamp   time.Time
	Action      string
	ActionLabel string
	Indicator   string
	EntityID    int64
	EntityLabel string
	Comment     *string
	Username    string
	RegionName  string
}

// DecisionItem represents a resolved or rejected record.
type DecisionItem struct {
	Indicator      string
	IndicatorLabel string
	EntityID       int64
	Status         string
	ResolvedBy     string
	ResolvedAt     time.Time
	Comment        *string
	RegionName     string
}

// TeamTask represents a task assigned to a team member.
type TeamTask struct {
	AssignedTo     string
	AssignedToName string
	Indicator      string
	EntityID       int64
	Description    string
	MainValue      string
	RegionName     string
	AssignedAt     time.Time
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
	if !context_info.IsE2E(ctx) {
		if result := s.getCachedIndicatorsSummary(cacheKey); result != nil {
			return result, nil
		}
		if result := s.getPersistentIndicatorsSummary(ctx, cacheKey); result != nil {
			s.setCachedIndicatorsSummary(cacheKey, result)
			return result, nil
		}
	}

	var (
		summaries  []homerepo.IndicatorSummary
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
			func(summary homerepo.IndicatorSummary, _ int) IndicatorSummary {
				return IndicatorSummary{
					Indicator:   summary.Indicator,
					Label:       summary.Label,
					Route:       summary.Route,
					Pending:     summary.Counts.Pending,
					InProgress:  summary.Counts.InProgress,
					Resolved:    summary.Counts.Resolved,
					Rejected:    summary.Counts.Rejected,
					LastUpdated: summary.LastUpdated,
				}
			},
		),
		AvailableYears: years,
	}
	if !context_info.IsE2E(ctx) {
		s.setCachedIndicatorsSummary(cacheKey, result)
		_ = s.cache.Set(ctx, cacheKey, result)
	}

	return result, nil
}

func (s *Service) GetVisualizationIndicatorsSummary(
	ctx context.Context,
	year int32,
) ([]IndicatorSummary, error) {
	const op = "home.Service.GetVisualizationIndicatorsSummary"
	if !context_info.IsE2E(ctx) {
		if result := s.getCachedVisualizationSummary(year); result != nil {
			return result, nil
		}
	}

	summaries, err := s.repo.GetVisualizationIndicatorsSummary(ctx, year)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := lo.Map(
		summaries,
		func(summary homerepo.IndicatorSummary, _ int) IndicatorSummary {
			return IndicatorSummary{
				Indicator:  summary.Indicator,
				Label:      summary.Label,
				Pending:    summary.Counts.Pending,
				InProgress: summary.Counts.InProgress,
				Resolved:   summary.Counts.Resolved,
				Rejected:   summary.Counts.Rejected,
			}
		},
	)
	if !context_info.IsE2E(ctx) {
		s.setCachedVisualizationSummary(year, result)
	}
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

	return cached.result
}

func (s *Service) getPersistentIndicatorsSummary(
	ctx context.Context,
	key string,
) *GetIndicatorsSummaryResult {
	var result GetIndicatorsSummaryResult
	if found, _ := s.cache.Get(ctx, key, &result); found {
		return &result
	}
	return nil
}

func (s *Service) setCachedIndicatorsSummary(key string, result *GetIndicatorsSummaryResult) {
	s.indicatorsSummaryMu.Lock()
	s.indicatorsSummaryCache[key] = cachedIndicatorsSummary{
		result:    result,
		expiresAt: time.Now().Add(indicatorsSummaryCacheTTL),
	}
	s.indicatorsSummaryMu.Unlock()
}

type GetMyTasksResult struct {
	Tasks []MyTask
	Total int64
}

// GetMyTasks returns tasks in progress assigned to the current user.
func (s *Service) GetMyTasks(
	ctx context.Context,
	username string,
	regions region.Regions,
	allowedIndicatorIDs []string,
	limit int32,
) (*GetMyTasksResult, error) {
	const op = "home.Service.GetMyTasks"

	if limit <= 0 {
		limit = 10
	}
	if limit > MaxTasksLimit {
		limit = MaxTasksLimit
	}

	tasks, total, err := s.repo.GetMyTasks(ctx, username, regions, allowedIndicatorIDs, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := &GetMyTasksResult{
		Tasks: lo.Map(tasks, func(task homerepo.MyTask, _ int) MyTask {
			return MyTask{
				Indicator:   task.Indicator,
				EntityID:    task.EntityID,
				Description: task.Description,
				MainValue:   task.MainValue,
				AssignedAt:  task.AssignedAt,
				RegionName:  region.NameByID(task.RegionID),
			}
		}),
		Total: total,
	}

	return result, nil
}

// GetMyActivity returns activity history for the current user.
func (s *Service) GetMyActivity(
	ctx context.Context,
	username string,
	regions region.Regions,
	indicatorIDs []int32,
	limit int32,
) ([]ActivityItem, error) {
	const op = "home.Service.GetMyActivity"

	if limit <= 0 {
		limit = 20
	}
	if limit > MaxTasksLimit {
		limit = MaxTasksLimit
	}

	items, err := s.repo.GetMyActivity(ctx, username, regions, indicatorIDs, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := lo.Map(items, func(item homerepo.ActivityItem, _ int) ActivityItem {
		return ActivityItem{
			ID:          item.ID,
			Timestamp:   item.Timestamp,
			Action:      item.Action,
			ActionLabel: actionToLabel(item.Action),
			Indicator:   item.Indicator,
			EntityID:    item.EntityID,
			EntityLabel: formatEntityLabel(item.IndicatorLabel, item.EntityID),
			Comment:     item.Comment,
			Username:    item.Username,
			RegionName:  region.NameByID(item.RegionID),
		}
	})

	return result, nil
}

// GetRecentDecisions returns recent resolved/rejected records.
func (s *Service) GetRecentDecisions(
	ctx context.Context,
	regions region.Regions,
	indicatorIDs []int32,
	limit int32,
) ([]DecisionItem, error) {
	const op = "home.Service.GetRecentDecisions"

	if limit <= 0 {
		limit = 10
	}
	if limit > MaxDecisionsLimit {
		limit = MaxDecisionsLimit
	}

	items, err := s.repo.GetRecentDecisions(ctx, regions, indicatorIDs, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := lo.Map(items, func(item homerepo.DecisionItem, _ int) DecisionItem {
		return DecisionItem{
			Indicator:      item.Indicator,
			IndicatorLabel: item.IndicatorLabel,
			EntityID:       item.EntityID,
			Status:         item.Status,
			ResolvedBy:     item.ResolvedBy,
			ResolvedAt:     item.ResolvedAt,
			Comment:        item.Comment,
			RegionName:     region.NameByID(item.RegionID),
		}
	})

	return result, nil
}

type GetAllTasksResult struct {
	Tasks []TeamTask
	Total int64
}

// GetAllTasks returns all in-progress tasks across all users (admin only).
func (s *Service) GetAllTasks(
	ctx context.Context,
	regions region.Regions,
	allowedIndicatorIDs []string,
	assignedTo *string,
	limit int32,
) (*GetAllTasksResult, error) {
	const op = "home.Service.GetAllTasks"

	if limit <= 0 {
		limit = MaxDecisionsLimit
	}
	if limit > MaxActivityLimit {
		limit = MaxActivityLimit
	}

	tasks, total, err := s.repo.GetAllTasks(ctx, regions, allowedIndicatorIDs, assignedTo, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := &GetAllTasksResult{
		Tasks: lo.Map(tasks, func(task homerepo.MyTask, _ int) TeamTask {
			return TeamTask{
				Indicator:   task.Indicator,
				EntityID:    task.EntityID,
				Description: task.Description,
				MainValue:   task.MainValue,
				RegionName:  region.NameByID(task.RegionID),
				AssignedAt:  task.AssignedAt,
			}
		}),
		Total: total,
	}

	return result, nil
}

// GetTeamActivity returns activity history for all team members (admin only).
func (s *Service) GetTeamActivity(
	ctx context.Context,
	username *string,
	regions region.Regions,
	indicatorIDs []int32,
	limit int32,
) ([]ActivityItem, error) {
	const op = "home.Service.GetTeamActivity"

	if limit <= 0 {
		limit = MaxDecisionsLimit
	}
	if limit > MaxActivityLimit {
		limit = MaxActivityLimit
	}

	items, err := s.repo.GetTeamActivity(ctx, username, regions, indicatorIDs, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := lo.Map(items, func(item homerepo.ActivityItem, _ int) ActivityItem {
		return ActivityItem{
			ID:          item.ID,
			Timestamp:   item.Timestamp,
			Action:      item.Action,
			ActionLabel: actionToLabel(item.Action),
			Indicator:   item.Indicator,
			EntityID:    item.EntityID,
			EntityLabel: formatEntityLabel(item.IndicatorLabel, item.EntityID),
			Comment:     item.Comment,
			Username:    item.Username,
			RegionName:  region.NameByID(item.RegionID),
		}
	})

	return result, nil
}

// actionToLabel converts action code to Russian label.
func actionToLabel(action string) string {
	labels := map[string]string{
		"created":          "Вернул",
		"took_in_progress": "Взял в работу",
		"resolved":         "Решил",
		"rejected":         "Отклонил",
		"exported":         "Выгрузил",
	}
	if label, ok := labels[action]; ok {
		return label
	}
	return action
}

// formatEntityLabel formats entity label for display.
func formatEntityLabel(indicatorLabel string, entityID int64) string {
	if indicatorLabel == "" {
		return "#" + formatInt64(entityID)
	}
	return indicatorLabel + " #" + formatInt64(entityID)
}

func formatInt64(n int64) string {
	return strconv.FormatInt(n, 10)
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

	result := lo.Map(data, func(item homerepo.IndicatorYearData, _ int) IndicatorYearData {
		return IndicatorYearData{
			Indicator: item.Indicator,
			Label:     item.Label,
			Years: lo.Map(item.Years, func(y homerepo.YearCount, _ int) YearCount {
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
	if s.protectedIndicatorsByYear == nil {
		return nil, fmt.Errorf("%s: repository is unavailable", op)
	}

	data, err := s.protectedIndicatorsByYear.GetProtectedIndicatorsByYear(
		ctx,
		fromYear,
		toYear,
		allowedIndicatorIDs,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return lo.Map(data, func(item homerepo.IndicatorYearData, _ int) IndicatorYearData {
		return IndicatorYearData{
			Indicator: item.Indicator,
			Label:     item.Label,
			Years: lo.Map(item.Years, func(year homerepo.YearCount, _ int) YearCount {
				return YearCount{Year: year.Year, Count: year.Count}
			}),
		}
	}), nil
}

// GetIndicatorsByRegion returns aggregated indicator counts grouped by region.
func (s *Service) GetIndicatorsByRegion(
	ctx context.Context,
	year *int32,
) ([]RegionIndicatorData, error) {
	const op = "home.Service.GetIndicatorsByRegion"

	cacheKey := cache.GenerateKey("visualization:indicators_by_region", year)
	var cached []RegionIndicatorData
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached, nil
	}

	data, err := s.repo.GetIndicatorsByRegion(ctx, year)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := lo.Map(data, func(item homerepo.RegionIndicatorData, _ int) RegionIndicatorData {
		return RegionIndicatorData{
			RegionID:   item.RegionID,
			RegionName: item.RegionName,
			Indicators: lo.Map(
				item.Indicators,
				func(ind homerepo.IndicatorCount, _ int) IndicatorCount {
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

	_ = s.cache.Set(ctx, cacheKey, result)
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
		Years: lo.Map(data.Years, func(y homerepo.MarketYearStats, _ int) MarketYearStats {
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
		func(d homerepo.TenderCompetitionYearStats, _ int) TenderCompetitionYearStats {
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
			func(b homerepo.ParticipantCountBucket, _ int) ParticipantCountBucket {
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
// participantCount determines which table to query: 2, 3, or 4.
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
			func(d homerepo.HighRiskCobiddersYearStats, _ int) HighRiskCobiddersYearStats {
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
			func(tm homerepo.TradeMethodPartnershipData, _ int) TradeMethodPartnershipData {
				return TradeMethodPartnershipData{
					TradeMethod:   tm.TradeMethod,
					TradeMethodKk: tm.TradeMethodKk,
					Years: lo.Map(
						tm.Years,
						func(y homerepo.PartnershipYearData, _ int) PartnershipYearData {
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

	mapYearCounts := func(src []homerepo.YearCount) []YearCount {
		return lo.Map(src, func(c homerepo.YearCount, _ int) YearCount {
			return YearCount{Year: c.Year, Count: c.Count}
		})
	}

	result := &RegionalTrendsResult{
		RegionID:   data.RegionID,
		RegionName: data.RegionName,
		Indicators: lo.Map(
			data.Indicators,
			func(ind homerepo.IndicatorYearData, _ int) IndicatorYearData {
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
