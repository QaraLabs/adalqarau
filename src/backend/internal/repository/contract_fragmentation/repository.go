package contract_fragmentation

import (
	"github.com/DACA-Project/daca/src/backend/internal/db"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
)

type Repository struct {
	pool    database.DBPool
	queries *db.Queries
}

func NewRepository(pool database.DBPool) *Repository {
	return &Repository{
		pool:    pool,
		queries: db.New(pool),
	}
}
