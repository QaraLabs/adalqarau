package customer_supplier

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"

	"github.com/jackc/pgx/v5"
)

// GetCompanyByBIN retrieves a single company by BIN.
// Returns an empty company struct if not found (not an error).
func (r *Repository) GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error) {
	const op = "Repository.GetCompanyByBIN"

	if bin == "" {
		return &company.Company{}, nil
	}

	// Use the covering index for optimal performance
	query := `
		SELECT pid, bin, name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer,
			   mark_national_company, year, supplier, type_supplier::INTEGER
		FROM company
		WHERE bin = $1
		LIMIT 1
	`

	var c company.Company
	err := r.pool.QueryRow(ctx, query, bin).Scan(
		&c.PID, &c.BIN,
		&c.NameRu, &c.FullNameRu, &c.Email, &c.Phone, &c.Website,
		&c.CountryCode, &c.Qvazi, &c.Customer, &c.Organizer,
		&c.MarkNationalCompany, &c.Year, &c.Supplier, &c.TypeSupplier,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Return empty c struct when not found (not an error condition)
			return &company.Company{}, nil
		}
		return nil, fmt.Errorf("%s: failed to get c by BIN %s: %w", op, bin, err)
	}

	return &c, nil
}
