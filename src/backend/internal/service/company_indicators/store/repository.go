package companyindicators

import (
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
)

const (
	inReviewStatus             = int(common.InReview)
	riskLevelHigh              = "high"
	riskLevelMedium            = "medium"
	riskLevelLow               = "low"
	companyRiskHighThreshold   = int32(66)
	companyRiskMediumThreshold = int32(31)
	companyRiskTrendWindow     = "5 months"
)

type Repository struct {
	queries                 Queries
	riskViewsCheckMu        sync.RWMutex
	riskViewsKnownPopulated bool
	summaryCacheMu          sync.RWMutex
	summaryCache            map[string]cachedIndicatorSummary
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
