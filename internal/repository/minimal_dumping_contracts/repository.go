package minimal_dumping_contracts

import (
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/Masterminds/squirrel"
)

type Repository struct {
	pool database.DBPool
	sb   squirrel.StatementBuilderType
}

func NewRepository(pool database.DBPool) *Repository {
	return &Repository{
		pool: pool,
		sb:   squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}
