package home

import (
	"context"
	"strconv"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/model/region"
	homerepo "github.com/DACA-Project/daca/src/backend/internal/repository/home"
	"github.com/DACA-Project/daca/src/backend/internal/service/cache"
)

// Limit constants for API responses.
const (
	MaxTasksLimit     = 100
	MaxDecisionsLimit = 50
	MaxActivityLimit  = 200
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	GetIndicatorsSummary(
		ctx context.Context,
		regions region.Regions,
		year int32,
	) ([]homerepo.IndicatorSummary, error)
	GetMyTasks(
		ctx context.Context,
		username string,
		regions region.Regions,
		limit int32,
	) ([]homerepo.MyTask, int64, error)
	GetMyActivity(
		ctx context.Context,
		username string,
		limit int32,
	) ([]homerepo.ActivityItem, error)
	GetRecentDecisions(
		ctx context.Context,
		regions region.Regions,
		limit int32,
	) ([]homerepo.DecisionItem, error)
	GetAllTasks(
		ctx context.Context,
		regions region.Regions,
		assignedTo *string,
		limit int32,
	) ([]homerepo.MyTask, int64, error)
	GetTeamActivity(
		ctx context.Context,
		username *string,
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
	repo  Repository
	cache *cache.Cache
}

// NewService creates a new home service instance.
func NewService(repo Repository, cache *cache.Cache) *Service {
	return &Service{repo: repo, cache: cache}
}

func (s *Service) GetAnalyticsLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return s.repo.GetAnalyticsLastUpdatedAt(ctx)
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

// GetIndicatorsSummaryResult contains the result of GetIndicatorsSummary.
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
	cacheKey := cache.GenerateKey("home:indicators_summary", struct {
		Regions region.Regions
		Year    int32
	}{regions, year})
	var cached GetIndicatorsSummaryResult
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return &cached, nil
	}

	summaries, err := s.repo.GetIndicatorsSummary(ctx, regions, year)
	if err != nil {
		return nil, err
	}

	years, err := s.repo.GetAvailableYears(ctx)
	if err != nil {
		// Don't fail if years can't be retrieved
		years = []int32{}
	}

	result := &GetIndicatorsSummaryResult{
		Indicators:     make([]IndicatorSummary, 0, len(summaries)),
		AvailableYears: years,
	}

	for _, summary := range summaries {
		result.Indicators = append(result.Indicators, IndicatorSummary{
			Indicator:   summary.Indicator,
			Label:       summary.Label,
			Route:       summary.Route,
			Pending:     summary.Counts.Pending,
			InProgress:  summary.Counts.InProgress,
			Resolved:    summary.Counts.Resolved,
			Rejected:    summary.Counts.Rejected,
			LastUpdated: summary.LastUpdated,
		})
	}

	_ = s.cache.Set(ctx, cacheKey, result)
	return result, nil
}

// GetMyTasksResult contains the result of GetMyTasks.
type GetMyTasksResult struct {
	Tasks []MyTask
	Total int64
}

// GetMyTasks returns tasks in progress assigned to the current user.
func (s *Service) GetMyTasks(
	ctx context.Context,
	username string,
	regions region.Regions,
	limit int32,
) (*GetMyTasksResult, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > MaxTasksLimit {
		limit = MaxTasksLimit
	}

	tasks, total, err := s.repo.GetMyTasks(ctx, username, regions, limit)
	if err != nil {
		return nil, err
	}

	result := &GetMyTasksResult{
		Tasks: make([]MyTask, 0, len(tasks)),
		Total: total,
	}

	for _, task := range tasks {
		result.Tasks = append(result.Tasks, MyTask{
			Indicator:   task.Indicator,
			EntityID:    task.EntityID,
			Description: task.Description,
			MainValue:   task.MainValue,
			AssignedAt:  task.AssignedAt,
			RegionName:  regionIDToName(task.RegionID),
		})
	}

	return result, nil
}

// GetMyActivity returns activity history for the current user.
func (s *Service) GetMyActivity(
	ctx context.Context,
	username string,
	limit int32,
) ([]ActivityItem, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > MaxTasksLimit {
		limit = MaxTasksLimit
	}

	items, err := s.repo.GetMyActivity(ctx, username, limit)
	if err != nil {
		return nil, err
	}

	result := make([]ActivityItem, 0, len(items))
	for _, item := range items {
		result = append(result, ActivityItem{
			ID:          item.ID,
			Timestamp:   item.Timestamp,
			Action:      item.Action,
			ActionLabel: actionToLabel(item.Action),
			Indicator:   indicatorIDToName(item.Indicator),
			EntityID:    item.EntityID,
			EntityLabel: formatEntityLabel(indicatorIDToName(item.Indicator), item.EntityID),
			Comment:     item.Comment,
			Username:    item.Username,
			RegionName:  regionIDToName(item.RegionID),
		})
	}

	return result, nil
}

// GetRecentDecisions returns recent resolved/rejected records.
func (s *Service) GetRecentDecisions(
	ctx context.Context,
	regions region.Regions,
	limit int32,
) ([]DecisionItem, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > MaxDecisionsLimit {
		limit = MaxDecisionsLimit
	}

	items, err := s.repo.GetRecentDecisions(ctx, regions, limit)
	if err != nil {
		return nil, err
	}

	result := make([]DecisionItem, 0, len(items))
	for _, item := range items {
		result = append(result, DecisionItem{
			Indicator:      item.Indicator,
			IndicatorLabel: item.IndicatorLabel,
			EntityID:       item.EntityID,
			Status:         item.Status,
			ResolvedBy:     item.ResolvedBy,
			ResolvedAt:     item.ResolvedAt,
			Comment:        item.Comment,
			RegionName:     regionIDToName(item.RegionID),
		})
	}

	return result, nil
}

// GetAllTasksResult contains the result of GetAllTasks.
type GetAllTasksResult struct {
	Tasks []TeamTask
	Total int64
}

// GetAllTasks returns all in-progress tasks across all users (admin only).
func (s *Service) GetAllTasks(
	ctx context.Context,
	regions region.Regions,
	assignedTo *string,
	limit int32,
) (*GetAllTasksResult, error) {
	if limit <= 0 {
		limit = MaxDecisionsLimit
	}
	if limit > MaxActivityLimit {
		limit = MaxActivityLimit
	}

	tasks, total, err := s.repo.GetAllTasks(ctx, regions, assignedTo, limit)
	if err != nil {
		return nil, err
	}

	result := &GetAllTasksResult{
		Tasks: make([]TeamTask, 0, len(tasks)),
		Total: total,
	}

	for _, task := range tasks {
		result.Tasks = append(result.Tasks, TeamTask{
			Indicator:   task.Indicator,
			EntityID:    task.EntityID,
			Description: task.Description,
			MainValue:   task.MainValue,
			RegionName:  regionIDToName(task.RegionID),
			AssignedAt:  task.AssignedAt,
		})
	}

	return result, nil
}

// GetTeamActivity returns activity history for all team members (admin only).
func (s *Service) GetTeamActivity(
	ctx context.Context,
	username *string,
	limit int32,
) ([]ActivityItem, error) {
	if limit <= 0 {
		limit = MaxDecisionsLimit
	}
	if limit > MaxActivityLimit {
		limit = MaxActivityLimit
	}

	items, err := s.repo.GetTeamActivity(ctx, username, limit)
	if err != nil {
		return nil, err
	}

	result := make([]ActivityItem, 0, len(items))
	for _, item := range items {
		result = append(result, ActivityItem{
			ID:          item.ID,
			Timestamp:   item.Timestamp,
			Action:      item.Action,
			ActionLabel: actionToLabel(item.Action),
			Indicator:   indicatorIDToName(item.Indicator),
			EntityID:    item.EntityID,
			EntityLabel: formatEntityLabel(indicatorIDToName(item.Indicator), item.EntityID),
			Comment:     item.Comment,
			Username:    item.Username,
			RegionName:  regionIDToName(item.RegionID),
		})
	}

	return result, nil
}

// regionIDToName converts region ID to Russian name.
func regionIDToName(regionID int32) string {
	names := map[int32]string{
		1:  "г. Астана",
		2:  "г. Алматы",
		3:  "г. Шымкент",
		4:  "Область Абай",
		5:  "Акмолинская обл.",
		6:  "Актюбинская обл.",
		7:  "Алматинская обл.",
		8:  "Атырауская обл.",
		9:  "ВКО",
		10: "Жамбылская обл.",
		11: "Жетісу",
		12: "ЗКО",
		13: "Карагандинская обл.",
		14: "Костанайская обл.",
		15: "Кызылординская обл.",
		16: "Мангистауская обл.",
		17: "Павлодарская обл.",
		18: "СКО",
		19: "Туркестанская обл.",
		20: "Ұлытау",
	}
	if name, ok := names[regionID]; ok {
		return name
	}
	return ""
}

// indicatorIDToName converts indicator ID to indicator name.
func indicatorIDToName(indicatorID int32) string {
	names := map[int32]string{
		1: "CONTRACT_DIFF",
		2: "CUSTOMER_SUPPLIER_PAIR",
		3: "PROBLEMATIC_CONTRACT",
		4: "ALL_INDICATORS",
		5: "DUMPING_CONTRACT",
		6: "MINIMAL_DUMPING_CONTRACT",
		7: "FREQUENT_COBIDDERS",
		8: "ANOMALOUS_PRICES",
	}
	if name, ok := names[indicatorID]; ok {
		return name
	}
	return ""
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
func formatEntityLabel(indicator string, entityID int64) string {
	labels := map[string]string{
		"CONTRACT_DIFF":            "Увеличение суммы",
		"DUMPING_CONTRACT":         "Демпинговый",
		"MINIMAL_DUMPING_CONTRACT": "Мин. демпинговый",
		"PROBLEMATIC_CONTRACT":     "Проблемный",
		"CUSTOMER_SUPPLIER_PAIR":   "Партнерство",
		"FREQUENT_COBIDDERS":       "Совм. участники",
		"ANOMALOUS_PRICES":         "Аном. цены",
	}
	if label, ok := labels[indicator]; ok {
		return label + " #" + formatInt64(entityID)
	}
	return "#" + formatInt64(entityID)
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
	// Early year logic: if in months 1-3 and flag is set, include previous year
	if includeEarlyYearData {
		currentMonth := time.Now().Month()
		if currentMonth >= time.January && currentMonth <= time.March {
			// Include previous year's data
			fromYear = toYear - 1
		}
	}

	cacheKey := cache.GenerateKey("home:indicators_by_year", struct {
		FromYear int32
		ToYear   int32
	}{fromYear, toYear})
	var cached []IndicatorYearData
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached, nil
	}

	data, err := s.repo.GetIndicatorsByYear(ctx, fromYear, toYear)
	if err != nil {
		return nil, err
	}

	result := make([]IndicatorYearData, 0, len(data))
	for _, item := range data {
		years := make([]YearCount, 0, len(item.Years))
		for _, y := range item.Years {
			years = append(years, YearCount{
				Year:  y.Year,
				Count: y.Count,
			})
		}
		result = append(result, IndicatorYearData{
			Indicator: item.Indicator,
			Label:     item.Label,
			Years:     years,
		})
	}

	_ = s.cache.Set(ctx, cacheKey, result)
	return result, nil
}

// GetIndicatorsByRegion returns aggregated indicator counts grouped by region.
func (s *Service) GetIndicatorsByRegion(
	ctx context.Context,
	year *int32,
) ([]RegionIndicatorData, error) {
	cacheKey := cache.GenerateKey("home:indicators_by_region", year)
	var cached []RegionIndicatorData
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached, nil
	}

	data, err := s.repo.GetIndicatorsByRegion(ctx, year)
	if err != nil {
		return nil, err
	}

	result := make([]RegionIndicatorData, 0, len(data))
	for _, item := range data {
		indicators := make([]IndicatorCount, 0, len(item.Indicators))
		for _, ind := range item.Indicators {
			indicators = append(indicators, IndicatorCount{
				Indicator: ind.Indicator,
				Label:     ind.Label,
				Count:     ind.Count,
			})
		}
		result = append(result, RegionIndicatorData{
			RegionID:             item.RegionID,
			RegionName:           item.RegionName,
			Indicators:           indicators,
			TotalContracts:       item.TotalContracts,
			Contracts10MCount:    item.Contracts10MCount,
			DirectContractsCount: item.DirectContractsCount,
			Items100KCount:       item.Items100KCount,
			UniquePairsCount:     item.UniquePairsCount,
		})
	}

	_ = s.cache.Set(ctx, cacheKey, result)
	return result, nil
}

// === Market Statistics ===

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
	cacheKey := cache.GenerateKey("home:market_stats", struct {
		FromYear int32
		ToYear   int32
	}{fromYear, toYear})
	var cached MarketStatsResult
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return &cached, nil
	}

	data, err := s.repo.GetMarketStatsByYear(ctx, fromYear, toYear)
	if err != nil {
		return nil, err
	}

	years := make([]MarketYearStats, 0, len(data.Years))
	for _, y := range data.Years {
		years = append(years, MarketYearStats{
			Year:                 y.Year,
			ContractCount:        y.ContractCount,
			UniqueSuppliers:      y.UniqueSuppliers,
			UniqueCustomers:      y.UniqueCustomers,
			Contracts10MCount:    y.Contracts10MCount,
			DirectContractsCount: y.DirectContractsCount,
			Items100KCount:       y.Items100KCount,
			UniquePairsCount:     y.UniquePairsCount,
		})
	}

	result := &MarketStatsResult{
		Years:          years,
		TotalContracts: data.TotalContracts,
		TotalCustomers: data.TotalCustomers,
		TotalSuppliers: data.TotalSuppliers,
	}

	_ = s.cache.Set(ctx, cacheKey, result)
	return result, nil
}

// === Tender Competition ===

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
	cacheKey := cache.GenerateKey("home:tender_competition", struct {
		FromYear                 int32
		ToYear                   int32
		ExcludeDirectProcurement bool
	}{fromYear, toYear, excludeDirectProcurement})
	var cached []TenderCompetitionYearStats
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached, nil
	}

	data, err := s.repo.GetTenderCompetitionByYear(ctx, fromYear, toYear, excludeDirectProcurement)
	if err != nil {
		return nil, err
	}

	result := make([]TenderCompetitionYearStats, 0, len(data))
	for _, d := range data {
		result = append(result, TenderCompetitionYearStats{
			Year:            d.Year,
			AvgParticipants: d.AvgParticipants,
			TotalTenders:    d.TotalTenders,
		})
	}

	_ = s.cache.Set(ctx, cacheKey, result)
	return result, nil
}

// === Tender Participant Distribution ===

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
	cacheKey := cache.GenerateKey("home:tender_participant_dist", struct {
		Year                     *int32
		MaxParticipants          int32
		ExcludeDirectProcurement bool
	}{year, maxParticipants, excludeDirectProcurement})
	var cached TenderParticipantDistributionResult
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return &cached, nil
	}

	data, err := s.repo.GetTenderParticipantDistribution(
		ctx,
		year,
		maxParticipants,
		excludeDirectProcurement,
	)
	if err != nil {
		return nil, err
	}

	buckets := make([]ParticipantCountBucket, 0, len(data.Buckets))
	for _, b := range data.Buckets {
		buckets = append(buckets, ParticipantCountBucket{
			ParticipantCount: b.ParticipantCount,
			TenderCount:      b.TenderCount,
			Label:            b.Label,
		})
	}

	result := &TenderParticipantDistributionResult{
		Buckets:      buckets,
		TotalTenders: data.TotalTenders,
	}

	_ = s.cache.Set(ctx, cacheKey, result)
	return result, nil
}

// === High-Risk Cobidders ===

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
	if threshold <= 0 {
		threshold = 70
	}
	// Default to 2 participants (pairs) if not specified
	if participantCount == 0 {
		participantCount = 2
	}

	cacheKey := cache.GenerateKey("home:high_risk_cobidders", struct {
		FromYear         int32
		ToYear           int32
		Threshold        float64
		ParticipantCount int32
	}{fromYear, toYear, threshold, participantCount})
	var cached HighRiskCobiddersResult
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return &cached, nil
	}

	data, err := s.repo.GetHighRiskCobiddersByYear(
		ctx,
		fromYear,
		toYear,
		threshold,
		participantCount,
	)
	if err != nil {
		return nil, err
	}

	years := make([]HighRiskCobiddersYearStats, 0, len(data))
	for _, d := range data {
		years = append(years, HighRiskCobiddersYearStats{
			Year:      d.Year,
			PairCount: d.PairCount,
		})
	}

	result := &HighRiskCobiddersResult{
		Years:     years,
		Threshold: threshold,
	}

	_ = s.cache.Set(ctx, cacheKey, result)
	return result, nil
}

// === Partnership by Trade Method ===

// TradeMethodPartnershipData holds partnership data for a single trade method.
type TradeMethodPartnershipData struct {
	TradeMethod string
	Years       []PartnershipYearData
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
	cacheKey := cache.GenerateKey("home:partnership_by_trade_method", struct {
		FromYear int32
		ToYear   int32
	}{fromYear, toYear})
	var cached PartnershipByTradeMethodResult
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return &cached, nil
	}

	data, err := s.repo.GetPartnershipByTradeMethod(ctx, fromYear, toYear)
	if err != nil {
		return nil, err
	}

	tradeMethods := make([]TradeMethodPartnershipData, 0, len(data.TradeMethods))
	for _, tm := range data.TradeMethods {
		years := make([]PartnershipYearData, 0, len(tm.Years))
		for _, y := range tm.Years {
			years = append(years, PartnershipYearData{
				Year:  y.Year,
				Count: y.Count,
			})
		}
		tradeMethods = append(tradeMethods, TradeMethodPartnershipData{
			TradeMethod: tm.TradeMethod,
			Years:       years,
		})
	}

	result := &PartnershipByTradeMethodResult{
		TradeMethods:          tradeMethods,
		AvailableTradeMethods: data.AvailableTradeMethods,
	}

	_ = s.cache.Set(ctx, cacheKey, result)
	return result, nil
}

// === Regional Trends ===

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
	cacheKey := cache.GenerateKey("home:indicators_by_year_and_region", struct {
		RegionID int32
		FromYear int32
		ToYear   int32
	}{regionID, fromYear, toYear})
	var cached RegionalTrendsResult
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return &cached, nil
	}

	data, err := s.repo.GetIndicatorsByYearAndRegion(ctx, regionID, fromYear, toYear)
	if err != nil {
		return nil, err
	}

	indicators := make([]IndicatorYearData, 0, len(data.Indicators))
	for _, ind := range data.Indicators {
		years := make([]YearCount, 0, len(ind.Years))
		for _, y := range ind.Years {
			years = append(years, YearCount{
				Year:  y.Year,
				Count: y.Count,
			})
		}
		indicators = append(indicators, IndicatorYearData{
			Indicator: ind.Indicator,
			Label:     ind.Label,
			Years:     years,
		})
	}

	contractsByYear := make([]YearCount, 0, len(data.ContractsByYear))
	for _, c := range data.ContractsByYear {
		contractsByYear = append(contractsByYear, YearCount{
			Year:  c.Year,
			Count: c.Count,
		})
	}

	// Map normalization bases
	contracts10M := make([]YearCount, 0, len(data.Contracts10MByYears))
	for _, c := range data.Contracts10MByYears {
		contracts10M = append(contracts10M, YearCount{Year: c.Year, Count: c.Count})
	}

	directContracts := make([]YearCount, 0, len(data.DirectContractsByYears))
	for _, c := range data.DirectContractsByYears {
		directContracts = append(directContracts, YearCount{Year: c.Year, Count: c.Count})
	}

	items100K := make([]YearCount, 0, len(data.Items100KByYears))
	for _, c := range data.Items100KByYears {
		items100K = append(items100K, YearCount{Year: c.Year, Count: c.Count})
	}

	uniquePairs := make([]YearCount, 0, len(data.UniquePairsByYears))
	for _, c := range data.UniquePairsByYears {
		uniquePairs = append(uniquePairs, YearCount{Year: c.Year, Count: c.Count})
	}

	result := &RegionalTrendsResult{
		RegionID:               data.RegionID,
		RegionName:             data.RegionName,
		Indicators:             indicators,
		ContractsByYear:        contractsByYear,
		Contracts10MByYears:    contracts10M,
		DirectContractsByYears: directContracts,
		Items100KByYears:       items100K,
		UniquePairsByYears:     uniquePairs,
	}

	_ = s.cache.Set(ctx, cacheKey, result)
	return result, nil
}
