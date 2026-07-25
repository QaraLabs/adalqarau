package collectenstruprices

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	enstrudata "github.com/QaraLabs/adalqarau/src/backend/internal/repository/enstru_price_data"
)

type Queries interface {
	enstrudata.Queries
	CreateRefEnstruRegistry(ctx context.Context, refEnstruCode string) (db.RefEnstruRegistry, error)
	RefEnstruRegistryExists(ctx context.Context, refEnstruCode string) (bool, error)
}
