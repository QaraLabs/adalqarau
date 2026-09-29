package suspiciouscontracts

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

type indicatorWeightRecord struct {
	IndicatorID   string
	Label         string
	BaseWeight    float64
	LearnedWeight float64
	UpdatedAt     time.Time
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
			UpdatedAt:     record.UpdatedAt,
		})
	}
	return items, nil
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

	for indicatorID, weight := range defaultIndicatorWeights(cfg) {
		if err := r.queries.EnsureSuspiciousIndicatorWeight(
			ctx,
			db.EnsureSuspiciousIndicatorWeightParams{
				IndicatorID: indicatorID,
				BaseWeight:  weight,
			},
		); err != nil {
			return fmt.Errorf("ensure indicator weight %s: %w", indicatorID, err)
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
	rows, err := r.queries.ListSuspiciousIndicatorWeights(ctx)
	if err != nil {
		return nil, fmt.Errorf("load indicator weights: %w", err)
	}

	labels := indicatorLabels()
	records := make(map[string]indicatorWeightRecord, len(rows))
	for _, row := range rows {
		record := indicatorWeightRecord{
			IndicatorID:   row.IndicatorID,
			Label:         labels[row.IndicatorID],
			BaseWeight:    row.BaseWeight,
			LearnedWeight: row.LearnedWeight,
			UpdatedAt:     row.UpdatedAt.Time,
		}
		if row.IndicatorID == "price_deviation" {
			record.BaseWeight = 0
			record.LearnedWeight = 0
		}
		records[row.IndicatorID] = record
	}
	for indicatorID := range defaultIndicatorWeights(cfg) {
		if _, ok := records[indicatorID]; !ok {
			return nil, fmt.Errorf("required indicator weight %q is missing", indicatorID)
		}
	}
	return records, nil
}

func defaultIndicatorWeights(cfg config.ConfigSuspiciousContracts) map[string]float64 {
	return map[string]float64{
		"fragmentation_risk":         float64(cfg.Score.Weights.FragmentationRisk) / 100,
		"dumping_early_sum_increase": float64(cfg.Score.Weights.DumpingEarlySumIncrease) / 100,
		"link_concentration":         float64(cfg.Score.Weights.LinkConcentration) / 100,
		"low_competition":            float64(cfg.Score.Weights.LowCompetition) / 100,
		"price_deviation":            float64(cfg.Score.Weights.PriceDeviation) / 100,
	}
}

func indicatorLabels() map[string]string {
	return map[string]string{
		"fragmentation_risk":         "Повторные договоры пары",
		"dumping_early_sum_increase": "Демпинг и раннее увеличение суммы",
		"link_concentration":         "Концентрация связей",
		"low_competition":            "Низкая конкуренция",
		"price_deviation":            "Отклонение цены (не рассчитывается)",
	}
}
