package home

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

const (
	StatusPending    = 1
	StatusInProgress = 2
	StatusResolved   = 3
	StatusRejected   = 4
)

const (
	million  = 1000000
	thousand = 1000
)

type Repository struct {
	queries Queries
}

func NewRepository(queries Queries) *Repository {
	return &Repository{queries: queries}
}

type IndicatorStatusCounts struct {
	Pending    int64
	InProgress int64
	Resolved   int64
	Rejected   int64
}

type IndicatorSummary struct {
	Indicator   string
	Label       string
	Route       string
	Counts      IndicatorStatusCounts
	LastUpdated *time.Time
}

type MyTask struct {
	Indicator   string
	EntityID    int64
	Description string
	MainValue   string
	AssignedAt  time.Time
	RegionID    int32
}

type ActivityItem struct {
	ID             int64
	Timestamp      time.Time
	Action         string
	Indicator      string
	IndicatorLabel string
	EntityID       int64
	Comment        *string
	Username       string
	RegionID       int32
}

type DecisionItem struct {
	Indicator      string
	IndicatorLabel string
	EntityID       int64
	Status         string
	ResolvedBy     string
	ResolvedAt     time.Time
	Comment        *string
	RegionID       int32
}

func (r *Repository) GetIndicatorsSummary(
	ctx context.Context,
	regions region.Regions,
	year int32,
) ([]IndicatorSummary, error) {
	const op = "home.Repository.GetIndicatorsSummary"

	definitions := homemodel.DashboardIndicators()
	indicatorIDs, _ := homemodel.IndicatorCatalogParams()
	countsRows, err := r.queries.ListIndicatorStatusCounts(
		ctx,
		db.ListIndicatorStatusCountsParams{
			StatusPending:    StatusPending,
			StatusInProgress: StatusInProgress,
			StatusResolved:   StatusResolved,
			StatusRejected:   StatusRejected,
			Year:             year,
			RegionIds:        activityRegionIDs(regions),
			IndicatorIds:     indicatorIDs,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: status counts: %w", op, err)
	}

	counts := make(map[string]IndicatorStatusCounts, len(countsRows))
	for _, row := range countsRows {
		counts[row.Indicator] = IndicatorStatusCounts{
			Pending: row.Pending, InProgress: row.InProgress,
			Resolved: row.Resolved, Rejected: row.Rejected,
		}
	}

	indicators := make([]string, 0, len(definitions))
	jobByIndicator := make(map[string]string, len(definitions))
	for _, definition := range definitions {
		indicators = append(indicators, definition.Indicator)
		jobByIndicator[definition.Indicator] = definition.JobName
	}
	updatedRows, err := r.queries.ListHomeIndicatorAnalyticsUpdatedAt(ctx, indicators)
	if err != nil {
		return nil, fmt.Errorf("%s: last updated: %w", op, err)
	}
	lastUpdated := make(map[string]*time.Time, len(updatedRows))
	for _, row := range updatedRows {
		if jobName, ok := jobByIndicator[row.Indicator]; ok {
			lastUpdated[jobName] = sqlcutil.TimestamptzPtr(row.UpdatedAt)
		}
	}

	result := make([]IndicatorSummary, 0, len(definitions))
	for _, definition := range definitions {
		result = append(result, IndicatorSummary{
			Indicator: definition.Indicator, Label: definition.Label,
			Route: definition.Route, Counts: counts[definition.Indicator],
			LastUpdated: lastUpdated[definition.JobName],
		})
	}
	return result, nil
}

func (r *Repository) GetVisualizationIndicatorsSummary(
	ctx context.Context,
	year int32,
) ([]IndicatorSummary, error) {
	const op = "home.Repository.GetVisualizationIndicatorsSummary"

	definitions := homemodel.IndicatorCatalog()
	indicatorIDs, _ := homemodel.IndicatorCatalogParams()
	rows, err := r.queries.ListIndicatorStatusCounts(
		ctx,
		db.ListIndicatorStatusCountsParams{
			StatusPending:    StatusPending,
			StatusInProgress: StatusInProgress,
			StatusResolved:   StatusResolved,
			StatusRejected:   StatusRejected,
			Year:             year,
			RegionIds:        []int32{},
			IndicatorIds:     indicatorIDs,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: status counts: %w", op, err)
	}

	counts := make(map[string]IndicatorStatusCounts, len(rows))
	for _, row := range rows {
		counts[row.Indicator] = IndicatorStatusCounts{
			Pending: row.Pending, InProgress: row.InProgress,
			Resolved: row.Resolved, Rejected: row.Rejected,
		}
	}

	result := make([]IndicatorSummary, 0, len(definitions))
	for _, definition := range definitions {
		result = append(result, IndicatorSummary{
			Indicator: definition.Indicator,
			Label:     definition.Label,
			Counts:    counts[definition.Indicator],
		})
	}
	return result, nil
}

func (r *Repository) GetMyTasks(
	ctx context.Context,
	username string,
	regions region.Regions,
	allowedIndicatorIDs []string,
	limit int32,
) ([]MyTask, int64, error) {
	const op = "home.Repository.GetMyTasks"

	indicatorIDs, _ := homemodel.IndicatorCatalogParams()
	rows, err := r.queries.ListHomeMyTasks(ctx, db.ListHomeMyTasksParams{
		Status: StatusInProgress, Username: &username, RegionIds: activityRegionIDs(regions),
		LimitCount: limit, IndicatorIds: indicatorIDs,
		AllowedIndicatorIds: allowedIndicatorIDs,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	var (
		total            int64
		hasUnexpectedRow bool
	)
	tasks := make([]MyTask, 0, min(len(rows), int(limit)))
	for _, row := range rows {
		if !isAllowedTaskIndicator(row.Indicator, allowedIndicatorIDs) {
			hasUnexpectedRow = true
			continue
		}
		if len(tasks) == 0 {
			total = row.TotalCount
		} else if total != row.TotalCount {
			hasUnexpectedRow = true
		}
		tasks = append(tasks, MyTask{
			Indicator: row.Indicator, EntityID: row.EntityID, Description: row.Description,
			MainValue:  formatMainValue(row.MainValue, row.Indicator),
			AssignedAt: row.AssignedAt.Time, RegionID: row.RegionID,
		})
	}
	if hasUnexpectedRow {
		total = int64(len(tasks))
	}
	return tasks, total, nil
}

func (r *Repository) GetMyActivity(
	ctx context.Context,
	username string,
	regions region.Regions,
	indicatorIDs []int32,
	limit int32,
) ([]ActivityItem, error) {
	const op = "home.Repository.GetMyActivity"

	return r.listActivity(ctx, db.ListHomeActivityParams{
		RegionIds: activityRegionIDs(regions), LimitCount: limit,
		IndicatorIds: indicatorIDs, Username: &username, Statuses: []int32{},
	}, op)
}

func (r *Repository) GetRecentDecisions(
	ctx context.Context,
	regions region.Regions,
	indicatorIDs []int32,
	limit int32,
) ([]DecisionItem, error) {
	const op = "home.Repository.GetRecentDecisions"

	rows, err := r.queries.ListHomeActivity(ctx, db.ListHomeActivityParams{
		RegionIds: activityRegionIDs(regions), LimitCount: limit,
		IndicatorIds: indicatorIDs, Statuses: []int32{StatusResolved, StatusRejected},
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	items := make([]DecisionItem, 0, len(rows))
	for _, row := range rows {
		definition, ok := indicatormodel.LookupLegacyEvent(row.Indicator)
		if !ok {
			continue
		}
		item := DecisionItem{
			Indicator: definition.Indicator, IndicatorLabel: definition.Label,
			EntityID: row.IndicatorID, ResolvedBy: row.Login,
			ResolvedAt: row.CreatedAt.Time, Comment: row.Reason, RegionID: row.RegionID,
		}
		if row.Status == StatusResolved {
			item.Status = "RESOLVED"
		} else {
			item.Status = "REJECTED"
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *Repository) GetAllTasks(
	ctx context.Context,
	regions region.Regions,
	allowedIndicatorIDs []string,
	assignedTo *string,
	limit int32,
) ([]MyTask, int64, error) {
	const op = "home.Repository.GetAllTasks"

	if assignedTo != nil && *assignedTo == "" {
		assignedTo = nil
	}
	indicatorIDs, _ := homemodel.IndicatorCatalogParams()
	params := db.ListHomeAllTasksParams{
		Status: StatusInProgress, RegionIds: activityRegionIDs(regions),
		AssignedTo: assignedTo, LimitCount: limit, IndicatorIds: indicatorIDs,
		AllowedIndicatorIds: allowedIndicatorIDs,
	}
	rows, err := r.queries.ListHomeAllTasks(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: list: %w", op, err)
	}
	total, err := r.queries.CountHomeAllTasks(ctx, db.CountHomeAllTasksParams{
		Status: params.Status, RegionIds: params.RegionIds, AssignedTo: params.AssignedTo,
		IndicatorIds: params.IndicatorIds, AllowedIndicatorIds: params.AllowedIndicatorIds,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("%s: count: %w", op, err)
	}

	tasks := make([]MyTask, 0, min(len(rows), int(limit)))
	for _, row := range rows {
		if !isAllowedTaskIndicator(row.Indicator, allowedIndicatorIDs) {
			continue
		}
		tasks = append(tasks, MyTask{
			Indicator: row.Indicator, EntityID: row.EntityID, Description: row.Description,
			MainValue:  formatMainValue(row.MainValue, row.Indicator),
			AssignedAt: row.AssignedAt.Time, RegionID: row.RegionID,
		})
	}
	if len(tasks) > int(limit) {
		tasks = tasks[:limit]
	}
	return tasks, total, nil
}

func isAllowedTaskIndicator(indicatorID string, allowedIndicatorIDs []string) bool {
	definition, ok := indicatormodel.Lookup(indicatorID)
	if !ok || !definition.Task {
		return false
	}
	for _, allowedIndicatorID := range allowedIndicatorIDs {
		if indicatorID == allowedIndicatorID {
			return true
		}
	}
	return false
}

func (r *Repository) GetTeamActivity(
	ctx context.Context,
	username *string,
	regions region.Regions,
	indicatorIDs []int32,
	limit int32,
) ([]ActivityItem, error) {
	const op = "home.Repository.GetTeamActivity"

	if username != nil && *username == "" {
		username = nil
	}
	return r.listActivity(ctx, db.ListHomeActivityParams{
		RegionIds: activityRegionIDs(regions), LimitCount: limit,
		IndicatorIds: indicatorIDs, Username: username, Statuses: []int32{},
	}, op)
}

func (r *Repository) listActivity(
	ctx context.Context,
	params db.ListHomeActivityParams,
	op string,
) ([]ActivityItem, error) {
	rows, err := r.queries.ListHomeActivity(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	items := make([]ActivityItem, 0, len(rows))
	for _, row := range rows {
		definition, ok := indicatormodel.LookupLegacyEvent(row.Indicator)
		if !ok {
			continue
		}
		items = append(items, ActivityItem{
			ID: row.ID, Timestamp: row.CreatedAt.Time, Action: statusToAction(row.Status),
			Indicator: definition.Indicator, IndicatorLabel: definition.Label,
			EntityID: row.IndicatorID, Comment: row.Reason, Username: row.Login,
			RegionID: row.RegionID,
		})
	}
	return items, nil
}

func activityRegionIDs(regions region.Regions) []int32 {
	regionIDs, _ := regions.AccessFilterInt32s()
	return regionIDs
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "home.Repository.GetAvailableYears"
	years, err := r.queries.ListHomeAvailableYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return years, nil
}

func formatMainValue(value float64, indicator string) string {
	switch indicator {
	case homemodel.IndicatorContractSumIncrease,
		homemodel.IndicatorSuperDumping,
		homemodel.IndicatorMinimalDumping,
		homemodel.IndicatorAnomalousPrices,
		homemodel.IndicatorJointBidders:
		return formatPercent(value)
	case homemodel.IndicatorAcceleratedPayments, homemodel.IndicatorContractFragmentation:
		return formatMoney(value)
	case homemodel.IndicatorPartnershipIntensity:
		return formatCount(int(value))
	default:
		return formatPercent(value)
	}
}

func formatPercent(value float64) string {
	sign := ""
	if value > 0 {
		sign = "+"
	}
	return sign + formatFloatValue(value) + "%"
}

func formatFloatValue(value float64) string {
	return strconv.FormatFloat(value, 'f', 1, 64)
}

func formatMoney(value float64) string {
	if value >= million {
		return formatFloatValue(value/million) + "M ₸"
	}
	if value >= thousand {
		return formatFloatValue(value/thousand) + "K ₸"
	}
	return formatFloatValue(value) + " ₸"
}

func formatCount(count int) string {
	return strconv.Itoa(count) + " контр."
}

func statusToAction(status int32) string {
	switch status {
	case StatusPending:
		return "created"
	case StatusInProgress:
		return "took_in_progress"
	case StatusResolved:
		return "resolved"
	case StatusRejected:
		return "rejected"
	default:
		return "unknown"
	}
}

type IndicatorYearData struct {
	Indicator string
	Label     string
	Years     []YearCount
}

type YearCount struct {
	Year  int32
	Count int64
}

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

type IndicatorCount struct {
	Indicator string
	Label     string
	Count     int64
}

func (r *Repository) GetIndicatorsByYear(
	ctx context.Context,
	fromYear, toYear int32,
) ([]IndicatorYearData, error) {
	rows, err := r.queries.ListHomeIndicatorsByYear(ctx, db.ListHomeIndicatorsByYearParams{
		FromYear: fromYear, ToYear: toYear,
	})
	if err != nil || len(rows) == 0 {
		return nil, nil
	}
	indicatorMap := make(map[string]*IndicatorYearData)
	order := make([]string, 0)
	for _, row := range rows {
		if _, ok := indicatorMap[row.Indicator]; !ok {
			indicatorMap[row.Indicator] = &IndicatorYearData{
				Indicator: row.Indicator,
				Label:     row.Label,
			}
			order = append(order, row.Indicator)
		}
		indicatorMap[row.Indicator].Years = append(
			indicatorMap[row.Indicator].Years,
			YearCount{Year: row.FinYear, Count: row.PendingCount},
		)
	}
	result := make([]IndicatorYearData, 0, len(order))
	for _, indicator := range order {
		result = append(result, *indicatorMap[indicator])
	}
	return result, nil
}

func (r *Repository) GetProtectedIndicatorsByYear(
	ctx context.Context,
	fromYear, toYear int32,
	allowedIndicatorIDs []string,
) ([]IndicatorYearData, error) {
	definitions := indicatormodel.Catalog()
	indicatorIDs := make([]string, 0, 3)
	indicatorLabels := make([]string, 0, 3)
	for _, definition := range definitions {
		if definition.Access == indicatormodel.AccessAdminFeature {
			indicatorIDs = append(indicatorIDs, definition.Indicator)
			indicatorLabels = append(indicatorLabels, definition.Label)
		}
	}

	rows, err := r.queries.ListProtectedHomeIndicatorsByYear(
		ctx,
		db.ListProtectedHomeIndicatorsByYearParams{
			IndicatorIds:        indicatorIDs,
			IndicatorLabels:     indicatorLabels,
			StatusPending:       StatusPending,
			AllowedIndicatorIds: allowedIndicatorIDs,
			FromYear:            fromYear,
			ToYear:              toYear,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("home.Repository.GetProtectedIndicatorsByYear: %w", err)
	}

	indicatorMap := make(map[string]*IndicatorYearData)
	for _, row := range rows {
		if _, ok := indicatorMap[row.Indicator]; !ok {
			indicatorMap[row.Indicator] = &IndicatorYearData{
				Indicator: row.Indicator,
				Label:     row.Label,
			}
		}
		indicatorMap[row.Indicator].Years = append(
			indicatorMap[row.Indicator].Years,
			YearCount{Year: row.FinYear, Count: row.PendingCount},
		)
	}
	result := make([]IndicatorYearData, 0, len(indicatorMap))
	for _, indicator := range indicatorIDs {
		if item, ok := indicatorMap[indicator]; ok {
			result = append(result, *item)
		}
	}
	return result, nil
}

func (r *Repository) GetIndicatorsByRegion(
	ctx context.Context,
	year *int32,
) ([]RegionIndicatorData, error) {
	const op = "home.Repository.GetIndicatorsByRegion"
	if year != nil && *year > 0 {
		if result := r.tryIndicatorsByRegionFromCache(ctx, *year); result != nil {
			return result, nil
		}
	}
	if year == nil {
		return nil, nil
	}

	regions, err := r.queries.ListHomeRegions(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: regions: %w", op, err)
	}
	indicatorIDs, indicatorLabels := homemodel.IndicatorCatalogParams()
	result := make([]RegionIndicatorData, 0, len(regions))
	for _, regionRow := range regions {
		indicatorRows, queryErr := r.queries.ListPendingHomeIndicatorsForRegion(
			ctx,
			db.ListPendingHomeIndicatorsForRegionParams{
				Status: StatusPending, RegionID: regionRow.RegionID, Year: *year,
				IndicatorIds: indicatorIDs, IndicatorLabels: indicatorLabels,
			},
		)
		if queryErr != nil {
			return nil, fmt.Errorf("%s: indicators: %w", op, queryErr)
		}
		indicators := make([]IndicatorCount, 0, len(indicatorRows))
		for _, row := range indicatorRows {
			indicators = append(indicators, IndicatorCount{
				Indicator: row.Indicator, Label: row.Label, Count: row.IndicatorCount,
			})
		}
		total, totalErr := r.getRegionContractsCount(ctx, regionRow.RegionID, year)
		if totalErr != nil {
			return nil, fmt.Errorf("%s: contracts: %w", op, totalErr)
		}
		result = append(result, RegionIndicatorData{
			RegionID: regionRow.RegionID, RegionName: regionRow.RegionName,
			Indicators: indicators, TotalContracts: total,
		})
	}
	return result, nil
}

func (r *Repository) tryIndicatorsByRegionFromCache(
	ctx context.Context,
	year int32,
) []RegionIndicatorData {
	rows, err := r.queries.ListHomeIndicatorsByRegion(ctx, year)
	if err != nil || len(rows) == 0 {
		return nil
	}
	regionMap := make(map[int32]*RegionIndicatorData)
	order := make([]int32, 0)
	for _, row := range rows {
		if _, ok := regionMap[row.RegionID]; !ok {
			regionMap[row.RegionID] = &RegionIndicatorData{
				RegionID: row.RegionID, RegionName: row.RegionName,
				TotalContracts: row.TotalContracts, Contracts10MCount: row.Contracts10mCount,
				DirectContractsCount: row.DirectContractsCount,
				Items100KCount:       row.Items100kCount, UniquePairsCount: row.UniquePairsCount,
			}
			order = append(order, row.RegionID)
		}
		regionMap[row.RegionID].Indicators = append(
			regionMap[row.RegionID].Indicators,
			IndicatorCount{Indicator: row.Indicator, Label: row.Label, Count: row.PendingCount},
		)
	}
	result := make([]RegionIndicatorData, 0, len(order))
	for _, regionID := range order {
		result = append(result, *regionMap[regionID])
	}
	return result
}

func (r *Repository) getRegionContractsCount(
	ctx context.Context,
	regionID int32,
	year *int32,
) (int64, error) {
	var (
		count int64
		err   error
	)
	if year != nil && *year > 0 {
		count, err = r.queries.GetHomeRegionContractsCountByYear(
			ctx,
			db.GetHomeRegionContractsCountByYearParams{RegionID: regionID, Year: *year},
		)
	} else {
		count, err = r.queries.GetHomeRegionContractsCount(ctx, regionID)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return count, err
}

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

type MarketStatsResult struct {
	Years          []MarketYearStats
	TotalContracts int64
	TotalCustomers int64
	TotalSuppliers int64
}

func (r *Repository) GetMarketStatsByYear(
	ctx context.Context,
	fromYear, toYear int32,
) (*MarketStatsResult, error) {
	rows, err := r.queries.ListHomeMarketStats(ctx, db.ListHomeMarketStatsParams{
		FromYear: fromYear, ToYear: toYear,
	})
	if err != nil || len(rows) == 0 {
		return &MarketStatsResult{Years: []MarketYearStats{}}, nil
	}
	result := &MarketStatsResult{Years: make([]MarketYearStats, 0, len(rows))}
	for _, row := range rows {
		result.Years = append(result.Years, MarketYearStats{
			Year: row.FinYear, ContractCount: row.ContractCount,
			UniqueSuppliers: row.UniqueSuppliers, UniqueCustomers: row.UniqueCustomers,
			Contracts10MCount:    row.Contracts10mCount,
			DirectContractsCount: row.DirectContractsCount,
			Items100KCount:       row.Items100kCount, UniquePairsCount: row.UniquePairsCount,
		})
		result.TotalContracts += row.ContractCount
		result.TotalSuppliers += row.UniqueSuppliers
		result.TotalCustomers += row.UniqueCustomers
	}
	return result, nil
}

type TenderCompetitionYearStats struct {
	Year            int32
	AvgParticipants float64
	TotalTenders    int64
}

func (r *Repository) GetTenderCompetitionByYear(
	ctx context.Context,
	fromYear, toYear int32,
	excludeDirectProcurement bool,
) ([]TenderCompetitionYearStats, error) {
	rows, err := r.queries.ListHomeTenderCompetition(ctx, db.ListHomeTenderCompetitionParams{
		ExcludeDirectProcurement: excludeDirectProcurement, FromYear: fromYear, ToYear: toYear,
	})
	if err != nil || len(rows) == 0 {
		return nil, nil
	}
	result := make([]TenderCompetitionYearStats, 0, len(rows))
	for _, row := range rows {
		result = append(result, TenderCompetitionYearStats{
			Year: row.FinYear, AvgParticipants: row.AvgParticipants, TotalTenders: row.TotalTenders,
		})
	}
	return result, nil
}

type ParticipantCountBucket struct {
	ParticipantCount int32
	TenderCount      int64
	Label            string
}

type TenderParticipantDistributionResult struct {
	Buckets      []ParticipantCountBucket
	TotalTenders int64
}

func (r *Repository) GetTenderParticipantDistribution(
	ctx context.Context,
	_ *int32,
	_ int32,
	excludeDirectProcurement bool,
) (*TenderParticipantDistributionResult, error) {
	rows, err := r.queries.ListHomeParticipantDistribution(ctx, excludeDirectProcurement)
	if err != nil || len(rows) == 0 {
		return &TenderParticipantDistributionResult{Buckets: []ParticipantCountBucket{}}, nil
	}
	result := &TenderParticipantDistributionResult{
		Buckets: make([]ParticipantCountBucket, 0, len(rows)),
	}
	for _, row := range rows {
		result.Buckets = append(result.Buckets, ParticipantCountBucket{
			ParticipantCount: row.ParticipantCount, TenderCount: row.TenderCount, Label: row.Label,
		})
		result.TotalTenders = row.TotalTenders
	}
	return result, nil
}

type HighRiskCobiddersYearStats struct {
	Year      int32
	PairCount int64
}

func (r *Repository) GetHighRiskCobiddersByYear(
	ctx context.Context,
	fromYear, toYear int32,
	threshold float64,
	participantCount int32,
) ([]HighRiskCobiddersYearStats, error) {
	const op = "home.Repository.GetHighRiskCobiddersByYear"
	if threshold <= 0 {
		threshold = 70
	}
	result := make([]HighRiskCobiddersYearStats, 0)
	switch participantCount {
	case common.ParticipantCountTriples:
		rows, err := r.queries.ListHomeHighRiskCobidderTriples(
			ctx,
			db.ListHomeHighRiskCobidderTriplesParams{
				FromYear:  fromYear,
				ToYear:    toYear,
				Threshold: threshold,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		for _, row := range rows {
			result = append(
				result,
				HighRiskCobiddersYearStats{Year: row.Year, PairCount: row.PairCount},
			)
		}
	case common.ParticipantCountQuadruples:
		rows, err := r.queries.ListHomeHighRiskCobidderQuadruples(
			ctx,
			db.ListHomeHighRiskCobidderQuadruplesParams{
				FromYear:  fromYear,
				ToYear:    toYear,
				Threshold: threshold,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		for _, row := range rows {
			result = append(
				result,
				HighRiskCobiddersYearStats{Year: row.Year, PairCount: row.PairCount},
			)
		}
	default:
		rows, err := r.queries.ListHomeHighRiskCobidderPairs(
			ctx,
			db.ListHomeHighRiskCobidderPairsParams{
				FromYear:  fromYear,
				ToYear:    toYear,
				Threshold: threshold,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		for _, row := range rows {
			result = append(
				result,
				HighRiskCobiddersYearStats{Year: row.Year, PairCount: row.PairCount},
			)
		}
	}
	return result, nil
}

type TradeMethodPartnershipData struct {
	TradeMethod   string
	TradeMethodKk string
	Years         []PartnershipYearData
}

type PartnershipYearData struct {
	Year  int32
	Count int64
}

type PartnershipByTradeMethodResult struct {
	TradeMethods          []TradeMethodPartnershipData
	AvailableTradeMethods []string
}

func (r *Repository) GetPartnershipByTradeMethod(
	ctx context.Context,
	fromYear, toYear int32,
) (*PartnershipByTradeMethodResult, error) {
	rows, err := r.queries.ListHomePartnershipByTradeMethod(
		ctx,
		db.ListHomePartnershipByTradeMethodParams{FromYear: fromYear, ToYear: toYear},
	)
	if err != nil || len(rows) == 0 {
		return &PartnershipByTradeMethodResult{}, nil
	}
	byMethod := make(map[string][]PartnershipYearData)
	kkByMethod := make(map[string]string)
	available := make([]string, 0)
	seen := make(map[string]bool)
	for _, row := range rows {
		if !seen[row.TradeMethod] {
			available = append(available, row.TradeMethod)
			seen[row.TradeMethod] = true
		}
		if row.TradeMethodKk != "" {
			kkByMethod[row.TradeMethod] = row.TradeMethodKk
		}
		byMethod[row.TradeMethod] = append(
			byMethod[row.TradeMethod],
			PartnershipYearData{Year: row.FinYear, Count: row.PairCount},
		)
	}
	tradeMethods := make([]TradeMethodPartnershipData, 0, len(available))
	for _, method := range available {
		tradeMethods = append(tradeMethods, TradeMethodPartnershipData{
			TradeMethod: method, TradeMethodKk: kkByMethod[method], Years: byMethod[method],
		})
	}
	return &PartnershipByTradeMethodResult{
		TradeMethods: tradeMethods, AvailableTradeMethods: available,
	}, nil
}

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

func (r *Repository) GetIndicatorsByYearAndRegion(
	ctx context.Context,
	regionID int32,
	fromYear, toYear int32,
) (*RegionalTrendsResult, error) {
	const op = "home.Repository.GetIndicatorsByYearAndRegion"
	indicatorIDs, indicatorLabels := homemodel.IndicatorCatalogParams()
	indicatorRows, err := r.queries.ListHomeRegionalIndicatorCounts(
		ctx,
		db.ListHomeRegionalIndicatorCountsParams{
			Status: StatusPending, RegionID: regionID, FromYear: fromYear, ToYear: toYear,
			IndicatorIds: indicatorIDs, IndicatorLabels: indicatorLabels,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: indicators: %w", op, err)
	}
	indicatorMap := make(map[string]*IndicatorYearData)
	for _, row := range indicatorRows {
		if _, ok := indicatorMap[row.Indicator]; !ok {
			indicatorMap[row.Indicator] = &IndicatorYearData{
				Indicator: row.Indicator, Label: row.Label, Years: []YearCount{},
			}
		}
		indicatorMap[row.Indicator].Years = append(
			indicatorMap[row.Indicator].Years,
			YearCount{Year: row.Year, Count: row.IndicatorCount},
		)
	}
	catalog := homemodel.IndicatorCatalog()
	indicators := make([]IndicatorYearData, 0, len(catalog))
	for _, definition := range catalog {
		if data, ok := indicatorMap[definition.Indicator]; ok {
			indicators = append(indicators, *data)
		}
	}
	result := &RegionalTrendsResult{
		RegionID: regionID, RegionName: r.getRegionName(regionID), Indicators: indicators,
		ContractsByYear: []YearCount{}, Contracts10MByYears: []YearCount{},
		DirectContractsByYears: []YearCount{}, Items100KByYears: []YearCount{},
		UniquePairsByYears: []YearCount{},
	}
	trendRows, trendErr := r.queries.ListHomeRegionalTrends(
		ctx,
		db.ListHomeRegionalTrendsParams{RegionID: regionID, FromYear: fromYear, ToYear: toYear},
	)
	if trendErr != nil || len(trendRows) == 0 {
		return result, nil
	}
	for _, row := range trendRows {
		result.ContractsByYear = append(
			result.ContractsByYear,
			YearCount{Year: row.FinYear, Count: row.ContractsCount},
		)
		result.Contracts10MByYears = append(
			result.Contracts10MByYears,
			YearCount{Year: row.FinYear, Count: row.Contracts10mCount},
		)
		result.DirectContractsByYears = append(
			result.DirectContractsByYears,
			YearCount{Year: row.FinYear, Count: row.DirectContractsCount},
		)
		result.Items100KByYears = append(
			result.Items100KByYears,
			YearCount{Year: row.FinYear, Count: row.Items100kCount},
		)
		result.UniquePairsByYears = append(
			result.UniquePairsByYears,
			YearCount{Year: row.FinYear, Count: row.UniquePairsCount},
		)
	}
	return result, nil
}

func (r *Repository) getRegionName(regionID int32) string {
	names := map[int32]string{
		1: "г. Астана", 2: "г. Алматы", 3: "г. Шымкент", 4: "Область Абай",
		5: "Акмолинская обл.", 6: "Актюбинская обл.", 7: "Алматинская обл.",
		8: "Атырауская обл.", 9: "ВКО", 10: "Жамбылская обл.", 11: "Жетісу",
		12: "ЗКО", 13: "Карагандинская обл.", 14: "Костанайская обл.",
		15: "Кызылординская обл.", 16: "Мангистауская обл.", 17: "Павлодарская обл.",
		18: "СКО", 19: "Туркестанская обл.", 20: "Ұлытау",
	}
	return names[regionID]
}
