package companyindicators

import (
	"context"
	"fmt"
	"sync"
	"time"

	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
)

func (r *Repository) ListFilterYears(ctx context.Context) ([]int32, error) {
	years, err := r.queries.ListCompanyFilterYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("company indicators filter years: %w", err)
	}
	return years, nil
}

const (
	riskLevelHigh              = "high"
	riskLevelMedium            = "medium"
	riskLevelLow               = "low"
	companyRiskHighThreshold   = int32(66)
	companyRiskMediumThreshold = int32(31)
	companyRiskTrendWindow     = "5 months"
)

type Repository struct {
	queries        Queries
	summaryCacheMu sync.RWMutex
	summaryCache   map[string]cachedIndicatorSummary
}

type cachedIndicatorSummary struct {
	summary   *company_indicators.IndicatorSummary
	expiresAt time.Time
}

const indicatorSummaryCacheTTL = 2 * time.Minute

func NewCompanyIndicatorsRepository(queries Queries) *Repository {
	return &Repository{
		queries:      queries,
		summaryCache: make(map[string]cachedIndicatorSummary),
	}
}
