package contract_sum_increase

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
)

type Repository struct {
	pool    database.DBPool
	queries *db.Queries
}

func NewContractDiffRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool, queries: db.New(pool)}
}
