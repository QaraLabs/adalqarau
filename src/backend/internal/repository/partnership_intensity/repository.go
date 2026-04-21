package repository

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/Masterminds/squirrel"
)

type Repository struct {
	pool database.DBPool
	sb   squirrel.StatementBuilderType
}

func NewCustomerSupplierPairRepository(pool database.DBPool) *Repository {
	return &Repository{
		pool: pool,
		sb:   squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}
