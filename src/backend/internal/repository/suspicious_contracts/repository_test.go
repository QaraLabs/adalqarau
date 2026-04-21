package suspicious_contracts

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

func TestCalculateScore_AllFactorsZero(t *testing.T) {
	cfg := testConfig()

	score, risk, _, reasons := calculateScore(cfg, testWeightRecords(cfg), 0, 0, 0, 10, 0, 0, 0)
	if score != 0 {
		t.Fatalf("expected score 0, got %d", score)
	}
	if risk != "low" {
		t.Fatalf("expected low risk, got %s", risk)
	}
	if len(reasons) != 1 {
		t.Fatalf("expected fallback top reason, got %d", len(reasons))
	}
}

func TestCalculateScore_OneFactorAvailableNormalization(t *testing.T) {
	cfg := testConfig()

	score, risk, breakdown, _ := calculateScore(cfg, testWeightRecords(cfg), 0, 0, 10, 1, -1, 0, -1)
	if score != 100 {
		t.Fatalf("expected score 100 with one factor available, got %d", score)
	}
	if risk != "high" {
		t.Fatalf("expected high risk, got %s", risk)
	}

	var lowCompetitionWeight float64
	for _, item := range breakdown {
		if item.Factor == "low_competition" {
			lowCompetitionWeight = item.Weight
			break
		}
	}
	if lowCompetitionWeight != 1 {
		t.Fatalf("expected normalized weight 1, got %v", lowCompetitionWeight)
	}
}

func TestCalculateScore_AllFactorsHigh(t *testing.T) {
	cfg := testConfig()

	score, risk, _, reasons := calculateScore(
		cfg,
		testWeightRecords(cfg),
		100,
		1,
		10,
		1,
		10,
		95,
		10,
	)
	if score != 100 {
		t.Fatalf("expected score 100, got %d", score)
	}
	if risk != "high" {
		t.Fatalf("expected high risk, got %s", risk)
	}
	if len(reasons) != 3 {
		t.Fatalf("expected 3 top reasons, got %d", len(reasons))
	}
}

func testConfig() config.ConfigSuspiciousContracts {
	return config.ConfigSuspiciousContracts{
		FinalStatusIds: []int{290, 310, 340},
		StaleAfter:     "2h",
		Score: config.ConfigSuspiciousContractsScore{
			Weights: config.ConfigSuspiciousContractsScoreWeights{
				LowCompetition:    25,
				PriceDeviation:    20,
				FragmentationRisk: 20,
				LinkConcentration: 20,
				HistoricalIssues:  15,
			},
			Thresholds: config.ConfigSuspiciousContractsScoreThresholds{
				High:   80,
				Medium: 60,
			},
		},
		History: config.ConfigSuspiciousContractsHistory{RetentionDays: 90},
	}
}

func testWeightRecords(cfg config.ConfigSuspiciousContracts) map[string]indicatorWeightRecord {
	records := make(map[string]indicatorWeightRecord)
	for indicatorID, weight := range defaultIndicatorWeights(cfg) {
		records[indicatorID] = indicatorWeightRecord{
			IndicatorID:   indicatorID,
			LearnedWeight: weight,
		}
	}
	return records
}
