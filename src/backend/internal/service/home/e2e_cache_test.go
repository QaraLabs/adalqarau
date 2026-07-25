package home

import (
	"context"
	"testing"

	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func TestE2EIndicatorSummaryDoesNotPolluteOrdinaryInProcessCache(t *testing.T) {
	repo := &indicatorSummaryRepositoryStub{}
	service := NewService(repo, nil)
	e2eCtx := context_info.SetE2EProvenance(
		t.Context(),
		42,
		"5d1c2c86-8529-44f7-8213-209059756f84",
	)

	if _, err := service.GetIndicatorsSummary(e2eCtx, nil, 2026); err != nil {
		t.Fatalf("E2E GetIndicatorsSummary() error = %v", err)
	}
	if _, err := service.GetIndicatorsSummary(t.Context(), nil, 2026); err != nil {
		t.Fatalf("ordinary GetIndicatorsSummary() error = %v", err)
	}
	if _, err := service.GetIndicatorsSummary(t.Context(), nil, 2026); err != nil {
		t.Fatalf("cached ordinary GetIndicatorsSummary() error = %v", err)
	}
	if repo.summaryCalls != 2 {
		t.Fatalf("repository summary calls = %d, want 2", repo.summaryCalls)
	}
}

func TestE2EVisualizationSummaryDoesNotPolluteOrdinaryInProcessCache(t *testing.T) {
	repo := &indicatorSummaryRepositoryStub{}
	service := NewService(repo, nil)
	e2eCtx := context_info.SetE2EProvenance(
		t.Context(),
		42,
		"5d1c2c86-8529-44f7-8213-209059756f84",
	)

	if _, err := service.GetVisualizationIndicatorsSummary(e2eCtx, 2026); err != nil {
		t.Fatalf("E2E GetVisualizationIndicatorsSummary() error = %v", err)
	}
	if _, err := service.GetVisualizationIndicatorsSummary(t.Context(), 2026); err != nil {
		t.Fatalf("ordinary GetVisualizationIndicatorsSummary() error = %v", err)
	}
	if _, err := service.GetVisualizationIndicatorsSummary(t.Context(), 2026); err != nil {
		t.Fatalf("cached ordinary GetVisualizationIndicatorsSummary() error = %v", err)
	}
	if repo.visualizationCalls != 2 {
		t.Fatalf("repository visualization calls = %d, want 2", repo.visualizationCalls)
	}
}

type indicatorSummaryRepositoryStub struct {
	Repository
	summaryCalls       int
	visualizationCalls int
}

func (s *indicatorSummaryRepositoryStub) GetIndicatorsSummary(
	context.Context,
	region.Regions,
	int32,
) ([]homemodel.IndicatorSummary, error) {
	s.summaryCalls++
	return []homemodel.IndicatorSummary{}, nil
}

func (s *indicatorSummaryRepositoryStub) GetAvailableYears(context.Context) ([]int32, error) {
	return []int32{2026}, nil
}

func (s *indicatorSummaryRepositoryStub) GetVisualizationIndicatorsSummary(
	context.Context,
	int32,
) ([]homemodel.IndicatorSummary, error) {
	s.visualizationCalls++
	return []homemodel.IndicatorSummary{{Indicator: "seasonal_year_end_spike"}}, nil
}
