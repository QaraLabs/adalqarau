package suspiciouscontracts

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

type publishedRepository struct {
	Repository
	at *time.Time
}

func (r publishedRepository) LastUpdatedAt(context.Context) (*time.Time, error) { return r.at, nil }

func TestIndicatorWeightsAreTheConfiguredSharesOfTheServedBuild(t *testing.T) {
	t.Parallel()

	published := time.Date(2026, time.October, 30, 3, 0, 0, 0, time.UTC)
	var cfg config.ConfigSuspiciousContracts
	cfg.Score.Weights.LowCompetition = 40
	cfg.Score.Weights.FragmentationRisk = 30
	cfg.Score.Weights.LinkConcentration = 20
	cfg.Score.Weights.DumpingEarlySumIncrease = 10
	cfg.Score.Weights.PriceDeviation = 25
	service := NewService(publishedRepository{at: &published}, nil, cfg)

	weights, err := service.GetIndicatorWeights(t.Context())

	require.NoError(t, err)
	byID := make(map[string]float64, len(weights))
	for _, weight := range weights {
		assert.Equal(t, weight.BaseWeight, weight.LearnedWeight)
		assert.True(t, weight.UpdatedAt.Equal(published))
		byID[weight.IndicatorID] = weight.BaseWeight
	}
	assert.Equal(t, map[string]float64{
		"low_competition":            0.4,
		"fragmentation_risk":         0.3,
		"link_concentration":         0.2,
		"dumping_early_sum_increase": 0.1,
		// Not part of the score, whatever config.yaml says.
		"price_deviation": 0,
	}, byID)
}
