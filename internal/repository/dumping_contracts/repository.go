package dumping_contracts

import "github.com/jackc/pgx/v5/pgxpool"

type Repository struct {
	pool *pgxpool.Pool
}

func NewDumpingContractsRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}
