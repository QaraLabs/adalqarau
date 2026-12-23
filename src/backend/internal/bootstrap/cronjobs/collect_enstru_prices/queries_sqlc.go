package collectenstruprices

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	BumpIngestionGeneration(ctx context.Context) error
	CreateRefEnstruRegistry(ctx context.Context, refEnstruCode string) (db.RefEnstruRegistry, error)
	ListRefEnstruCodes(ctx context.Context) ([]db.ListRefEnstruCodesRow, error)
	MarkRefEnstruCollected(ctx context.Context, refEnstruCode string) error
}
