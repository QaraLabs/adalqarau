package customer_supplier

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/jackc/pgx/v5"
)

// GetCompanyByBIN retrieves a single company by BIN.
// Returns an empty company struct if not found (not an error).
func (r *Repository) GetCompanyByBIN(ctx context.Context, bin string) (*models.Company, error) {
	const op = "Repository.GetCompanyByBIN"

	if bin == "" {
		return &models.Company{}, nil
	}

	// Use the covering index for optimal performance
	query := `
		SELECT pid, bin, name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer,
			   mark_national_company, year, supplier, type_supplier::INTEGER
		FROM company
		WHERE bin = $1
		LIMIT 1
	`

	var company models.Company
	err := r.pool.QueryRow(ctx, query, bin).Scan(
		&company.PID, &company.BIN,
		&company.NameRu, &company.FullNameRu, &company.Email, &company.Phone, &company.Website,
		&company.CountryCode, &company.Qvazi, &company.Customer, &company.Organizer,
		&company.MarkNationalCompany, &company.Year, &company.Supplier, &company.TypeSupplier,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Return empty company struct when not found (not an error condition)
			return &models.Company{}, nil
		}
		return nil, fmt.Errorf("%s: failed to get company by BIN %s: %w", op, bin, err)
	}

	return &company, nil
}
