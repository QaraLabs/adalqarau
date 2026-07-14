package customersupplier

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	CountCompanies(ctx context.Context) (int64, error)
	GetCompanyByBIN(ctx context.Context, bin string) (db.GetCompanyByBINRow, error)
	ListCompaniesByBINs(ctx context.Context, bins []string) ([]db.ListCompaniesByBINsRow, error)
	ListCompaniesByType(ctx context.Context, arg db.ListCompaniesByTypeParams) ([]db.ListCompaniesByTypeRow, error)
}
