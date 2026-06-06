package customer_supplier

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error) {
	const op = "customer_supplier.Repository.GetCompanyByBIN"

	if bin == "" {
		return &company.Company{}, nil
	}

	row, err := r.queries.GetCompanyByBIN(ctx, bin)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &company.Company{}, nil
		}
		return nil, fmt.Errorf("%s: failed to get c by BIN %s: %w", op, bin, err)
	}

	return &company.Company{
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
	}, nil
}
