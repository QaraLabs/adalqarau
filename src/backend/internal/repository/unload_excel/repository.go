package repository

import "github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"

type Repository struct {
	pool database.DBPool
}

const UnloadCreatedNotifyChannel = "unload_requests_created"

func NewUnloadExcelRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}
