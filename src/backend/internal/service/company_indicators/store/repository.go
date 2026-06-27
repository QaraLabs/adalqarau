package companyindicators

import (
	"context"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const inReviewStatus = int(common.InReview)

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

var _ querier = (*pgxpool.Pool)(nil)

type Repository struct {
	pool                    querier
	queries                 *db.Queries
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

func NewCompanyIndicatorsRepository(pool querier) *Repository {
	return &Repository{
		pool:         pool,
		queries:      db.New(pool),
		summaryCache: make(map[string]cachedIndicatorSummary),
	}
}
