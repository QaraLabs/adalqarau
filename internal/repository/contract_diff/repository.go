package contract_diff

import "github.com/jackc/pgx/v5/pgxpool"

type Repository struct {
	pool *pgxpool.Pool
}

func NewContractDiffRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}
