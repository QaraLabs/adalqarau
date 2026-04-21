package joint_bidders

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/Masterminds/squirrel"
)

// Repository provides data access for frequent co-bidders indicator.
type Repository struct {
	pool database.DBPool
	sb   squirrel.StatementBuilderType
}

// NewRepository creates a new frequent co-bidders repository.
func NewRepository(pool database.DBPool) *Repository {
	return &Repository{
		pool: pool,
		sb:   squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}
