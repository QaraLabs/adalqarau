package suspiciouscontracts

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

const (
	lowRiskLevel                 = "low"
	mediumRiskLevel              = "medium"
	highRiskLevel                = "high"
	scoreMin                     = 0
	scoreMax                     = 100
	topReasonsLimit              = 3
	deviationClampMax            = 100.0
	roundScale                   = 100.0
	singleParticipantThreshold   = 1
	twoParticipantsThreshold     = 2
	threeParticipantsThreshold   = 3
	fiveContractsThreshold       = 5
	highConcentrationThreshold   = 80.0
	mediumConcentrationThreshold = 60.0
	lowConcentrationThreshold    = 40.0
	largeScoreChangeThreshold    = 10
	cleanupHistoryDefaultDays    = 90
	contributionHighScoreValue   = 100
	contributionMediumScoreValue = 70
	contributionLowScoreValue    = 40
	recalculationLookbackDays    = 30
	recalculationBatchLimit      = 10000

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
	eventsCount int,
) (int, string, []model.FactorBreakdown, []string) {
	weights := map[string]float64{}
	precisions := map[string]float64{}
	for indicatorID, record := range weightRecords {
		weights[indicatorID] = record.LearnedWeight
		precisions[indicatorID] = record.Precision
	}

	factors := []scoreFactor{
		{
			name:      "low_competition",
			value:     lowCompetitionValue(participants),
			available: trdBuyID > 0,
			reason:    lowCompetitionReason(participants),
		},
		{
			name:      "price_deviation",
			value:     priceDeviationValue(contractSum, faktSum),
			available: contractSum > 0 && faktSum > 0,
			reason:    priceDeviationReason(contractSum, faktSum),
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
			name:      "historical_issues",
			value:     historicalValue(eventsCount),
			available: eventsCount >= 0,
			reason:    historicalReason(eventsCount),
		},
	}

	availableWeight := 0.0
	for _, factor := range factors {
		if factor.available {
			availableWeight += weights[factor.name]
		}
	}
	if availableWeight <= 0 {
		availableWeight = 1
	}

	breakdown := make([]model.FactorBreakdown, 0, len(factors))
	total := 0.0
	for idx := range factors {
		weight := weights[factors[idx].name]
		if !factors[idx].available {
			weight = 0
		}

		normalized := 0.0
		if weight > 0 {
			normalized = weight / availableWeight
		}

		factors[idx].contribution = normalized * float64(factors[idx].value)
		total += factors[idx].contribution
		breakdown = append(breakdown, model.FactorBreakdown{
			Factor:       factors[idx].name,
			Weight:       round2(normalized),
			Value:        factors[idx].value,
			Contribution: round2(factors[idx].contribution),
			Precision:    round2(precisions[factors[idx].name]),
		})
	}

	score := int(math.Round(total))
	if score < scoreMin {
		score = scoreMin
	}
	if score > scoreMax {
		score = scoreMax
	}

	risk := lowRiskLevel
	if score >= cfg.Score.Thresholds.High {
		risk = highRiskLevel
	} else if score >= cfg.Score.Thresholds.Medium {
		risk = mediumRiskLevel
	}

	sortByContribution(factors)
	topReasons := make([]string, 0, topReasonsLimit)
	for _, factor := range factors {
		if !factor.available || factor.contribution <= 0 {
			continue
		}
		topReasons = append(topReasons, factor.reason)
		if len(topReasons) == topReasonsLimit {
			break
		}
	}
	if len(topReasons) == 0 {
		topReasons = append(topReasons, "Явные риск-факторы не выявлены")
	}

	return score, risk, breakdown, topReasons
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
	case participants <= singleParticipantThreshold:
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

func priceDeviationValue(contractSum, faktSum float64) int {
	deviation, ok := calculatePriceDeviationPercent(contractSum, faktSum)
	if !ok {
		return scoreMin
	}
	if deviation > deviationClampMax {
		deviation = deviationClampMax
	}
	return int(math.Round(deviation))
}

func priceDeviationReason(contractSum, faktSum float64) string {
	deviation, ok := calculatePriceDeviationPercent(contractSum, faktSum)
	if !ok {
		return "Недостаточно данных для оценки отклонения цены"
	}
	if deviation > deviationClampMax {
		deviation = deviationClampMax
	}
	return fmt.Sprintf("Отклонение цены от базовой суммы: %.1f%%", deviation)
}

func calculatePriceDeviationPercent(contractSum, faktSum float64) (float64, bool) {
	if contractSum <= 0 || faktSum <= 0 {
		return 0, false
	}
	return math.Abs(contractSum-faktSum) / faktSum * roundScale, true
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
	return fmt.Sprintf("Риск дробления: %d связанных контрактов", totalContracts)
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

func historicalValue(eventsCount int) int {
	switch {
	case eventsCount >= fiveContractsThreshold:
		return contributionHighScoreValue
	case eventsCount >= threeParticipantsThreshold:
		return contributionMediumScoreValue
	case eventsCount >= singleParticipantThreshold:
		return contributionLowScoreValue
	default:
		return scoreMin
	}
}

func historicalReason(eventsCount int) string {
	if eventsCount <= 0 {
		return "Исторических инцидентов не обнаружено"
	}
	return fmt.Sprintf("Историческая проблемность: %d событий", eventsCount)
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

func normalizeLearningPhase(raw string) model.IndicatorLearningPhase {
	phase := model.IndicatorLearningPhase(strings.ToUpper(strings.TrimSpace(raw)))
	if phase == "" {
		return model.IndicatorLearningPhasePrecision
	}
	return phase
}

func round2(value float64) float64 {
	return math.Round(value*roundScale) / roundScale
}
