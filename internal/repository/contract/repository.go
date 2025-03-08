package contract

import "github.com/jackc/pgx/v5/pgxpool"

type Repository struct {
	pool *pgxpool.Pool
}

func NewContractRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}
