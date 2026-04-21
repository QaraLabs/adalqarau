package admin

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
)

type Repository struct {
	pool database.DBPool
}

func NewRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}
