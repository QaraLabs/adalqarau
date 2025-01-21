package customer_supplier

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/Masterminds/squirrel"
)

type Repository struct {
	db *sql.DB
	sb squirrel.StatementBuilderType
}

func NewCustomerSupplierRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
		sb: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar).RunWith(db),
	}
}

func (r *Repository) GetCompanyByBIN(ctx context.Context, bin string) (*models.Company, error) {
	query := r.sb.
		Select("pid, bin, name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer, mark_national_company, year, supplier, type_supplier").
		From("company").
		Where(squirrel.Or{
			squirrel.Eq{"bin": bin},
		})

	var company models.Company
	if err := query.QueryRowContext(ctx).Scan(
		&company.PID, &company.BIN,
		&company.NameRu, &company.FullNameRu, &company.Email, &company.Phone, &company.Website,
		&company.CountryCode, &company.Qvazi, &company.Customer, &company.Organizer,
		&company.MarkNationalCompany, &company.Year, &company.Supplier, &company.TypeSupplier,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, fmt.Errorf("failed to get company by identifier: %w", err)
	}
	return &company, nil
}

func (r *Repository) GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*models.Company, error) {
	query := r.sb.
		Select("pid, bin, name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer, mark_national_company, year, supplier, type_supplier").
		From("company").
		Where(squirrel.Eq{"bin": bins})

	rows, err := query.QueryContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get companies by bins: %w", err)
	}
	defer rows.Close()

	companies := make(map[string]*models.Company)
	for rows.Next() {
		var company models.Company
		if err := rows.Scan(
			&company.PID, &company.BIN,
			&company.NameRu, &company.FullNameRu, &company.Email, &company.Phone, &company.Website,
			&company.CountryCode, &company.Qvazi, &company.Customer, &company.Organizer,
			&company.MarkNationalCompany, &company.Year, &company.Supplier, &company.TypeSupplier,
		); err != nil {
			return nil, fmt.Errorf("failed to scan company: %w", err)
		}
		companies[company.BIN] = &company
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return companies, nil
}
