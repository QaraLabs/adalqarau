package minimal_dumping_contracts

import (
	"github.com/DACA-Project/daca-api/internal/tools/database"
)

type Repository struct {
	pool database.DBPool
}

func NewRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}
