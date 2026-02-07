package repository

import (
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
)

type Repository struct {
	pool database.DBPool
}

func NewProblematicContractRepository(pool database.DBPool) *Repository {
	return &Repository{
		pool: pool,
	}
}
