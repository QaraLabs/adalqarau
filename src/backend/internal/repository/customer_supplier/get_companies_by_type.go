package customer_supplier

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"

	"github.com/Masterminds/squirrel"
)

// GetCompaniesByType retrieves companies based on their type (customer, supplier).
func (r *Repository) GetCompaniesByType(
	ctx context.Context,
	isCustomer, isSupplier bool,
) ([]company.Company, error) {
	const op = "Repository.GetCompaniesByType"

	if !isCustomer && !isSupplier {
		return nil, nil
	}

	builder := squirrel.Select(
		"pid",
		"bin",
		"name_ru",
		"full_name_ru",
		"email",
		"phone",
		"website",
		"country_code",
		"qvazi",
		"customer",
		"organizer",
		"mark_national_company",
		"year",
		"supplier",
		"type_supplier::INTEGER",
	).
		From("company").
		OrderBy("name_ru").
		PlaceholderFormat(squirrel.Dollar)

	// Добавляем условия
	predicates := squirrel.Or{}
	if isCustomer {
		predicates = append(predicates, squirrel.Eq{"customer": true})
	}
	if isSupplier {
		predicates = append(predicates, squirrel.Eq{"supplier": true})
	}
	builder = builder.Where(predicates)

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to build query: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query failed: %w", op, err)
	}
	defer rows.Close()

	var companies []company.Company
	for rows.Next() {
		var c company.Company
		if err = rows.Scan(
			&c.PID, &c.BIN,
			&c.NameRu, &c.FullNameRu, &c.Email, &c.Phone, &c.Website,
			&c.CountryCode, &c.Qvazi, &c.Customer, &c.Organizer,
			&c.MarkNationalCompany, &c.Year, &c.Supplier, &c.TypeSupplier,
		); err != nil {
			return nil, fmt.Errorf("%s: scan failed: %w", op, err)
		}
		companies = append(companies, c)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: row iteration error: %w", op, err)
	}

	return companies, nil
}
