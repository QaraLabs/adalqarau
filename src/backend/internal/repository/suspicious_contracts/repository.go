package suspiciouscontracts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"
)

var ErrHydrationLimitExceeded = errors.New("suspicious contract hydration limit exceeded")

const (
	defaultPageSize              = 50
	maxPageSize                  = 100
	defaultHistoryLimit          = 30
	maxHistoryLimit              = 500
	lowRiskLevel                 = "low"
	unknownRiskLevel             = "unknown"
	mediumRiskLevel              = "medium"
	highRiskLevel                = "high"
	scoreMin                     = 0
	scoreMax                     = 100
	topReasonsLimit              = 3
	roundScale                   = 100.0
	singleParticipantThreshold   = 1
	twoParticipantsThreshold     = 2
	threeParticipantsThreshold   = 3
	fiveContractsThreshold       = 5
	highConcentrationThreshold   = 80.0
	mediumConcentrationThreshold = 60.0
	lowConcentrationThreshold    = 40.0
	cleanupHistoryDefaultDays    = 90
	contributionHighScoreValue   = 100
	contributionMediumScoreValue = 70
	contributionLowScoreValue    = 40
	dumpingCompositionThreshold  = 20.0
	sumIncreaseThreshold         = 15.0
	firstIncreaseMaxDays         = 120
	recalculationBatchLimit      = 10000
	recalculationRefreshReserve  = 30 * time.Minute
	suspiciousCronEntityType     = "suspicious_contracts"
	suspiciousScoreVersion       = 2
)

type recalcCandidate struct {
	contractID         int64
	contractNumber     string
	trdBuyID           int64
	customerBIN        string
	supplierBIN        string
	contractSum        float64
	faktSum            float64
	statusID           int64
	lastUpdateDate     time.Time
	participants       int
	siblingsCount      int
	concentration      float64
	dumpingPercent     float64
	sumIncreasePercent float64
	firstIncreaseDays  int
	roadmapSignals     []byte
}

type roadmapSignal struct {
	Factor string `json:"factor"`
	Reason string `json:"reason"`
}

type scoreUpdate struct {
	ContractID      int64                                  `json:"contract_id"`
	Score           int                                    `json:"score"`
	RiskLevel       string                                 `json:"risk_level"`
	FactorBreakdown []suspicious_contracts.FactorBreakdown `json:"factor_breakdown"`
	TopReasons      []string                               `json:"top_reasons"`
}

func (r *Repository) ListFilterOptions(ctx context.Context) ([]int32, []string, error) {
	years, err := r.queries.ListSuspiciousContractFilterYears(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("suspicious contract filter years: %w", err)
	}
	methods, err := r.queries.ListSuspiciousContractFilterTradeMethods(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("suspicious contract filter trade methods: %w", err)
	}
	return years, methods, nil
}

func (r *Repository) ScoringBackfillInProgress(ctx context.Context) (bool, error) {
	pending, err := r.queries.GetSuspiciousScoringBackfillInProgress(ctx)
	if err != nil {
		return false, fmt.Errorf("get suspicious scoring backfill state: %w", err)
	}
	return pending == nil || *pending, nil
}

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

type Repository struct {
	txSource             TxSource
	queries              Queries
	queriesForTx         func(pgx.Tx) Queries
	indicatorWeightsMu   sync.RWMutex
	indicatorWeightsDone bool
}

func NewRepository(
	txSource TxSource,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
) *Repository {
	return &Repository{txSource: txSource, queries: queries, queriesForTx: queriesForTx}
}

func (r *Repository) hasPartnershipIntensityTable(ctx context.Context) (bool, error) {
	return r.queries.HasPartnershipIntensityTable(ctx, db.HasPartnershipIntensityTableParams{
		SchemaName: "partnerships",
		TableName:  "partnership_intensity_years",
	})
}

func (r *Repository) RecalculateScores(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) error {
	const op = "suspicious_contracts.Repository.RecalculateScores"

	finalStatusIDs := lo.Map(cfg.FinalStatusIds, func(id int, _ int) int64 { return int64(id) })
	preventiveStatusIDs := lo.Map(
		cfg.PreventiveStatusIds,
		func(id int, _ int) int64 { return int64(id) },
	)
	params := db.ListSuspiciousRecalcCandidatesWithPartnershipParams{
		UsePreventive:           len(preventiveStatusIDs) > 0,
		PreventiveStatusIds:     preventiveStatusIDs,
		FinalStatusIds:          finalStatusIDs,
		LimitCount:              recalculationBatchLimit,
		CompetitiveTradeMethods: indicator.CompetitiveTradeMethods(),
	}
	checkpoint, err := r.queries.GetSuspiciousCronCheckpoint(ctx)
	if err != nil {
		return fmt.Errorf("%s: load recalculation checkpoint: %w", op, err)
	}
	hasPartnershipIntensity, err := r.hasPartnershipIntensityTable(ctx)
	if err != nil {
		return fmt.Errorf("%s: detect partnership_intensity_years table: %w", op, err)
	}
	weightRecords, err := r.loadIndicatorWeights(ctx, cfg)
	if err != nil {
		return fmt.Errorf("%s: failed to load indicator weights: %w", op, err)
	}
	batchCtx := ctx
	if deadline, ok := ctx.Deadline(); ok {
		var cancel context.CancelFunc
		batchCtx, cancel = context.WithDeadline(ctx, deadline.Add(-recalculationRefreshReserve))
		defer cancel()
	}

	updated := 0
	complete := false
	for batchCtx.Err() == nil {
		params.AfterID = checkpoint
		candidates, loadErr := r.loadRecalculationCandidates(batchCtx, params, hasPartnershipIntensity)
		if loadErr != nil {
			if batchCtx.Err() != nil && ctx.Err() == nil {
				break
			}
			return fmt.Errorf("%s: %w", op, loadErr)
		}
		if len(candidates) == 0 {
			complete = true
			break
		}
		updates := make([]scoreUpdate, 0, len(candidates))
		nextCheckpoint := checkpoint
		for _, candidate := range candidates {
			update, prepareErr := prepareCandidateScore(candidate, cfg, weightRecords)
			if prepareErr != nil {
				return fmt.Errorf("%s: %w", op, prepareErr)
			}
			updates = append(updates, update)
			nextCheckpoint = max(nextCheckpoint, candidate.contractID)
		}
		if batchCtx.Err() != nil {
			break
		}
		if err = r.persistScoreBatch(batchCtx, updates, nextCheckpoint); err != nil {
			if batchCtx.Err() != nil && ctx.Err() == nil {
				break
			}
			return fmt.Errorf("%s: %w", op, err)
		}
		checkpoint = nextCheckpoint
		updated += len(updates)
	}
	if ctx.Err() != nil {
		return fmt.Errorf("%s: %w", op, ctx.Err())
	}
	if complete {
		checkpoint = 0
	}
	if err = r.finishRecalculation(ctx, preventiveStatusIDs, finalStatusIDs, checkpoint); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	logger.Info(ctx,
		"Suspicious score recalculation pass finished",
		"op", op,
		"updated_contracts", updated,
		"algorithm_version", suspiciousScoreVersion,
		"complete", complete,
		"checkpoint", checkpoint,
		"preventive_statuses", len(preventiveStatusIDs),
		"excluded_final_statuses", len(finalStatusIDs),
	)
	if !complete {
		return suspicious_contracts.ErrRecalculationPending
	}
	return nil
}

func (r *Repository) persistScoreBatch(ctx context.Context, updates []scoreUpdate, checkpoint int64) error {
	encoded, err := json.Marshal(updates)
	if err != nil {
		return fmt.Errorf("encode score batch: %w", err)
	}
	tx, err := r.txSource.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin score batch: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	queries := r.queriesForTx(tx)
	if err = queries.UpsertSuspiciousContractScoresBatch(ctx, encoded); err != nil {
		return fmt.Errorf("upsert score batch: %w", err)
	}
	if err = queries.UpsertSuspiciousCronInfo(ctx, db.UpsertSuspiciousCronInfoParams{
		EntityType: suspiciousCronEntityType, LastProcessedID: checkpoint,
	}); err != nil {
		return fmt.Errorf("update score checkpoint: %w", err)
	}
	return tx.Commit(ctx)
}

func (r *Repository) finishRecalculation(ctx context.Context, preventiveStatusIDs, finalStatusIDs []int64, checkpoint int64) error {
	tx, err := r.txSource.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin score finalization: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err = finalizeRecalculation(ctx, r.queriesForTx(tx), preventiveStatusIDs, finalStatusIDs, checkpoint); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repository) loadRecalculationCandidates(
	ctx context.Context,
	params db.ListSuspiciousRecalcCandidatesWithPartnershipParams,
	hasPartnershipIntensity bool,
) ([]recalcCandidate, error) {
	if hasPartnershipIntensity {
		rows, queryErr := r.queries.ListSuspiciousRecalcCandidatesWithPartnership(ctx, params)
		if queryErr != nil {
			return nil, fmt.Errorf("failed to load candidate contracts: %w", queryErr)
		}
		candidates := make([]recalcCandidate, 0, len(rows))
		for _, row := range rows {
			candidates = append(candidates, mapPartnershipCandidate(row))
		}
		return candidates, nil
	}

	logger.Warn(ctx, "partnership_intensity_years table is missing; link concentration factor will be zero", "op", "suspicious_contracts.Repository.RecalculateScores")
	rows, err := r.queries.ListSuspiciousRecalcCandidatesWithoutPartnership(
		ctx,
		db.ListSuspiciousRecalcCandidatesWithoutPartnershipParams(params),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load candidate contracts: %w", err)
	}
	candidates := make([]recalcCandidate, 0, len(rows))
	for _, row := range rows {
		candidates = append(candidates, mapNonPartnershipCandidate(row))
	}
	return candidates, nil
}

func mapPartnershipCandidate(row db.ListSuspiciousRecalcCandidatesWithPartnershipRow) recalcCandidate {
	return recalcCandidate{
		contractID: row.ID, contractNumber: row.ContractNumber, trdBuyID: row.TrdBuyID,
		customerBIN: row.CustomerBin, supplierBIN: row.SupplierBin,
		contractSum: row.ContractSum, faktSum: row.FaktSum, statusID: row.StatusID,
		lastUpdateDate: row.LastUpdateDate.Time, participants: int(row.ParticipantCount),
		siblingsCount: int(row.SiblingsCount), concentration: row.Concentration,
		dumpingPercent:     row.DumpingPercentage,
		sumIncreasePercent: row.SumIncreasePercentage,
		firstIncreaseDays:  int(row.FirstIncreaseDays),
		roadmapSignals:     row.RoadmapSignals,
	}
}

func mapNonPartnershipCandidate(row db.ListSuspiciousRecalcCandidatesWithoutPartnershipRow) recalcCandidate {
	return recalcCandidate{
		contractID: row.ID, contractNumber: row.ContractNumber, trdBuyID: row.TrdBuyID,
		customerBIN: row.CustomerBin, supplierBIN: row.SupplierBin,
		contractSum: row.ContractSum, faktSum: row.FaktSum, statusID: row.StatusID,
		lastUpdateDate: row.LastUpdateDate.Time, participants: int(row.ParticipantCount),
		siblingsCount: int(row.SiblingsCount), concentration: row.Concentration,
		dumpingPercent:     row.DumpingPercentage,
		sumIncreasePercent: row.SumIncreasePercentage,
		firstIncreaseDays:  int(row.FirstIncreaseDays),
		roadmapSignals:     row.RoadmapSignals,
	}
}

func prepareCandidateScore(
	candidate recalcCandidate,
	cfg config.ConfigSuspiciousContracts,
	weightRecords map[string]indicatorWeightRecord,
) (scoreUpdate, error) {
	var roadmapSignals []roadmapSignal
	if err := json.Unmarshal(candidate.roadmapSignals, &roadmapSignals); err != nil {
		return scoreUpdate{}, fmt.Errorf("decode roadmap signals for contract %d: %w", candidate.contractID, err)
	}
	score, riskLevel, breakdown, topReasons := calculateScore(
		cfg,
		weightRecords,
		candidate.contractSum,
		candidate.faktSum,
		candidate.trdBuyID,
		candidate.participants,
		candidate.siblingsCount,
		candidate.concentration,
		candidate.dumpingPercent,
		candidate.sumIncreasePercent,
		candidate.firstIncreaseDays,
		roadmapSignals...,
	)
	return scoreUpdate{
		ContractID: candidate.contractID, Score: score, RiskLevel: riskLevel,
		FactorBreakdown: breakdown, TopReasons: topReasons,
	}, nil
}

func finalizeRecalculation(
	ctx context.Context,
	queries Queries,
	preventiveStatusIDs []int64,
	finalStatusIDs []int64,
	checkpoint int64,
) error {
	if len(preventiveStatusIDs) > 0 {
		if err := queries.DeleteSuspiciousScoresOutsidePreventiveStatuses(ctx, preventiveStatusIDs); err != nil {
			return fmt.Errorf("failed cleaning non-preventive rows: %w", err)
		}
	} else if err := queries.DeleteSuspiciousScoresInFinalStatuses(ctx, finalStatusIDs); err != nil {
		return fmt.Errorf("failed cleaning finalized rows: %w", err)
	}
	if err := queries.UpsertSuspiciousCronInfo(ctx, db.UpsertSuspiciousCronInfoParams{
		EntityType: suspiciousCronEntityType, LastProcessedID: checkpoint,
	}); err != nil {
		return fmt.Errorf("failed updating cron_info: %w", err)
	}
	return nil
}

func (r *Repository) CleanupHistory(ctx context.Context, keepDays int) error {
	const op = "suspicious_contracts.Repository.CleanupHistory"

	if keepDays <= 0 {
		keepDays = cleanupHistoryDefaultDays
	}
	err := r.queries.CleanupSuspiciousScoreHistory(ctx, int32(keepDays))
	if err != nil {
		return fmt.Errorf("%s: failed to cleanup score history: %w", op, err)
	}
	return nil
}

func (r *Repository) ListExportBatch(
	ctx context.Context,
	filter suspicious_contracts.ListFilter,
	allowedRegionIDs []int64,
	afterID int64,
	limit int32,
	preventiveStatusIDs []int64,
	finalStatusIDs []int64,
) ([]suspicious_contracts.Contract, error) {
	rows, err := r.queries.ListSuspiciousContractsExportBatch(ctx, db.ListSuspiciousContractsExportBatchParams{
		AfterID: afterID, UsePreventive: len(preventiveStatusIDs) > 0,
		PreventiveStatusIds: preventiveStatusIDs, FinalStatusIds: finalStatusIDs,
		UseAllowedRegions: len(allowedRegionIDs) > 0, AllowedRegionIds: allowedRegionIDs,
		YearIds: nonNilInt32s(filter.Years), MonthIds: nonNilInt32s(filter.Months), RegionIds: nonNilInt32s(filter.RegionIDs),
		TradeMethodNames: nonNilStrings(filter.TradeMethods),
		MinScore:         intPtrToInt32Ptr(filter.MinScore), MaxScore: intPtrToInt32Ptr(filter.MaxScore),
		CustomerSearch: stringPtr(filter.CustomerName, filter.CustomerBIN),
		SupplierSearch: stringPtr(filter.SupplierName, filter.SupplierBIN),
		IDSearchID:     filter.ContractID, IDSearchText: stringPtr(filter.TenderID),
		LimitCount: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list suspicious contracts export batch: %w", err)
	}
	items := make([]suspicious_contracts.Contract, 0, len(rows))
	for _, row := range rows {
		item := suspicious_contracts.Contract{
			ContractID: row.ID, ContractNumber: row.ContractNumber, CustomerBIN: row.CustomerBin,
			SupplierBIN: row.SupplierBin, ContractSum: row.ContractSum, StatusID: row.StatusID,
			Score: int(row.Score), RiskLevel: row.RiskLevel, LastUpdateDate: row.LastUpdateDate.Time,
		}
		if err = json.Unmarshal(row.TopReasons, &item.TopReasons); err != nil {
			return nil, fmt.Errorf("decode suspicious export top reasons: %w", err)
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *Repository) ListContracts(
	ctx context.Context,
	filter suspicious_contracts.ListFilter,
	preventiveStatusIDs []int64,
	finalStatusIDs []int64,
) ([]suspicious_contracts.Contract, int64, *time.Time, error) {
	const op = "suspicious_contracts.Repository.ListContracts"

	params, pageSize, _ := buildListContractsParams(filter, preventiveStatusIDs, finalStatusIDs)
	rows, err := r.queries.ListSuspiciousContracts(ctx, params)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: failed listing suspicious contracts: %w", op, err)
	}
	items := make([]suspicious_contracts.Contract, 0, pageSize)
	var total int64
	for _, row := range rows {
		total = row.TotalCount
		if !row.HasRow {
			continue
		}
		if row.ParticipantsOverflow {
			return nil, 0, nil, fmt.Errorf(
				"%s: %w: contract %d has more than 500 participants",
				op,
				ErrHydrationLimitExceeded,
				row.ID,
			)
		}
		item, decodeErr := decodeSuspiciousContractRow(row)
		if decodeErr != nil {
			return nil, 0, nil, fmt.Errorf("%s: %w", op, decodeErr)
		}
		items = append(items, item)
	}

	freshness, err := r.resolveFreshness(ctx)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	return items, total, freshness, nil
}

func buildListContractsParams(
	filter suspicious_contracts.ListFilter,
	preventiveStatusIDs []int64,
	finalStatusIDs []int64,
) (db.ListSuspiciousContractsParams, int, int64) {
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	offset := int64(page-1) * int64(pageSize)
	params := db.ListSuspiciousContractsParams{
		UsePreventive:       len(preventiveStatusIDs) > 0,
		PreventiveStatusIds: preventiveStatusIDs,
		FinalStatusIds:      finalStatusIDs,
		UseStatusFilter:     len(filter.StatusIDs) > 0,
		StatusIds:           filter.StatusIDs,
		UseAllowedRegions:   len(filter.AllowedRegionIDs) > 0,
		AllowedRegionIds:    filter.AllowedRegionIDs,
		YearIds:             nonNilInt32s(filter.Years),
		MonthIds:            nonNilInt32s(filter.Months),
		RegionIds:           nonNilInt32s(filter.RegionIDs),
		TradeMethodNames:    nonNilStrings(filter.TradeMethods),
		ContractID:          filter.ContractID,
		CustomerSearch:      stringPtr(filter.CustomerName),
		SupplierSearch:      stringPtr(filter.SupplierName),
		IDSearchID:          filter.ContractID,
		IDSearchText:        stringPtr(filter.TenderID),
		SortBy:              filter.SortBy,
		SortAscending:       strings.EqualFold(filter.SortOrder, "asc"),
		OffsetCount:         offset,
		LimitCount:          int64(pageSize),
	}
	if filter.RegionID != nil {
		value := int64(*filter.RegionID)
		params.RegionID = &value
	}
	if filter.FromDate != nil {
		params.FromDate = pgtype.Timestamptz{Time: *filter.FromDate, Valid: true}
	}
	if filter.ToDate != nil {
		params.ToDate = pgtype.Timestamptz{Time: *filter.ToDate, Valid: true}
	}
	if filter.MinScore != nil {
		value := int32(*filter.MinScore)
		params.MinScore = &value
	}
	if filter.MaxScore != nil {
		value := int32(*filter.MaxScore)
		params.MaxScore = &value
	}
	if filter.RiskLevel != "" {
		value := strings.ToLower(filter.RiskLevel)
		params.RiskLevel = &value
	}
	if filter.CustomerBIN != "" {
		params.CustomerBin = &filter.CustomerBIN
	}
	if filter.SupplierBIN != "" {
		params.SupplierBin = &filter.SupplierBIN
	}
	if filter.FaktTradeMethod != "" {
		params.FaktTradeMethod = &filter.FaktTradeMethod
	}
	return params, pageSize, offset
}

func intPtrToInt32Ptr(value *int) *int32 {
	if value == nil {
		return nil
	}
	converted := int32(*value)
	return &converted
}

func stringPtr(values ...string) *string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return &trimmed
		}
	}
	return nil
}

func nonNilInt32s(values []int32) []int32 {
	if values == nil {
		return []int32{}
	}
	return values
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func decodeSuspiciousContractRow(row db.ListSuspiciousContractsRow) (suspicious_contracts.Contract, error) {
	item := suspicious_contracts.Contract{
		ContractID: row.ID, ContractNumber: row.ContractNumber, TrdBuyID: row.TrdBuyID,
		CustomerBIN: row.CustomerBin, CustomerName: row.CustomerName, CustomerPID: row.CustomerPid,
		SupplierBIN: row.SupplierBin, SupplierName: row.SupplierName, SupplierPID: row.SupplierPid,
		ContractSum: row.ContractSum, StatusID: row.StatusID, LastUpdateDate: row.LastUpdateDate.Time,
		Score: int(row.Score), RiskLevel: row.RiskLevel,
	}
	if err := json.Unmarshal(row.Participants, &item.Participants); err != nil {
		return suspicious_contracts.Contract{}, fmt.Errorf("decode participants: %w", err)
	}
	if err := json.Unmarshal(row.TopReasons, &item.TopReasons); err != nil {
		return suspicious_contracts.Contract{}, fmt.Errorf("decode top reasons: %w", err)
	}
	if err := json.Unmarshal(row.FactorBreakdown, &item.FactorBreakdown); err != nil {
		return suspicious_contracts.Contract{}, fmt.Errorf("decode breakdown: %w", err)
	}
	return item, nil
}

func (r *Repository) resolveFreshness(ctx context.Context) (*time.Time, error) {
	updatedAt, err := r.queries.GetSuspiciousContractScoresLastUpdated(ctx)
	if err != nil {
		return nil, fmt.Errorf("load freshness: %w", err)
	}
	if !updatedAt.Valid {
		return nil, nil
	}
	return &updatedAt.Time, nil
}

func (r *Repository) GetScoreHistory(
	ctx context.Context,
	contractID int64,
	fromDate *time.Time,
	toDate *time.Time,
	limit int,
	allowedRegionIDs []int64,
) ([]suspicious_contracts.ScoreHistoryPoint, error) {
	const op = "suspicious_contracts.Repository.GetScoreHistory"

	if limit <= 0 {
		limit = defaultHistoryLimit
	}
	if limit > maxHistoryLimit {
		limit = maxHistoryLimit
	}

	from := pgtype.Timestamptz{}
	if fromDate != nil {
		from = pgtype.Timestamptz{Time: *fromDate, Valid: true}
	}
	to := pgtype.Timestamptz{}
	if toDate != nil {
		to = pgtype.Timestamptz{Time: *toDate, Valid: true}
	}
	rows, err := r.queries.ListSuspiciousScoreHistory(ctx, db.ListSuspiciousScoreHistoryParams{
		ContractID: contractID, UseRegionFilter: len(allowedRegionIDs) > 0,
		AllowedRegionIds: allowedRegionIDs, FromDate: from, ToDate: to,
		LimitCount: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("%s: failed loading score history: %w", op, err)
	}
	items := make([]suspicious_contracts.ScoreHistoryPoint, 0, len(rows))
	for _, row := range rows {
		items = append(items, suspicious_contracts.ScoreHistoryPoint{
			Score: int(row.Score), RiskLevel: row.RiskLevel, CalculatedAt: row.CalculatedAt.Time,
			AlgorithmVersion: int(row.AlgorithmVersion),
		})
	}
	return items, nil
}

func (r *Repository) GetExecutionDetails(
	ctx context.Context,
	contractID int64,
	allowedRegionIDs []int64,
) (suspicious_contracts.ExecutionDetails, error) {
	const op = "suspicious_contracts.Repository.GetExecutionDetails"
	useRegionFilter := len(allowedRegionIDs) > 0
	row, err := r.queries.GetContractExecutionDetails(ctx, db.GetContractExecutionDetailsParams{
		ContractID: contractID, UseRegionFilter: useRegionFilter, AllowedRegionIds: allowedRegionIDs,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return suspicious_contracts.ExecutionDetails{}, suspicious_contracts.ErrContractNotFound
	}
	if err != nil {
		return suspicious_contracts.ExecutionDetails{}, fmt.Errorf("%s: load contract: %w", op, err)
	}

	amendmentRows, err := r.queries.ListContractExecutionAmendments(ctx, db.ListContractExecutionAmendmentsParams{
		ChainRootID: row.ChainRootID, UseRegionFilter: useRegionFilter, AllowedRegionIds: allowedRegionIDs,
	})
	if err != nil {
		return suspicious_contracts.ExecutionDetails{}, fmt.Errorf("%s: load amendments: %w", op, err)
	}
	eventRows, err := r.queries.ListContractExecutionEvents(ctx, db.ListContractExecutionEventsParams{
		ChainRootID: row.ChainRootID, UseRegionFilter: useRegionFilter, AllowedRegionIds: allowedRegionIDs,
	})
	if err != nil {
		return suspicious_contracts.ExecutionDetails{}, fmt.Errorf("%s: load events: %w", op, err)
	}

	details := suspicious_contracts.ExecutionDetails{
		ContractID: row.ID, StatusID: row.StatusID, StatusName: row.StatusName,
		StatusNameKk: row.StatusNameKk, Deleted: row.Deleted, ActualSum: row.ActualSum,
		CancellationBasisID: row.CancellationBasisID, CancellationBasis: row.CancellationBasis,
		CancellationBasisKk: row.CancellationBasisKk, SignedAt: row.SignedAt,
		ElectronicEndAt: row.ElectronicEndAt, PlannedExecutionAt: row.PlannedExecutionAt,
		ActualExecutionAt: row.ActualExecutionAt, EndedAt: row.EndedAt,
		Currency: row.Currency, ExchangeRate: row.ExchangeRate,
		Amendments: make([]suspicious_contracts.Amendment, 0, len(amendmentRows)),
		Events:     make([]suspicious_contracts.ExecutionEvent, 0, len(eventRows)),
	}
	for _, amendment := range amendmentRows {
		details.Amendments = append(details.Amendments, suspicious_contracts.Amendment{
			ContractID: amendment.ID, ParentID: amendment.ParentID,
			ContractTypeID: amendment.ContractTypeID, ContractSum: amendment.ContractSum,
			ActualSum: amendment.ActualSum, StatusID: amendment.StatusID,
			StatusName: amendment.StatusName, StatusNameKk: amendment.StatusNameKk,
			SignedAt: amendment.SignedAt, UpdatedAt: amendment.UpdatedAt, Deleted: amendment.Deleted,
		})
	}
	for _, event := range eventRows {
		details.Events = append(details.Events, suspicious_contracts.ExecutionEvent{
			Type: event.EventType, SourceID: event.SourceID, ContractID: event.ContractID,
			Date: event.EventDate, Amount: event.Amount, Currency: event.Currency,
			ExchangeRate: event.ExchangeRate, Number: event.Number, StatusID: event.StatusID,
			StatusName: event.StatusName, StatusNameKk: event.StatusNameKk, Revoked: event.Revoked,
			OverdueDays: event.OverdueDays, FineSum: event.FineSum,
		})
	}
	return details, nil
}

type scoreFactor struct {
	name         string
	value        int
	available    bool
	reason       string
	contribution float64
}

func calculateScore(
	cfg config.ConfigSuspiciousContracts,
	weightRecords map[string]indicatorWeightRecord,
	contractSum float64,
	faktSum float64,
	trdBuyID int64,
	participants int,
	siblingsCount int,
	concentration float64,
	dumpingPercent float64,
	sumIncreasePercent float64,
	firstIncreaseDays int,
	roadmapSignals ...roadmapSignal,
) (int, string, []suspicious_contracts.FactorBreakdown, []string) {
	weights := map[string]float64{}
	for indicatorID, record := range weightRecords {
		weights[indicatorID] = record.LearnedWeight
	}
	compositionValue := dumpingEarlySumIncreaseValue(
		dumpingPercent,
		sumIncreasePercent,
		firstIncreaseDays,
	)

	factors := []scoreFactor{
		{
			name:      "low_competition",
			value:     lowCompetitionValue(participants),
			available: trdBuyID > 0 && participants > 0,
			reason:    lowCompetitionReason(participants),
		},
		{
			name: "price_deviation",
			// Contract and executed sums do not establish a market-price deviation.
			// Keep the retired factor in the breakdown for existing consumers.
			value: scoreMin,
		},
		{
			name:      "fragmentation_risk",
			value:     fragmentationValue(siblingsCount),
			available: siblingsCount >= 0,
			reason:    fragmentationReason(siblingsCount),
		},
		{
			name:      "link_concentration",
			value:     concentrationValue(concentration),
			available: concentration > 0,
			reason:    concentrationReason(concentration),
		},
		{
			name:      "dumping_early_sum_increase",
			value:     compositionValue,
			available: compositionValue > 0,
			reason: dumpingEarlySumIncreaseReason(
				dumpingPercent,
				sumIncreasePercent,
				firstIncreaseDays,
			),
		},
	}
	for _, signal := range roadmapSignals {
		factors = append(factors, scoreFactor{
			name: signal.Factor, value: contributionHighScoreValue,
			available: signal.Factor != "", reason: signal.Reason,
		})
	}

	configuredWeight := 0.0
	for _, f := range factors[:5] {
		if f.name != "price_deviation" && weights[f.name] > 0 {
			configuredWeight += weights[f.name]
		}
	}

	breakdown := make([]suspicious_contracts.FactorBreakdown, 0, len(factors))
	total := 0.0
	for i := range factors {
		w := weights[factors[i].name]
		if !factors[i].available {
			w = 0
		}
		normalized := 0.0
		if w > 0 && configuredWeight > 0 {
			normalized = w / configuredWeight
		}
		factors[i].contribution = normalized * float64(factors[i].value)
		total += factors[i].contribution
		breakdown = append(breakdown, suspicious_contracts.FactorBreakdown{
			Factor:       factors[i].name,
			Weight:       round2(normalized),
			Value:        factors[i].value,
			Contribution: round2(factors[i].contribution),
			Available:    factors[i].available,
		})
	}

	score := min(max(int(math.Round(total)), scoreMin), scoreMax)

	available := false
	for _, factor := range factors[:5] {
		available = available || factor.available
	}
	risk := lowRiskLevel
	switch {
	case !available:
		risk = unknownRiskLevel
	case score >= cfg.Score.Thresholds.High:
		risk = highRiskLevel
	case score >= cfg.Score.Thresholds.Medium:
		risk = mediumRiskLevel
	}

	sortByContribution(factors)
	top := make([]string, 0, topReasonsLimit)
	for _, f := range factors {
		if !f.available || f.contribution <= 0 {
			continue
		}
		top = append(top, f.reason)
		if len(top) == topReasonsLimit {
			break
		}
	}
	for _, f := range factors {
		if !f.available || f.value <= 0 || f.contribution > 0 || f.reason == "" || slices.Contains(top, f.reason) {
			continue
		}
		top = append(top, f.reason)
		if len(top) == topReasonsLimit {
			break
		}
	}
	if len(top) == 0 {
		if available {
			top = append(top, "Явные риск-факторы не выявлены")
		} else {
			top = append(top, "Недостаточно данных для оценки риска")
		}
	}

	return score, risk, breakdown, top
}

func sortByContribution(factors []scoreFactor) {
	slices.SortFunc(factors, func(a, b scoreFactor) int {
		if a.contribution == b.contribution {
			return 0
		}
		if a.contribution > b.contribution {
			return -1
		}
		return 1
	})
}

func lowCompetitionValue(participants int) int {
	switch {
	case participants == singleParticipantThreshold:
		return contributionHighScoreValue
	case participants == twoParticipantsThreshold:
		return contributionMediumScoreValue
	case participants == threeParticipantsThreshold:
		return contributionLowScoreValue
	default:
		return scoreMin
	}
}

func lowCompetitionReason(participants int) string {
	if participants <= singleParticipantThreshold {
		return "Единственный участник закупки"
	}
	if participants == twoParticipantsThreshold {
		return "Очень низкая конкуренция: 2 участника"
	}
	return "Сниженная конкуренция среди участников"
}

func fragmentationValue(siblingsCount int) int {
	switch {
	case siblingsCount >= fiveContractsThreshold:
		return contributionHighScoreValue
	case siblingsCount >= threeParticipantsThreshold:
		return contributionMediumScoreValue
	case siblingsCount >= twoParticipantsThreshold:
		return contributionLowScoreValue
	default:
		return scoreMin
	}
}

func fragmentationReason(siblingsCount int) string {
	totalContracts := siblingsCount + 1
	if totalContracts <= twoParticipantsThreshold {
		return "Признаков дробления закупки не обнаружено"
	}
	return fmt.Sprintf("Повторные договоры заказчика и поставщика: %d за год", totalContracts)
}

func concentrationValue(concentration float64) int {
	if concentration >= highConcentrationThreshold {
		return contributionHighScoreValue
	}
	if concentration >= mediumConcentrationThreshold {
		return contributionMediumScoreValue
	}
	if concentration >= lowConcentrationThreshold {
		return contributionLowScoreValue
	}
	return scoreMin
}

func concentrationReason(concentration float64) string {
	if concentration <= 0 {
		return "Высокая концентрация связей не выявлена"
	}
	return fmt.Sprintf("Высокая концентрация связки заказчик-поставщик: %.1f%%", concentration)
}

func dumpingEarlySumIncreaseValue(
	dumpingPercent float64,
	sumIncreasePercent float64,
	firstIncreaseDays int,
) int {
	if dumpingPercent < dumpingCompositionThreshold ||
		sumIncreasePercent < sumIncreaseThreshold ||
		firstIncreaseDays < 0 || firstIncreaseDays > firstIncreaseMaxDays {
		return scoreMin
	}
	return contributionHighScoreValue
}

func dumpingEarlySumIncreaseReason(
	dumpingPercent float64,
	sumIncreasePercent float64,
	firstIncreaseDays int,
) string {
	return fmt.Sprintf(
		"Демпинг %.1f%%, рост суммы %.1f%% через %d дн.",
		dumpingPercent,
		sumIncreasePercent,
		firstIncreaseDays,
	)
}

func round2(v float64) float64 {
	return math.Round(v*roundScale) / roundScale
}

func (r *Repository) RefreshCompanyRiskView(ctx context.Context) error {
	const op = "suspicious_contracts.Repository.RefreshCompanyRiskView"

	if err := r.queries.RefreshCompanyRiskView(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := r.queries.RefreshCompanyRiskTrendView(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
