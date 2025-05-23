package customer_supplier

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewCustomerSupplierRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) GetCompanyByBIN(ctx context.Context, bin string) (*models.Company, error) {
	query := `
		SELECT pid, bin, name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer,
			   mark_national_company, year, supplier, type_supplier::INTEGER
		FROM company
		WHERE bin = $1
	`

	var company models.Company
	err := r.pool.QueryRow(ctx, query, bin).Scan(
		&company.PID, &company.BIN,
		&company.NameRu, &company.FullNameRu, &company.Email, &company.Phone, &company.Website,
		&company.CountryCode, &company.Qvazi, &company.Customer, &company.Organizer,
		&company.MarkNationalCompany, &company.Year, &company.Supplier, &company.TypeSupplier,
	)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return &company, nil
		}
		return nil, fmt.Errorf("failed to get company by BIN: %w", err)
	}

	return &company, nil
}

func (r *Repository) GetCompaniesByBINs(
	ctx context.Context,
	bins []string,
) (map[string]*models.Company, error) {
	query := `
		SELECT pid, bin, name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer,
			   mark_national_company, year, supplier, type_supplier::INTEGER
		FROM company
		WHERE bin = ANY($1)
	`

	rows, err := r.pool.Query(ctx, query, bins)
	if err != nil {
		return nil, fmt.Errorf("failed to get companies by BINs: %w", err)
	}
	defer rows.Close()

	companies := make(map[string]*models.Company)
	for rows.Next() {
		var company models.Company
		if err = rows.Scan(
			&company.PID, &company.BIN,
			&company.NameRu, &company.FullNameRu, &company.Email, &company.Phone, &company.Website,
			&company.CountryCode, &company.Qvazi, &company.Customer, &company.Organizer,
			&company.MarkNationalCompany, &company.Year, &company.Supplier, &company.TypeSupplier,
		); err != nil {
			return nil, fmt.Errorf("failed to scan company: %w", err)
		}
		companies[company.BIN] = &company
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return companies, nil
}
