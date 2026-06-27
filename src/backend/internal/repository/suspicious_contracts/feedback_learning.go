package suspiciouscontracts

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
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
)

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

	totalVerdicts, err := r.countFinalVerdicts(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	phase := model.IndicatorLearningPhasePrecision
	if totalVerdicts >= logisticVerdictThreshold {
		phase = model.IndicatorLearningPhaseLogistic
	}

	aggregates, err := r.loadFeedbackAggregates(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	current, err := r.loadIndicatorWeights(ctx, cfg)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	trained := map[string]float64{}
	if phase == model.IndicatorLearningPhaseLogistic {
		trained, err = r.trainLogisticWeights(ctx, cfg)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: failed to begin weight recalculation transaction: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	defaults := defaultIndicatorWeights(cfg)
	for indicatorID, baseWeight := range defaults {
		record := current[indicatorID]
		agg := aggregates[indicatorID]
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
		updatedAt := time.Now().UTC()

		if _, err = tx.Exec(ctx, `
			UPDATE indicator_weights
			SET
				base_weight = $2,
				previous_learned_weight = $3,
				learned_weight = $4,
				feedback_count = $5,
				precision = $6,
				phase = $7,
				updated_at = $8
			WHERE indicator_id = $1
		`, indicatorID, baseWeight, record.LearnedWeight, learnedWeight, agg.FeedbackCount, precision, string(phase), updatedAt); err != nil {
			return fmt.Errorf("%s: failed updating indicator weight %s: %w", op, indicatorID, err)
		}

		if math.Abs(record.LearnedWeight-learnedWeight) > weightDiffEpsilon ||
			record.FeedbackCount != agg.FeedbackCount ||
			record.Phase != phase {
			reason := buildWeightHistoryReason(phase, agg, precision, candidate, learnedWeight)
			if _, err = tx.Exec(ctx, `
				INSERT INTO indicator_weight_history (
					indicator_id,
					base_weight,
					previous_learned_weight,
					learned_weight,
					feedback_count,
					precision,
					phase,
					reason,
					created_at
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			`, indicatorID, baseWeight, record.LearnedWeight, learnedWeight, agg.FeedbackCount, precision, string(phase), reason, updatedAt); err != nil {
				return fmt.Errorf(
					"failed inserting indicator weight history %s: %w",
					indicatorID,
					err,
				)
			}
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: failed to commit indicator weights recalculation: %w", op, err)
	}

	return nil
}

func (r *Repository) SetContractVerdict(
	ctx context.Context,
	update model.ContractVerdictUpdate,
) error {
	const op = "suspicious_contracts.Repository.SetContractVerdict"

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: failed to begin verdict transaction: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	now := time.Now().UTC()
	if _, err = tx.Exec(ctx, `
		INSERT INTO suspicious_contract_verdicts (
			contract_id,
			contract_verdict,
			comment,
			updated_at,
			updated_by
		) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (contract_id) DO UPDATE SET
			contract_verdict = EXCLUDED.contract_verdict,
			comment = EXCLUDED.comment,
			updated_at = EXCLUDED.updated_at,
			updated_by = EXCLUDED.updated_by
	`, update.ContractID, string(update.Verdict), update.Comment, now, update.CreatedBy); err != nil {
		return fmt.Errorf("%s: failed upserting contract verdict: %w", op, err)
	}

	if _, err = tx.Exec(ctx, `
		INSERT INTO suspicious_contract_verdict_history (
			contract_id,
			contract_verdict,
			comment,
			created_at,
			created_by
		) VALUES ($1, $2, $3, $4, $5)
	`, update.ContractID, string(update.Verdict), update.Comment, now, update.CreatedBy); err != nil {
		return fmt.Errorf("%s: failed inserting contract verdict history: %w", op, err)
	}

	for _, indicatorVerdict := range update.IndicatorVerdicts {
		if _, err = tx.Exec(ctx, `
			INSERT INTO indicator_feedback (
				contract_id,
				indicator_id,
				contract_verdict,
				indicator_verdict,
				created_at,
				created_by
			) VALUES ($1, $2, $3, $4, $5, $6)
		`, update.ContractID, indicatorVerdict.IndicatorID, string(update.Verdict), string(indicatorVerdict.Verdict), now, update.CreatedBy); err != nil {
			return fmt.Errorf("%s: failed inserting indicator feedback: %w", op, err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: failed to commit verdict transaction: %w", op, err)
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

	records, err := r.loadIndicatorWeights(ctx, cfg)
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

	if _, err = r.pool.Exec(ctx, `
		UPDATE indicator_weights
		SET
			base_weight = $2,
			previous_learned_weight = $3,
			learned_weight = $2,
			phase = $4,
			updated_at = $5
		WHERE indicator_id = $1
	`, indicatorID, baseWeight, record.LearnedWeight, string(model.IndicatorLearningPhasePrecision), now); err != nil {
		return nil, fmt.Errorf("%s: failed resetting indicator weight: %w", op, err)
	}

	if _, err = r.pool.Exec(ctx, `
		INSERT INTO indicator_weight_history (
			indicator_id,
			base_weight,
			previous_learned_weight,
			learned_weight,
			feedback_count,
			precision,
			phase,
			reason,
			created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, indicatorID, baseWeight, record.LearnedWeight, baseWeight, record.FeedbackCount, record.Precision, string(model.IndicatorLearningPhasePrecision), "manual reset to base weight", now); err != nil {
		return nil, fmt.Errorf("%s: failed logging indicator reset: %w", op, err)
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

	if _, err := r.pool.Exec(ctx, `
		INSERT INTO indicator_weights (
			indicator_id,
			base_weight,
			learned_weight,
			previous_learned_weight,
			feedback_count,
			precision,
			phase,
			updated_at
		)
		SELECT
			item.indicator_id,
			item.base_weight,
			item.base_weight,
			item.base_weight,
			0,
			0,
			$3,
			NOW()
		FROM unnest($1::text[], $2::double precision[]) AS item(indicator_id, base_weight)
		ON CONFLICT (indicator_id) DO NOTHING
	`, indicatorIDs, weights, string(model.IndicatorLearningPhasePrecision)); err != nil {
		return fmt.Errorf("failed ensuring indicator weights: %w", err)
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

	rows, err := r.pool.Query(ctx, `
		SELECT indicator_id, base_weight, learned_weight, previous_learned_weight, feedback_count, precision, phase, updated_at
		FROM indicator_weights
	`)
	if err != nil {
		return nil, fmt.Errorf("failed loading indicator weights: %w", err)
	}
	defer rows.Close()

	records := make(map[string]indicatorWeightRecord)
	labels := indicatorLabels()
	for rows.Next() {
		var record indicatorWeightRecord
		var phase string
		if err = rows.Scan(
			&record.IndicatorID,
			&record.BaseWeight,
			&record.LearnedWeight,
			&record.PreviousLearned,
			&record.FeedbackCount,
			&record.Precision,
			&phase,
			&record.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed scanning indicator weight: %w", err)
		}
		record.Label = labels[record.IndicatorID]
		record.Phase = model.IndicatorLearningPhase(strings.ToUpper(strings.TrimSpace(phase)))
		record.Trend = calculateTrend(record.PreviousLearned, record.LearnedWeight)
		records[record.IndicatorID] = record
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating indicator weights: %w", err)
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

func (r *Repository) loadFeedbackAggregates(
	ctx context.Context,
) (map[string]feedbackAggregate, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			indicator_id,
			COUNT(*) FILTER (WHERE indicator_verdict = 'CONFIRMED')::int AS confirmed_count,
			COUNT(*) FILTER (WHERE indicator_verdict = 'IRRELEVANT')::int AS irrelevant_count,
			COUNT(*) FILTER (WHERE indicator_verdict IS NOT NULL)::int AS feedback_count,
			COUNT(DISTINCT created_by)::int AS distinct_users
		FROM indicator_feedback
		GROUP BY indicator_id
	`)
	if err != nil {
		return nil, fmt.Errorf("failed loading feedback aggregates: %w", err)
	}
	defer rows.Close()

	aggregates := make(map[string]feedbackAggregate)
	for rows.Next() {
		var indicatorID string
		var aggregate feedbackAggregate
		if err = rows.Scan(
			&indicatorID,
			&aggregate.Confirmed,
			&aggregate.Irrelevant,
			&aggregate.FeedbackCount,
			&aggregate.DistinctUsers,
		); err != nil {
			return nil, fmt.Errorf("failed scanning feedback aggregate: %w", err)
		}
		aggregates[indicatorID] = aggregate
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating feedback aggregates: %w", err)
	}

	return aggregates, nil
}

func (r *Repository) countFinalVerdicts(ctx context.Context) (int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM suspicious_contract_verdicts
	WHERE contract_verdict IN ('DONE', 'CANCELLED', 'RESOLVED', 'DISMISSED')
	`).Scan(&total); err != nil {
		return 0, fmt.Errorf("failed counting final verdicts: %w", err)
	}
	return total, nil
}

func (r *Repository) trainLogisticWeights(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) (map[string]float64, error) {
	ordered := orderedIndicatorIDs(cfg)
	rows, err := r.pool.Query(ctx, `
		WITH latest_feedback AS (
			SELECT DISTINCT ON (f.contract_id, f.indicator_id)
				f.contract_id,
				f.indicator_id,
				COALESCE(f.indicator_verdict, '') AS indicator_verdict
			FROM indicator_feedback f
			ORDER BY f.contract_id, f.indicator_id, f.created_at DESC, f.id DESC
		)
		SELECT
			v.contract_id,
			v.contract_verdict,
			COALESCE(
				jsonb_object_agg(lf.indicator_id, lf.indicator_verdict)
				FILTER (WHERE lf.indicator_id IS NOT NULL),
				'{}'::jsonb
			)
		FROM suspicious_contract_verdicts v
		LEFT JOIN latest_feedback lf ON lf.contract_id = v.contract_id
		WHERE v.contract_verdict IN ('DONE', 'CANCELLED', 'RESOLVED', 'DISMISSED')
		GROUP BY v.contract_id, v.contract_verdict
	`)
	if err != nil {
		return nil, fmt.Errorf("failed loading logistic samples: %w", err)
	}
	defer rows.Close()

	samples := make([]logisticSample, 0)
	for rows.Next() {
		var contractID int64
		var verdict string
		var feedbackRaw []byte
		if err = rows.Scan(&contractID, &verdict, &feedbackRaw); err != nil {
			return nil, fmt.Errorf("failed scanning logistic sample: %w", err)
		}
		feedbackMap := map[string]string{}
		if len(feedbackRaw) > 0 {
			if unmarshalErr := json.Unmarshal(feedbackRaw, &feedbackMap); unmarshalErr != nil {
				return nil, fmt.Errorf(
					"failed decoding logistic feedback for contract %d: %w",
					contractID,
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
		if strings.EqualFold(verdict, string(model.ContractVerdictDone)) ||
			strings.EqualFold(verdict, "RESOLVED") {
			label = 1
		}
		samples = append(samples, logisticSample{features: features, label: label})
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating logistic samples: %w", err)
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
