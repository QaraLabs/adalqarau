package anomalousprices

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcessAnomalousPricesForYearUsesConfigAndInvalidatesAfterSuccess(t *testing.T) {
	t.Parallel()

	repository := &repositoryStub{}
	cfg := serviceconfig.DefaultBusinessConfig()
	cfg.AnomalousPricePercentageThreshold = 55
	cfg.AnomalousPriceMinPrice = 123_456
	service := NewService(repository, configProviderStub{config: cfg}, nil, nil, nil)
	year := 2023

	require.NoError(t, service.ProcessAnomalousPricesForYear(t.Context(), &year))
	assert.Equal(t, 55.0, repository.threshold)
	assert.Equal(t, 123_456.0, repository.minPrice)
	require.NotNil(t, repository.year)
	assert.Equal(t, year, *repository.year)
	assert.Equal(t, 1, repository.cacheDeletes)
}

func TestProcessAnomalousPricesForYearDoesNotInvalidateAfterFailure(t *testing.T) {
	t.Parallel()

	repository := &repositoryStub{processErr: errors.New("processing failed")}
	service := NewService(repository, nil, nil, nil, nil)

	err := service.ProcessAnomalousPricesForYear(t.Context(), nil)
	require.ErrorContains(t, err, "processing failed")
	assert.Zero(t, repository.cacheDeletes)
}

type configProviderStub struct {
	config serviceconfig.BusinessConfig
}

func (s configProviderStub) GetBusinessConfig(context.Context) (serviceconfig.BusinessConfig, error) {
	return s.config, nil
}

type repositoryStub struct {
	threshold    float64
	minPrice     float64
	year         *int
	processErr   error
	cacheDeletes int
}

func (*repositoryStub) List(context.Context, GetParams) ([]AnomalousPrice, int, error) {
	return nil, 0, nil
}

func (*repositoryStub) ListExportBatch(context.Context, GetParams, int64, int32) ([]AnomalousPrice, error) {
	return nil, nil
}

func (*repositoryStub) Comparison(context.Context, int64) (PriceComparison, error) {
	return PriceComparison{}, nil
}

func (s *repositoryStub) Process(_ context.Context, threshold, minPrice float64, year *int) error {
	s.threshold = threshold
	s.minPrice = minPrice
	s.year = year
	return s.processErr
}

func (s *repositoryStub) DeleteResponseCache(context.Context) error {
	s.cacheDeletes++
	return nil
}

func (*repositoryStub) UpdateStatus(context.Context, common.UpdateRequest) error { return nil }
func (*repositoryStub) AvailableYears(context.Context) ([]int32, error)          { return nil, nil }
func (*repositoryStub) ListAnomalousPricesYears(context.Context) ([]int, error)  { return nil, nil }
func (*repositoryStub) LastUpdatedAt(context.Context) (*time.Time, error)        { return nil, nil }
