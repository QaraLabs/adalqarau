package repository

import "github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"

type Repository struct {
	pool database.DBPool
}

func NewUnloadExcelRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}
