package home

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	ListHomeRegions(ctx context.Context) ([]db.ListHomeRegionsRow, error)
}
