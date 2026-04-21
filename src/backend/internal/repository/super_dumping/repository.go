package super_dumping

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
)

type Repository struct {
	pool    database.DBPool
	queries *db.Queries
}

func NewDumpingContractsRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool, queries: db.New(pool)}
}
