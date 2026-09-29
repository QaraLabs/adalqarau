package suspiciouscontracts

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

func TestCalculateScore_ZeroValuedAvailableFactor(t *testing.T) {
	cfg := testConfig()

	score, risk, _, reasons := calculateScore(
		cfg, testWeightRecords(cfg), 0, 0, 0, 10, 0, 0, 0, 0, 0,
	)
	if score != 0 {
		t.Fatalf("expected score 0, got %d", score)
	}
	if risk != "low" {
		t.Fatalf("expected low risk, got %s", risk)
	}
	if len(reasons) != 1 || reasons[0] != "Явные риск-факторы не выявлены" {
		t.Fatalf("unexpected zero-factor reason: %v", reasons)
	}
}

func TestCalculateScore_OneFactorDoesNotAbsorbUnavailableWeights(t *testing.T) {
	cfg := testConfig()

	score, risk, breakdown, _ := calculateScore(
		cfg, testWeightRecords(cfg), 0, 0, 10, 1, -1, 0, 0, 0, 0,
	)
	if score != 31 {
		t.Fatalf("expected score 31 with one factor available, got %d", score)
	}
	if risk != "low" {
		t.Fatalf("expected low risk, got %s", risk)
	}

	var lowCompetitionWeight float64
	for _, item := range breakdown {
		if item.Factor == "low_competition" {
			lowCompetitionWeight = item.Weight
			break
		}
	}
	if lowCompetitionWeight != 0.31 {
		t.Fatalf("expected fixed weight 0.31, got %v", lowCompetitionWeight)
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
		20,
		15,
		120,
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

func TestCalculateScore_AllFactorsUnavailable(t *testing.T) {
	cfg := testConfig()

	score, risk, breakdown, reasons := calculateScore(
		cfg,
		testWeightRecords(cfg),
		0,
		0,
		0,
		10,
		-1,
		0,
		0,
		0,
		0,
	)
	if score != 0 {
		t.Fatalf("expected score 0, got %d", score)
	}
	if risk != "unknown" {
		t.Fatalf("expected unknown risk, got %s", risk)
	}
	if len(reasons) != 1 || reasons[0] != "Недостаточно данных для оценки риска" {
		t.Fatalf("unexpected fallback reason: %v", reasons)
	}
	for _, factor := range breakdown {
		if factor.Weight != 0 {
			t.Fatalf("factor %q should have zero weight, got %f", factor.Factor, factor.Weight)
		}
		if factor.Contribution != 0 {
			t.Fatalf(
				"factor %q should have zero contribution, got %v",
				factor.Factor,
				factor.Contribution,
			)
		}
	}
}

func TestCalculateScore_PriorityIndexBoundaries(t *testing.T) {
	cfg := testConfig()

	tests := []struct {
		name string
		want int
		risk string
	}{
		{name: "59 boundary", want: 59, risk: "low"},
		{name: "60 boundary", want: 60, risk: "medium"},
		{name: "79 boundary", want: 79, risk: "medium"},
		{name: "80 boundary", want: 80, risk: "high"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			weights := testWeightRecords(cfg)
			weights["low_competition"] = indicatorWeightRecord{LearnedWeight: float64(tt.want) / 100}
			weights["fragmentation_risk"] = indicatorWeightRecord{LearnedWeight: float64(100-tt.want) / 100}
			weights["link_concentration"] = indicatorWeightRecord{}
			weights["dumping_early_sum_increase"] = indicatorWeightRecord{}
			score, risk, _, _ := calculateScore(
				cfg,
				weights,
				0,
				0,
				10,
				1,
				0,
				0,
				0,
				0,
				0,
			)
			if score != tt.want {
				t.Fatalf("score = %d, want %d", score, tt.want)
			}
			if risk != tt.risk {
				t.Fatalf("risk = %s, want %s", risk, tt.risk)
			}
		})
	}
}

func TestCalculateScore_MissingParticipantsAndExecutionGapAreNotRisk(t *testing.T) {
	cfg := testConfig()
	score, _, breakdown, reasons := calculateScore(
		cfg, testWeightRecords(cfg), 100, 1, 10, 0, -1, 0, 0, 0, 0,
	)
	if score != 0 || len(reasons) != 1 || reasons[0] != "Недостаточно данных для оценки риска" {
		t.Fatalf("missing participants and partial execution: score=%d reasons=%v", score, reasons)
	}
	for _, factor := range breakdown {
		if factor.Factor == "low_competition" || factor.Factor == "price_deviation" {
			if factor.Value != 0 || factor.Weight != 0 || factor.Contribution != 0 {
				t.Fatalf("unsupported factor has a score: %+v", factor)
			}
		}
	}
}

func TestDumpingEarlySumIncreaseValue_Boundaries(t *testing.T) {
	tests := []struct {
		name            string
		dumpingPercent  float64
		increasePercent float64
		days            int
		want            int
	}{
		{name: "exact thresholds", dumpingPercent: 20, increasePercent: 15, days: 120, want: 100},
		{name: "dumping below", dumpingPercent: 19.99, increasePercent: 15, days: 120},
		{name: "increase below", dumpingPercent: 20, increasePercent: 14.99, days: 120},
		{name: "increase too late", dumpingPercent: 20, increasePercent: 15, days: 121},
		{name: "increase before root", dumpingPercent: 20, increasePercent: 15, days: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dumpingEarlySumIncreaseValue(
				tt.dumpingPercent,
				tt.increasePercent,
				tt.days,
			)
			if got != tt.want {
				t.Fatalf("value = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCalculateScore_DumpingEarlySumIncreaseReason(t *testing.T) {
	cfg := testConfig()
	_, _, breakdown, reasons := calculateScore(
		cfg, testWeightRecords(cfg), 0, 0, 0, 10, -1, 0, 22.47, 28.81, 14,
	)

	if len(reasons) == 0 || reasons[0] != "Демпинг 22.5%, рост суммы 28.8% через 14 дн." {
		t.Fatalf("unexpected reasons: %v", reasons)
	}
	for _, factor := range breakdown {
		if factor.Factor == "dumping_early_sum_increase" {
			if factor.Value != 100 || factor.Contribution != 18.75 {
				t.Fatalf("unexpected composition factor: %+v", factor)
			}
			return
		}
	}
	t.Fatal("composition factor is missing")
}

func TestCalculateScore_RoadmapEvidenceDoesNotChangeScore(t *testing.T) {
	cfg := testConfig()
	score, _, breakdown, reasons := calculateScore(
		cfg, testWeightRecords(cfg), 0, 0, 0, 10, -1, 0, 0, 0, 0,
		roadmapSignal{Factor: "payment_without_act", Reason: "Оплата без сведений об акте"},
	)

	if score != 0 || len(reasons) != 1 || reasons[0] != "Оплата без сведений об акте" {
		t.Fatalf("unexpected score or evidence: score=%d reasons=%v", score, reasons)
	}
	for _, factor := range breakdown {
		if factor.Factor == "payment_without_act" {
			if factor.Value != 100 || factor.Weight != 0 || factor.Contribution != 0 {
				t.Fatalf("unexpected roadmap factor: %+v", factor)
			}
			return
		}
	}
	t.Fatal("roadmap factor is missing")
}

func testConfig() config.ConfigSuspiciousContracts {
	return config.ConfigSuspiciousContracts{
		FinalStatusIds: []int{290, 310, 340},
		StaleAfter:     "2h",
		Score: config.ConfigSuspiciousContractsScore{
			Weights: config.ConfigSuspiciousContractsScoreWeights{
				LowCompetition:          25,
				PriceDeviation:          20,
				FragmentationRisk:       20,
				LinkConcentration:       20,
				DumpingEarlySumIncrease: 15,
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
