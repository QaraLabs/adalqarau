package riskindicators

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	CanAccessIndicator(ctx context.Context, arg db.CanAccessIndicatorParams) (bool, error)
	CheckIndicatorAccessFlags(ctx context.Context, roleIDs []int32) ([]db.CheckIndicatorAccessFlagsRow, error)
}
