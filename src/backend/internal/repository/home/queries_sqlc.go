package home

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	ListHomeCompanyNames(ctx context.Context, bins []string) ([]db.ListHomeCompanyNamesRow, error)
	ListHomeRegions(ctx context.Context) ([]db.ListHomeRegionsRow, error)
}
