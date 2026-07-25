package customersupplier

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/jackc/pgx/v5"
)

type Queries interface {
	CountCompanies(ctx context.Context) (int64, error)
	GetCompanyByBIN(ctx context.Context, bin string) (db.GetCompanyByBINRow, error)
	ListCompaniesByBINs(ctx context.Context, bins []string) ([]db.ListCompaniesByBINsRow, error)
	ListCompaniesByType(ctx context.Context, arg db.ListCompaniesByTypeParams) ([]db.ListCompaniesByTypeRow, error)
}

type Repository struct{ queries Queries }

func NewRepository(queries Queries) *Repository { return &Repository{queries: queries} }

func (r *Repository) Count(ctx context.Context) (int64, error) {
	count, err := r.queries.CountCompanies(ctx)
	if err != nil {
		return 0, fmt.Errorf("count companies: %w", err)
	}
	return count, nil
}

func (r *Repository) GetByBIN(ctx context.Context, bin string) (*company.Company, error) {
	row, err := r.queries.GetCompanyByBIN(ctx, bin)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get company by BIN %q: %w", bin, err)
	}
	value := mapCompany(row.Pid, row.Bin, row.NameRu, row.FullNameRu, row.NameKk, row.FullNameKk,
		row.Email, row.Phone, row.Website, row.CountryCode, row.Qvazi, row.Customer, row.Organizer,
		row.MarkNationalCompany, row.Year, row.Supplier, row.TypeSupplier)
	return &value, nil
}

func (r *Repository) ListByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error) {
	rows, err := r.queries.ListCompaniesByBINs(ctx, bins)
	if err != nil {
		return nil, fmt.Errorf("list companies by BIN: %w", err)
	}
	result := make(map[string]*company.Company, len(rows))
	for _, row := range rows {
		value := mapCompany(row.Pid, row.Bin, row.NameRu, row.FullNameRu, row.NameKk, row.FullNameKk,
			row.Email, row.Phone, row.Website, row.CountryCode, row.Qvazi, row.Customer, row.Organizer,
			row.MarkNationalCompany, row.Year, row.Supplier, row.TypeSupplier)
		result[row.Bin] = &value
	}
	return result, nil
}

func (r *Repository) ListByType(ctx context.Context, isCustomer, isSupplier bool) ([]company.Company, error) {
	rows, err := r.queries.ListCompaniesByType(ctx, db.ListCompaniesByTypeParams{IsCustomer: isCustomer, IsSupplier: isSupplier})
	if err != nil {
		return nil, fmt.Errorf("list companies by type: %w", err)
	}
	result := make([]company.Company, 0, len(rows))
	for _, row := range rows {
		result = append(result, mapCompany(row.Pid, row.Bin, row.NameRu, row.FullNameRu, row.NameKk, row.FullNameKk,
			row.Email, row.Phone, row.Website, row.CountryCode, row.Qvazi, row.Customer, row.Organizer,
			row.MarkNationalCompany, row.Year, row.Supplier, row.TypeSupplier))
	}
	return result, nil
}

func mapCompany(pid int64, bin, nameRu, fullNameRu, nameKk, fullNameKk, email, phone, website,
	countryCode string, qvazi, customer, organizer, national, year, supplier, supplierType int32,
) company.Company {
	return company.Company{PID: pid, BIN: bin, NameRu: nameRu, FullNameRu: fullNameRu, NameKk: nameKk,
		FullNameKk: fullNameKk, Email: email, Phone: phone, Website: website, CountryCode: countryCode,
		Qvazi: int(qvazi), Customer: int(customer), Organizer: int(organizer), MarkNationalCompany: int(national),
		Year: int(year), Supplier: int(supplier), TypeSupplier: int(supplierType)}
}
