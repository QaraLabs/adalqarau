package suspiciouscontracts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

type realtimeStore struct {
	txSource     TxSource
	queries      Queries
	queriesForTx func(pgx.Tx) Queries
}

type realtimeCandidate struct {
	ID               int64
	ContractNumber   string
	TrdBuyID         int64
	ContractSum      float64
	FaktSum          float64
	StatusID         int64
	LastUpdateDate   pgtype.Timestamptz
	ParticipantCount int32
	SiblingsCount    int32
	Concentration    float64
	EventsCount      int32
}

func realtimeFinalContractVerdicts() []string {
	return []string{
		string(model.ContractVerdictDone),
		string(model.ContractVerdictCancelled),
		string(model.ContractVerdictResolved),
		string(model.ContractVerdictDismissed),
	}
}

func newRealtimeStore(
	txSource TxSource,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
) *realtimeStore {
	return &realtimeStore{
		txSource:     txSource,
		queries:      queries,
		queriesForTx: queriesForTx,
	}
}

func (s *realtimeStore) RecalculateScores(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) error {
	finalStatusIDs := makeStatusIDs(cfg.FinalStatusIds)
	preventiveStatusIDs := makeStatusIDs(cfg.PreventiveStatusIds)

	return s.recalculateScores(ctx, cfg, finalStatusIDs, preventiveStatusIDs)
}

func (s *realtimeStore) recalculateScores(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
	finalStatusIDs []int64,
	preventiveStatusIDs []int64,
) error {
	const op = "suspicious_contracts.realtimeStore.RecalculateScores"

	weightRecords, err := s.loadIndicatorWeights(ctx, cfg)
	if err != nil {
		return fmt.Errorf("%s: load indicator weights: %w", op, err)
	}

	contractScopedIndicators := []int32{
		int32(pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE),
		int32(pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS),
		int32(pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING),
		int32(pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING),
		int32(pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES),
		int32(pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION),
	}

	params := db.ListSuspiciousRecalcCandidatesWithPartnershipParams{
		UsePreventive:            len(preventiveStatusIDs) > 0,
		PreventiveStatusIds:      preventiveStatusIDs,
		FinalStatusIds:           finalStatusIDs,
		LookbackDays:             recalculationLookbackDays,
		LimitCount:               recalculationBatchLimit,
		ContractScopedIndicators: contractScopedIndicators,
	}
	hasPartnership, err := s.queries.HasPartnershipIntensityTable(
		ctx,
		db.HasPartnershipIntensityTableParams{
			SchemaName: "partnerships",
			TableName:  "partnership_intensity_years",
		},
	)
	if err != nil {
		return fmt.Errorf("%s: detect partnership table: %w", op, err)
	}
	candidates := make([]realtimeCandidate, 0)
	if hasPartnership {
		rows, queryErr := s.queries.ListSuspiciousRecalcCandidatesWithPartnership(ctx, params)
		if queryErr != nil {
			return fmt.Errorf("%s: load candidate contracts: %w", op, queryErr)
		}
		for _, row := range rows {
			candidates = append(candidates, realtimeCandidate{
				ID: row.ID, ContractNumber: row.ContractNumber, TrdBuyID: row.TrdBuyID,
				ContractSum: row.ContractSum, FaktSum: row.FaktSum, StatusID: row.StatusID,
				LastUpdateDate: row.LastUpdateDate, ParticipantCount: row.ParticipantCount,
				SiblingsCount: row.SiblingsCount, Concentration: row.Concentration,
				EventsCount: row.EventsCount,
			})
		}
	} else {
		rows, queryErr := s.queries.ListSuspiciousRecalcCandidatesWithoutPartnership(
			ctx,
			db.ListSuspiciousRecalcCandidatesWithoutPartnershipParams(params),
		)
		if queryErr != nil {
			return fmt.Errorf("%s: load candidate contracts: %w", op, queryErr)
		}
		for _, row := range rows {
			candidates = append(candidates, realtimeCandidate{
				ID: row.ID, ContractNumber: row.ContractNumber, TrdBuyID: row.TrdBuyID,
				ContractSum: row.ContractSum, FaktSum: row.FaktSum, StatusID: row.StatusID,
				LastUpdateDate: row.LastUpdateDate, ParticipantCount: row.ParticipantCount,
				SiblingsCount: row.SiblingsCount, Concentration: row.Concentration,
				EventsCount: row.EventsCount,
			})
		}
	}

	tx, err := s.txSource.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: begin transaction: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	qtx := s.queriesForTx(tx)
	updated := 0

	for _, candidate := range candidates {
		score, riskLevel, breakdown, topReasons := calculateScore(
			cfg,
			weightRecords,
			candidate.ContractSum,
			candidate.FaktSum,
			candidate.TrdBuyID,
			int(candidate.ParticipantCount),
			int(candidate.SiblingsCount),
			candidate.Concentration,
			int(candidate.EventsCount),
		)

		var breakdownJSON []byte
		breakdownJSON, err = json.Marshal(breakdown)
		if err != nil {
			return fmt.Errorf("%s: marshal factor breakdown: %w", op, err)
		}
		var topReasonsJSON []byte
		topReasonsJSON, err = json.Marshal(topReasons)
		if err != nil {
			return fmt.Errorf("%s: marshal top reasons: %w", op, err)
		}

		var prevScore int
		var prevRisk string
		prevScore, prevRisk, err = getScoreSnapshot(ctx, qtx, candidate.ID)
		if err != nil {
			return fmt.Errorf("%s: load previous score: %w", op, err)
		}

		if err = qtx.UpsertSuspiciousContractScore(ctx, db.UpsertSuspiciousContractScoreParams{
			ContractID:      candidate.ID,
			Score:           int32(score),
			RiskLevel:       riskLevel,
			FactorBreakdown: breakdownJSON,
			TopReasons:      topReasonsJSON,
		}); err != nil {
			return fmt.Errorf("%s: upsert suspicious score: %w", op, err)
		}

		if err = qtx.InsertSuspiciousScoreHistory(ctx, db.InsertSuspiciousScoreHistoryParams{
			ContractID: candidate.ID,
			Score:      int32(score),
			RiskLevel:  riskLevel,
		}); err != nil {
			return fmt.Errorf("%s: insert score history: %w", op, err)
		}

		if math.Abs(float64(score-prevScore)) >= largeScoreChangeThreshold ||
			(prevRisk != "" && prevRisk != riskLevel) {
			logger.Info(ctx,
				"Suspicious score changed significantly",
				"op", op,
				"contract_id", candidate.ID,
				"contract_number", candidate.ContractNumber,
				"status_id", candidate.StatusID,
				"previous_score", prevScore,
				"new_score", score,
				"previous_risk", prevRisk,
				"new_risk", riskLevel,
				"last_update_date", candidate.LastUpdateDate.Time.UTC().Format(time.RFC3339),
			)
		}

		updated++
	}

	if len(preventiveStatusIDs) > 0 {
		if err = qtx.DeleteSuspiciousScoresOutsidePreventiveStatuses(
			ctx,
			preventiveStatusIDs,
		); err != nil {
			return fmt.Errorf("%s: cleanup non-preventive rows: %w", op, err)
		}
	} else if len(finalStatusIDs) > 0 {
		if err = qtx.DeleteSuspiciousScoresInFinalStatuses(ctx, finalStatusIDs); err != nil {
			return fmt.Errorf("%s: cleanup finalized rows: %w", op, err)
		}
	}

	if err = qtx.UpsertSuspiciousCronInfo(ctx, db.UpsertSuspiciousCronInfoParams{
		EntityType: "suspicious_contracts", LastProcessedID: 1,
	}); err != nil {
		return fmt.Errorf("%s: update cron_info: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit transaction: %w", op, err)
	}

	logger.Info(ctx,
		"Suspicious score recalculation completed",
		"op", op,
		"updated_contracts", updated,
		"preventive_statuses", len(preventiveStatusIDs),
		"excluded_final_statuses", len(finalStatusIDs),
	)

	if updated == 0 && len(finalStatusIDs) > 0 {
		logger.Warn(ctx,
			"Suspicious recalculation produced no rows; retrying without final status filter",
			"op", op,
			"excluded_final_statuses", len(finalStatusIDs),
		)

		return s.recalculateScores(ctx, cfg, []int64{}, preventiveStatusIDs)
	}

	return nil
}

func (s *realtimeStore) CleanupHistory(ctx context.Context, keepDays int) error {
	const op = "suspicious_contracts.realtimeStore.CleanupHistory"

	if keepDays <= 0 {
		keepDays = cleanupHistoryDefaultDays
	}
	if err := s.queries.CleanupSuspiciousScoreHistory(ctx, int32(keepDays)); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *realtimeStore) RefreshCompanyRiskView(ctx context.Context) error {
	const op = "suspicious_contracts.realtimeStore.RefreshCompanyRiskView"

	if err := s.queries.RefreshCompanyRiskView(ctx); err != nil {
		return fmt.Errorf("%s: refresh mv_company_risk: %w", op, err)
	}
	if err := s.queries.RefreshCompanyRiskTrendView(ctx); err != nil {
		return fmt.Errorf("%s: refresh mv_company_risk_trend: %w", op, err)
	}
	return nil
}

func (s *realtimeStore) RecalculateWeights(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) error {
	const op = "suspicious_contracts.realtimeStore.RecalculateWeights"

	if err := s.ensureIndicatorWeights(ctx, cfg); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	totalVerdicts, err := s.countFinalVerdicts(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	phase := model.IndicatorLearningPhasePrecision
	if totalVerdicts >= logisticVerdictThreshold {
		phase = model.IndicatorLearningPhaseLogistic
	}

	aggregates, err := s.loadFeedbackAggregates(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	current, err := s.loadIndicatorWeights(ctx, cfg)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	trained := map[string]float64{}
	if phase == model.IndicatorLearningPhaseLogistic {
		trained, err = s.trainLogisticWeights(ctx, cfg)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	tx, err := s.txSource.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: begin transaction: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	qtx := s.queriesForTx(tx)
	defaults := defaultIndicatorWeights(cfg)
	for indicatorID, baseWeight := range defaults {
		record := current[indicatorID]
		aggregate := aggregates[indicatorID]
		precision := calculatePrecision(aggregate.Confirmed, aggregate.Irrelevant)

		candidate := baseWeight
		if aggregate.FeedbackCount >= minimumFeedbackToLearn &&
			aggregate.DistinctUsers >= minimumDistinctUsersToLearn {
			if phase == model.IndicatorLearningPhaseLogistic {
				if logisticWeight, ok := trained[indicatorID]; ok {
					candidate = logisticWeight
				}
			} else {
				candidate = clampFloat(
					baseWeight+((precision-0.5)*learningRate),
					minimumLearnedWeight,
					maximumLearnedWeight,
				)
			}
		}

		learnedWeight := blendWeight(baseWeight, candidate, aggregate.FeedbackCount)
		updatedAt := time.Now().UTC()

		if err = qtx.UpdateSuspiciousIndicatorWeight(ctx, db.UpdateSuspiciousIndicatorWeightParams{
			BaseWeight:            baseWeight,
			PreviousLearnedWeight: record.LearnedWeight,
			LearnedWeight:         learnedWeight,
			FeedbackCount:         int32(aggregate.FeedbackCount),
			Precision:             precision,
			Phase:                 string(phase),
			UpdatedAt:             pgxTimestamptz(updatedAt),
			IndicatorID:           indicatorID,
		}); err != nil {
			return fmt.Errorf("%s: update indicator weight %s: %w", op, indicatorID, err)
		}

		if math.Abs(record.LearnedWeight-learnedWeight) > weightDiffEpsilon ||
			record.FeedbackCount != aggregate.FeedbackCount ||
			record.Phase != phase {
			reason := buildWeightHistoryReason(
				phase,
				aggregate,
				precision,
				candidate,
				learnedWeight,
			)
			if err = qtx.InsertSuspiciousIndicatorWeightHistory(
				ctx,
				db.InsertSuspiciousIndicatorWeightHistoryParams{
					IndicatorID:           indicatorID,
					BaseWeight:            baseWeight,
					PreviousLearnedWeight: record.LearnedWeight,
					LearnedWeight:         learnedWeight,
					FeedbackCount:         int32(aggregate.FeedbackCount),
					Precision:             precision,
					Phase:                 string(phase),
					Reason:                reason,
					CreatedAt:             pgxTimestamptz(updatedAt),
				},
			); err != nil {
				return fmt.Errorf("%s: insert weight history %s: %w", op, indicatorID, err)
			}
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit transaction: %w", op, err)
	}

	return nil
}

func (s *realtimeStore) ensureIndicatorWeights(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) error {
	for indicatorID, weight := range defaultIndicatorWeights(cfg) {
		if err := s.queries.EnsureSuspiciousIndicatorWeight(
			ctx,
			db.EnsureSuspiciousIndicatorWeightParams{
				IndicatorID: indicatorID,
				BaseWeight:  weight,
				Phase:       string(model.IndicatorLearningPhasePrecision),
			},
		); err != nil {
			return fmt.Errorf("ensure indicator weight %s: %w", indicatorID, err)
		}
	}
	return nil
}

func (s *realtimeStore) loadIndicatorWeights(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) (map[string]indicatorWeightRecord, error) {
	if err := s.ensureIndicatorWeights(ctx, cfg); err != nil {
		return nil, err
	}

	rows, err := s.queries.ListSuspiciousIndicatorWeights(ctx)
	if err != nil {
		return nil, fmt.Errorf("load indicator weights: %w", err)
	}

	records := make(map[string]indicatorWeightRecord)
	labels := indicatorLabels()
	for _, row := range rows {
		records[row.IndicatorID] = indicatorWeightRecord{
			IndicatorID:     row.IndicatorID,
			Label:           labels[row.IndicatorID],
			BaseWeight:      row.BaseWeight,
			LearnedWeight:   row.LearnedWeight,
			PreviousLearned: row.PreviousLearnedWeight,
			FeedbackCount:   int(row.FeedbackCount),
			Precision:       row.Precision,
			Phase:           normalizeLearningPhase(row.Phase),
			Trend:           calculateTrend(row.PreviousLearnedWeight, row.LearnedWeight),
			UpdatedAt:       row.UpdatedAt.Time,
		}
	}

	for indicatorID, baseWeight := range defaultIndicatorWeights(cfg) {
		if _, ok := records[indicatorID]; ok {
			continue
		}
		records[indicatorID] = indicatorWeightRecord{
			IndicatorID:     indicatorID,
			Label:           labels[indicatorID],
			BaseWeight:      baseWeight,
			LearnedWeight:   baseWeight,
			PreviousLearned: baseWeight,
			Phase:           model.IndicatorLearningPhasePrecision,
			Trend:           model.IndicatorWeightTrendStable,
		}
	}

	return records, nil
}

func (s *realtimeStore) loadFeedbackAggregates(
	ctx context.Context,
) (map[string]feedbackAggregate, error) {
	rows, err := s.queries.ListSuspiciousFeedbackAggregates(
		ctx,
		db.ListSuspiciousFeedbackAggregatesParams{
			ConfirmedVerdict:  string(model.IndicatorVerdictConfirmed),
			IrrelevantVerdict: string(model.IndicatorVerdictIrrelevant),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("load feedback aggregates: %w", err)
	}

	aggregates := make(map[string]feedbackAggregate, len(rows))
	for _, row := range rows {
		aggregates[row.IndicatorID] = feedbackAggregate{
			Confirmed:     int(row.ConfirmedCount),
			Irrelevant:    int(row.IrrelevantCount),
			FeedbackCount: int(row.FeedbackCount),
			DistinctUsers: int(row.DistinctUsers),
		}
	}

	return aggregates, nil
}

func (s *realtimeStore) countFinalVerdicts(ctx context.Context) (int, error) {
	total, err := s.queries.CountSuspiciousFinalVerdicts(ctx, realtimeFinalContractVerdicts())
	if err != nil {
		return 0, fmt.Errorf("count final verdicts: %w", err)
	}
	return int(total), nil
}

func (s *realtimeStore) trainLogisticWeights(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) (map[string]float64, error) {
	ordered := orderedIndicatorIDs(cfg)
	rows, err := s.queries.ListSuspiciousLogisticSamples(ctx, realtimeFinalContractVerdicts())
	if err != nil {
		return nil, fmt.Errorf("load logistic samples: %w", err)
	}

	samples := make([]logisticSample, 0, len(rows))
	for _, row := range rows {
		feedbackMap := map[string]string{}
		if len(row.Feedback) > 0 {
			if err = json.Unmarshal(row.Feedback, &feedbackMap); err != nil {
				return nil, fmt.Errorf(
					"decode logistic feedback for contract %d: %w",
					row.ContractID,
					err,
				)
			}
		}

		features := make([]float64, len(ordered))
		for idx, indicatorID := range ordered {
			if feedbackMap[indicatorID] == string(model.IndicatorVerdictConfirmed) {
				features[idx] = 1
			}
		}

		label := 0.0
		if row.ContractVerdict == string(model.ContractVerdictDone) ||
			row.ContractVerdict == "RESOLVED" {
			label = 1
		}

		samples = append(samples, logisticSample{
			features: features,
			label:    label,
		})
	}

	if len(samples) == 0 {
		return map[string]float64{}, nil
	}

	trainer := logisticTrainer{
		LearningRate:   logisticStep,
		Iterations:     logisticIterations,
		Regularization: logisticRegularization,
	}
	coefficients := trainer.Train(samples)
	weights := make(map[string]float64, len(ordered))
	for idx, indicatorID := range ordered {
		weights[indicatorID] = clampFloat(
			math.Exp(coefficients[idx]),
			minimumLearnedWeight,
			maximumLearnedWeight,
		)
	}

	return weights, nil
}

func getScoreSnapshot(
	ctx context.Context,
	queries Queries,
	contractID int64,
) (int, string, error) {
	row, err := queries.GetSuspiciousScoreSnapshot(ctx, contractID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, "", nil
		}
		return 0, "", err
	}

	return int(row.Score), row.RiskLevel, nil
}

func makeStatusIDs(values []int) []int64 {
	ids := make([]int64, 0, len(values))
	for _, value := range values {
		ids = append(ids, int64(value))
	}
	return ids
}

func pgxTimestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}
