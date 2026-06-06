package customer_supplier

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

func (r *Repository) GetCompaniesByType(
	ctx context.Context,
	isCustomer, isSupplier bool,
) ([]company.Company, error) {
	const op = "customer_supplier.Repository.GetCompaniesByType"

	if !isCustomer && !isSupplier {
		return nil, nil
	}

	rows, err := r.queries.ListCompaniesByType(ctx, db.ListCompaniesByTypeParams{
		IsCustomer: isCustomer,
		IsSupplier: isSupplier,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: query failed: %w", op, err)
	}

	companies := make([]company.Company, 0, len(rows))
	for _, row := range rows {
		companies = append(companies, company.Company{
			PID:                 row.Pid,
			BIN:                 row.Bin,
			NameRu:              row.NameRu,
			FullNameRu:          row.FullNameRu,
			NameKk:              row.NameKk,
			FullNameKk:          row.FullNameKk,
			Email:               row.Email,
			Phone:               row.Phone,
			Website:             row.Website,
			CountryCode:         row.CountryCode,
			Qvazi:               int(row.Qvazi),
			Customer:            int(row.Customer),
			Organizer:           int(row.Organizer),
			MarkNationalCompany: int(row.MarkNationalCompany),
			Year:                int(row.Year),
			Supplier:            int(row.Supplier),
			TypeSupplier:        int(row.TypeSupplier),
		})
	}

	return companies, nil
}
