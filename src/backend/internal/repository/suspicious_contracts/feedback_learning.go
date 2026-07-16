package suspiciouscontracts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	minimumFeedbackToLearn      = 10
	minimumDistinctUsersToLearn = 2
	logisticVerdictThreshold    = 150
	learningRate                = 0.1
	minimumLearnedWeight        = 0.1
	maximumLearnedWeight        = 2.0
	weightDiffEpsilon           = 0.0001
	logisticIterations          = 400
	logisticStep                = 0.05
	logisticRegularization      = 0.001
	manualResetReason           = "manual reset to base weight"
)

func finalContractVerdicts() []string {
	return []string{
		string(model.ContractVerdictDone),
		string(model.ContractVerdictCancelled),
		string(model.ContractVerdictResolved),
		string(model.ContractVerdictDismissed),
	}
}

type indicatorWeightRecord struct {
	IndicatorID     string
	Label           string
	BaseWeight      float64
	LearnedWeight   float64
	PreviousLearned float64
	FeedbackCount   int
	Precision       float64
	Phase           model.IndicatorLearningPhase
	Trend           model.IndicatorWeightTrend
	UpdatedAt       time.Time
}

type feedbackAggregate struct {
	Confirmed     int
	Irrelevant    int
	FeedbackCount int
	DistinctUsers int
}

type logisticSample struct {
	features []float64
	label    float64
}

type logisticTrainer struct {
	LearningRate   float64
	Iterations     int
	Regularization float64
}

func (r *Repository) RecalculateWeights(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) error {
	const op = "suspicious_contracts.Repository.RecalculateWeights"

	if err := r.ensureIndicatorWeights(ctx, cfg); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	tx, err := r.txSource.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: failed to begin weight recalculation transaction: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	txQueries := r.queriesForTx(tx)

	totalVerdicts, err := countFinalVerdicts(ctx, txQueries)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	phase := learningPhase(totalVerdicts)

	aggregates, err := loadFeedbackAggregates(ctx, txQueries)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	current, err := loadIndicatorWeights(ctx, cfg, txQueries)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	trained := map[string]float64{}
	if phase == model.IndicatorLearningPhaseLogistic {
		trained, err = trainLogisticWeights(ctx, cfg, txQueries)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	for indicatorID, baseWeight := range defaultIndicatorWeights(cfg) {
		update := buildWeightUpdate(
			indicatorID,
			baseWeight,
			current[indicatorID],
			aggregates[indicatorID],
			trained,
			phase,
			time.Now().UTC(),
		)
		if err = persistWeightUpdate(ctx, txQueries, update); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: failed to commit indicator weights recalculation: %w", op, err)
	}

	return nil
}

func learningPhase(totalVerdicts int) model.IndicatorLearningPhase {
	if totalVerdicts >= logisticVerdictThreshold {
		return model.IndicatorLearningPhaseLogistic
	}
	return model.IndicatorLearningPhasePrecision
}

type weightUpdate struct {
	indicatorID     string
	baseWeight      float64
	previousLearned float64
	learnedWeight   float64
	feedbackCount   int
	precision       float64
	phase           model.IndicatorLearningPhase
	updatedAt       time.Time
	writeHistory    bool
	historyReason   string
}

func buildWeightUpdate(
	indicatorID string,
	baseWeight float64,
	record indicatorWeightRecord,
	agg feedbackAggregate,
	trained map[string]float64,
	phase model.IndicatorLearningPhase,
	updatedAt time.Time,
) weightUpdate {
	precision := calculatePrecision(agg.Confirmed, agg.Irrelevant)
	candidate := baseWeight
	if agg.FeedbackCount >= minimumFeedbackToLearn &&
		agg.DistinctUsers >= minimumDistinctUsersToLearn {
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
	learnedWeight := blendWeight(baseWeight, candidate, agg.FeedbackCount)
	writeHistory := math.Abs(record.LearnedWeight-learnedWeight) > weightDiffEpsilon ||
		record.FeedbackCount != agg.FeedbackCount ||
		record.Phase != phase
	return weightUpdate{
		indicatorID: indicatorID, baseWeight: baseWeight,
		previousLearned: record.LearnedWeight, learnedWeight: learnedWeight,
		feedbackCount: agg.FeedbackCount, precision: precision, phase: phase,
		updatedAt: updatedAt, writeHistory: writeHistory,
		historyReason: buildWeightHistoryReason(phase, agg, precision, candidate, learnedWeight),
	}
}

func persistWeightUpdate(ctx context.Context, queries Queries, update weightUpdate) error {
	timestamp := pgtype.Timestamptz{Time: update.updatedAt, Valid: true}
	if err := queries.UpdateSuspiciousIndicatorWeight(ctx, db.UpdateSuspiciousIndicatorWeightParams{
		IndicatorID: update.indicatorID, BaseWeight: update.baseWeight,
		PreviousLearnedWeight: update.previousLearned, LearnedWeight: update.learnedWeight,
		FeedbackCount: int32(update.feedbackCount), Precision: update.precision,
		Phase: string(update.phase), UpdatedAt: timestamp,
	}); err != nil {
		return fmt.Errorf("failed updating indicator weight %s: %w", update.indicatorID, err)
	}
	if !update.writeHistory {
		return nil
	}
	if err := queries.InsertSuspiciousIndicatorWeightHistory(ctx, db.InsertSuspiciousIndicatorWeightHistoryParams{
		IndicatorID: update.indicatorID, BaseWeight: update.baseWeight,
		PreviousLearnedWeight: update.previousLearned, LearnedWeight: update.learnedWeight,
		FeedbackCount: int32(update.feedbackCount), Precision: update.precision,
		Phase: string(update.phase), Reason: update.historyReason,
		CreatedAt: timestamp,
	}); err != nil {
		return fmt.Errorf("failed inserting indicator weight history %s: %w", update.indicatorID, err)
	}
	return nil
}

func (r *Repository) SetContractVerdict(
	ctx context.Context,
	update model.ContractVerdictUpdate,
) error {
	const op = "suspicious_contracts.Repository.SetContractVerdict"

	tx, err := r.txSource.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: failed to begin verdict transaction: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	txQueries := r.queriesForTx(tx)

	now := time.Now().UTC()
	timestamp := pgtype.Timestamptz{Time: now, Valid: true}
	if err = txQueries.UpsertSuspiciousContractVerdict(ctx, db.UpsertSuspiciousContractVerdictParams{
		ContractID: update.ContractID, ContractVerdict: string(update.Verdict),
		Comment: update.Comment, UpdatedAt: timestamp, UpdatedBy: update.CreatedBy,
		E2eRunID: context_info.E2ERunIDPtr(ctx),
	}); err != nil {
		return fmt.Errorf("%s: failed upserting contract verdict: %w", op, err)
	}

	if err = txQueries.InsertSuspiciousContractVerdictHistory(ctx, db.InsertSuspiciousContractVerdictHistoryParams{
		ContractID: update.ContractID, ContractVerdict: string(update.Verdict),
		Comment: update.Comment, CreatedAt: timestamp, CreatedBy: update.CreatedBy,
		E2eRunID: context_info.E2ERunIDPtr(ctx),
	}); err != nil {
		return fmt.Errorf("%s: failed inserting contract verdict history: %w", op, err)
	}

	if len(update.IndicatorVerdicts) > 0 {
		indicatorIDs := make([]string, 0, len(update.IndicatorVerdicts))
		indicatorVerdicts := make([]string, 0, len(update.IndicatorVerdicts))
		for _, indicatorVerdict := range update.IndicatorVerdicts {
			indicatorIDs = append(indicatorIDs, indicatorVerdict.IndicatorID)
			indicatorVerdicts = append(indicatorVerdicts, string(indicatorVerdict.Verdict))
		}
		if err = txQueries.InsertSuspiciousIndicatorFeedbackBatch(
			ctx,
			db.InsertSuspiciousIndicatorFeedbackBatchParams{
				ContractID:        update.ContractID,
				ContractVerdict:   string(update.Verdict),
				CreatedAt:         timestamp,
				CreatedBy:         update.CreatedBy,
				IndicatorIds:      indicatorIDs,
				IndicatorVerdicts: indicatorVerdicts,
			},
		); err != nil {
			return fmt.Errorf("%s: insert indicator feedback: %w", op, err)
		}
	}

	if err = txQueries.RequestSuspiciousRecalculation(ctx); err != nil {
		return fmt.Errorf("%s: request derived recalculation: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: failed to commit verdict transaction: %w", op, err)
	}

	return nil
}

func (r *Repository) EnsureContractAccess(
	ctx context.Context,
	contractID int64,
	allowedRegionIDs []int64,
) error {
	exists, err := r.queries.SuspiciousContractExistsForRegions(
		ctx,
		db.SuspiciousContractExistsForRegionsParams{
			ContractID:        contractID,
			UseAllowedRegions: len(allowedRegionIDs) > 0,
			AllowedRegionIds:  allowedRegionIDs,
		},
	)
	if err != nil {
		return fmt.Errorf("check suspicious contract access: %w", err)
	}
	if !exists {
		return errors.New("contract not found")
	}
	return nil
}

func (r *Repository) GetContractByID(
	ctx context.Context,
	contractID int64,
	allowedRegionIDs []int64,
) (*model.Contract, error) {
	const op = "suspicious_contracts.Repository.GetContractByID"

	filter := model.ListFilter{
		ContractID:       &contractID,
		Page:             1,
		PageSize:         1,
		AllowedRegionIDs: allowedRegionIDs,
	}
	items, _, _, err := r.ListContracts(ctx, filter, []int64{}, []int64{})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("contract not found")
	}
	return &items[0], nil
}

func (r *Repository) GetIndicatorWeights(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) ([]model.IndicatorWeightInfo, error) {
	const op = "suspicious_contracts.Repository.GetIndicatorWeights"

	records, err := r.loadIndicatorWeightsReadOnly(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	keys := make([]string, 0, len(records))
	for key := range records {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	items := make([]model.IndicatorWeightInfo, 0, len(keys))
	for _, key := range keys {
		record := records[key]
		items = append(items, model.IndicatorWeightInfo{
			IndicatorID:   record.IndicatorID,
			Label:         record.Label,
			BaseWeight:    record.BaseWeight,
			LearnedWeight: record.LearnedWeight,
			FeedbackCount: record.FeedbackCount,
			Precision:     record.Precision,
			Phase:         record.Phase,
			Trend:         calculateTrend(record.PreviousLearned, record.LearnedWeight),
			UpdatedAt:     record.UpdatedAt,
		})
	}
	return items, nil
}

func (r *Repository) ResetIndicatorWeight(
	ctx context.Context,
	indicatorID string,
	cfg config.ConfigSuspiciousContracts,
) (*model.IndicatorWeightInfo, error) {
	const op = "suspicious_contracts.Repository.ResetIndicatorWeight"

	if err := r.ensureIndicatorWeights(ctx, cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defaults := defaultIndicatorWeights(cfg)
	baseWeight, ok := defaults[indicatorID]
	if !ok {
		return nil, fmt.Errorf("%s: unknown indicator_id %q", op, indicatorID)
	}

	records, err := r.loadIndicatorWeights(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	record := records[indicatorID]
	now := time.Now().UTC()

	tx, err := r.txSource.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: begin reset transaction: %w", op, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	txQueries := r.queriesForTx(tx)
	timestamp := pgtype.Timestamptz{Time: now, Valid: true}
	if err = txQueries.UpdateSuspiciousIndicatorWeight(ctx, db.UpdateSuspiciousIndicatorWeightParams{
		IndicatorID: indicatorID, BaseWeight: baseWeight,
		PreviousLearnedWeight: record.LearnedWeight, LearnedWeight: baseWeight,
		FeedbackCount: int32(record.FeedbackCount), Precision: record.Precision,
		Phase: string(model.IndicatorLearningPhasePrecision), UpdatedAt: timestamp,
	}); err != nil {
		return nil, fmt.Errorf("%s: failed resetting indicator weight: %w", op, err)
	}
	if err = txQueries.InsertSuspiciousIndicatorWeightHistory(ctx, db.InsertSuspiciousIndicatorWeightHistoryParams{
		IndicatorID: indicatorID, BaseWeight: baseWeight,
		PreviousLearnedWeight: record.LearnedWeight, LearnedWeight: baseWeight,
		FeedbackCount: int32(record.FeedbackCount), Precision: record.Precision,
		Phase: string(model.IndicatorLearningPhasePrecision), Reason: manualResetReason,
		CreatedAt: timestamp,
	}); err != nil {
		return nil, fmt.Errorf("%s: failed logging indicator reset: %w", op, err)
	}
	if err = txQueries.RequestSuspiciousRecalculation(ctx); err != nil {
		return nil, fmt.Errorf("%s: request derived recalculation: %w", op, err)
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("%s: commit reset transaction: %w", op, err)
	}

	return &model.IndicatorWeightInfo{
		IndicatorID:   indicatorID,
		Label:         record.Label,
		BaseWeight:    baseWeight,
		LearnedWeight: baseWeight,
		FeedbackCount: record.FeedbackCount,
		Precision:     record.Precision,
		Phase:         model.IndicatorLearningPhasePrecision,
		Trend:         calculateTrend(record.LearnedWeight, baseWeight),
		UpdatedAt:     now,
	}, nil
}

func (r *Repository) ensureIndicatorWeights(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) error {
	r.indicatorWeightsMu.RLock()
	done := r.indicatorWeightsDone
	r.indicatorWeightsMu.RUnlock()
	if done {
		return nil
	}

	r.indicatorWeightsMu.Lock()
	defer r.indicatorWeightsMu.Unlock()
	if r.indicatorWeightsDone {
		return nil
	}

	defaults := defaultIndicatorWeights(cfg)
	indicatorIDs := make([]string, 0, len(defaults))
	weights := make([]float64, 0, len(defaults))
	for indicatorID, weight := range defaults {
		indicatorIDs = append(indicatorIDs, indicatorID)
		weights = append(weights, weight)
	}

	for idx, indicatorID := range indicatorIDs {
		if err := r.queries.EnsureSuspiciousIndicatorWeight(ctx, db.EnsureSuspiciousIndicatorWeightParams{
			IndicatorID: indicatorID, BaseWeight: weights[idx],
			Phase: string(model.IndicatorLearningPhasePrecision),
		}); err != nil {
			return fmt.Errorf("failed ensuring indicator weight %s: %w", indicatorID, err)
		}
	}
	r.indicatorWeightsDone = true
	return nil
}

func (r *Repository) loadIndicatorWeights(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) (map[string]indicatorWeightRecord, error) {
	if err := r.ensureIndicatorWeights(ctx, cfg); err != nil {
		return nil, err
	}
	return r.loadIndicatorWeightsReadOnly(ctx, cfg)
}

func (r *Repository) loadIndicatorWeightsReadOnly(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) (map[string]indicatorWeightRecord, error) {
	return loadIndicatorWeights(ctx, cfg, r.queries)
}

func loadIndicatorWeights(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
	queries Queries,
) (map[string]indicatorWeightRecord, error) {
	rows, err := queries.ListSuspiciousIndicatorWeights(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed loading indicator weights: %w", err)
	}

	records := make(map[string]indicatorWeightRecord)
	labels := indicatorLabels()
	for _, row := range rows {
		record := indicatorWeightRecord{
			IndicatorID: row.IndicatorID, Label: labels[row.IndicatorID],
			BaseWeight: row.BaseWeight, LearnedWeight: row.LearnedWeight,
			PreviousLearned: row.PreviousLearnedWeight, FeedbackCount: int(row.FeedbackCount),
			Precision: row.Precision,
			Phase:     model.IndicatorLearningPhase(strings.ToUpper(strings.TrimSpace(row.Phase))),
			UpdatedAt: row.UpdatedAt.Time,
		}
		record.Trend = calculateTrend(record.PreviousLearned, record.LearnedWeight)
		records[record.IndicatorID] = record
	}

	for indicatorID := range defaultIndicatorWeights(cfg) {
		if _, ok := records[indicatorID]; !ok {
			return nil, fmt.Errorf("required indicator weight %q is missing", indicatorID)
		}
	}

	return records, nil
}

func loadFeedbackAggregates(
	ctx context.Context,
	queries Queries,
) (map[string]feedbackAggregate, error) {
	rows, err := queries.ListSuspiciousFeedbackAggregates(
		ctx,
		db.ListSuspiciousFeedbackAggregatesParams{
			ConfirmedVerdict:  string(model.IndicatorVerdictConfirmed),
			IrrelevantVerdict: string(model.IndicatorVerdictIrrelevant),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed loading feedback aggregates: %w", err)
	}

	aggregates := make(map[string]feedbackAggregate)
	for _, row := range rows {
		aggregates[row.IndicatorID] = feedbackAggregate{
			Confirmed: int(row.ConfirmedCount), Irrelevant: int(row.IrrelevantCount),
			FeedbackCount: int(row.FeedbackCount), DistinctUsers: int(row.DistinctUsers),
		}
	}

	return aggregates, nil
}

func countFinalVerdicts(ctx context.Context, queries Queries) (int, error) {
	total, err := queries.CountSuspiciousFinalVerdicts(ctx, finalContractVerdicts())
	if err != nil {
		return 0, fmt.Errorf("failed counting final verdicts: %w", err)
	}
	return int(total), nil
}

func trainLogisticWeights(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
	queries Queries,
) (map[string]float64, error) {
	ordered := orderedIndicatorIDs(cfg)
	rows, err := queries.ListSuspiciousLogisticSamples(ctx, finalContractVerdicts())
	if err != nil {
		return nil, fmt.Errorf("failed loading logistic samples: %w", err)
	}

	samples := make([]logisticSample, 0, len(rows))
	for _, row := range rows {
		feedbackMap := map[string]string{}
		if len(row.Feedback) > 0 {
			if unmarshalErr := json.Unmarshal(row.Feedback, &feedbackMap); unmarshalErr != nil {
				return nil, fmt.Errorf(
					"failed decoding logistic feedback for contract %d: %w",
					row.ContractID,
					unmarshalErr,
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
		if strings.EqualFold(row.ContractVerdict, string(model.ContractVerdictDone)) ||
			strings.EqualFold(row.ContractVerdict, string(model.ContractVerdictResolved)) {
			label = 1
		}
		samples = append(samples, logisticSample{features: features, label: label})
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

func (t logisticTrainer) Train(samples []logisticSample) []float64 {
	if len(samples) == 0 {
		return nil
	}
	weights := make([]float64, len(samples[0].features))
	for iter := 0; iter < t.Iterations; iter++ {
		gradient := make([]float64, len(weights))
		for _, sample := range samples {
			prediction := sigmoid(dot(weights, sample.features))
			errorValue := prediction - sample.label
			for idx, feature := range sample.features {
				gradient[idx] += errorValue * feature
			}
		}
		for idx := range weights {
			gradient[idx] = (gradient[idx] / float64(len(samples))) + (t.Regularization * weights[idx])
			weights[idx] -= t.LearningRate * gradient[idx]
		}
	}
	return weights
}

func defaultIndicatorWeights(cfg config.ConfigSuspiciousContracts) map[string]float64 {
	return map[string]float64{
		"fragmentation_risk": float64(cfg.Score.Weights.FragmentationRisk) / 100,
		"historical_issues":  float64(cfg.Score.Weights.HistoricalIssues) / 100,
		"link_concentration": float64(cfg.Score.Weights.LinkConcentration) / 100,
		"low_competition":    float64(cfg.Score.Weights.LowCompetition) / 100,
		"price_deviation":    float64(cfg.Score.Weights.PriceDeviation) / 100,
	}
}

func orderedIndicatorIDs(cfg config.ConfigSuspiciousContracts) []string {
	keys := make([]string, 0, len(defaultIndicatorWeights(cfg)))
	for key := range defaultIndicatorWeights(cfg) {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func indicatorLabels() map[string]string {
	return map[string]string{
		"fragmentation_risk": "Риск фрагментации",
		"historical_issues":  "Исторические нарушения",
		"link_concentration": "Концентрация связей",
		"low_competition":    "Низкая конкуренция",
		"price_deviation":    "Отклонение цены",
	}
}

func calculatePrecision(confirmed, irrelevant int) float64 {
	return float64(confirmed) / float64(confirmed+irrelevant+1)
}

func blendWeight(baseWeight, candidateWeight float64, feedbackCount int) float64 {
	alpha := 10.0 / float64(feedbackCount+10)
	if alpha < 0.1 {
		alpha = 0.1
	}
	if alpha > 1 {
		alpha = 1
	}
	return clampFloat(
		(baseWeight*alpha)+(candidateWeight*(1-alpha)),
		minimumLearnedWeight,
		maximumLearnedWeight,
	)
}

func calculateTrend(previous, current float64) model.IndicatorWeightTrend {
	if math.Abs(previous-current) <= weightDiffEpsilon {
		return model.IndicatorWeightTrendStable
	}
	if current > previous {
		return model.IndicatorWeightTrendUp
	}
	return model.IndicatorWeightTrendDown
}

func buildWeightHistoryReason(
	phase model.IndicatorLearningPhase,
	agg feedbackAggregate,
	precision float64,
	candidate float64,
	learned float64,
) string {
	return fmt.Sprintf(
		"phase=%s feedback=%d users=%d precision=%.3f candidate=%.3f learned=%.3f",
		phase,
		agg.FeedbackCount,
		agg.DistinctUsers,
		precision,
		candidate,
		learned,
	)
}

func clampFloat(value, minValue, maxValue float64) float64 {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func dot(weights, features []float64) float64 {
	total := 0.0
	for idx := range weights {
		total += weights[idx] * features[idx]
	}
	return total
}

func sigmoid(value float64) float64 {
	if value >= 0 {
		expValue := math.Exp(-value)
		return 1 / (1 + expValue)
	}
	expValue := math.Exp(value)
	return expValue / (1 + expValue)
}
