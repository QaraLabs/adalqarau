package contract

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type Repository struct {
	queries  Queries
	txSource interface {
		Begin(context.Context) (pgx.Tx, error)
	}
	queriesForTx func(pgx.Tx) Queries
}

func NewRepository(
	queries Queries,
	txSource interface {
		Begin(context.Context) (pgx.Tx, error)
	},
	queriesForTx func(pgx.Tx) Queries,
) *Repository {
	return &Repository{queries: queries, txSource: txSource, queriesForTx: queriesForTx}
}
