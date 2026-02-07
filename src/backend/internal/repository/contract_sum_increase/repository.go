package contract_sum_increase

import "github.com/DACA-Project/daca-api/internal/tools/database"

type Repository struct {
	pool database.DBPool
}

func NewContractDiffRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}
