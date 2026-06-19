package companyindicators

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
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
	pool    querier
	queries *db.Queries
}

func NewCompanyIndicatorsRepository(pool querier) *Repository {
	return &Repository{
		pool:    pool,
		queries: db.New(pool),
	}
}
