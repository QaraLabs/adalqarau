package company_indicators

import "github.com/DACA-Project/daca-api/internal/tools/database"

type Repository struct {
	pool database.DBPool
}

func NewCompanyIndicatorsRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}
