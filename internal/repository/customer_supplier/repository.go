package customer_supplier

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewCustomerSupplierRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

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

// GetCompaniesByBINs retrieves multiple companies by their BINs in a single query.
// Returns a map of BIN -> Company for found companies. Missing companies are not included in the result.
// Implements batch processing to handle large BIN lists efficiently.
func (r *Repository) GetCompaniesByBINs(
	ctx context.Context,
	bins []string,
) (map[string]*models.Company, error) {
	const op = "Repository.GetCompaniesByBINs"

	if len(bins) == 0 {
		return make(map[string]*models.Company), nil
	}

	// Filter out empty BINs to avoid unnecessary queries
	filteredBINs := make([]string, 0, len(bins))
	for _, bin := range bins {
		if bin != "" {
			filteredBINs = append(filteredBINs, bin)
		}
	}

	if len(filteredBINs) == 0 {
		return make(map[string]*models.Company), nil
	}

	// Process in batches to avoid query parameter limits and optimize performance
	const maxBatchSize = 1000
	companies := make(map[string]*models.Company)

	for i := 0; i < len(filteredBINs); i += maxBatchSize {
		end := i + maxBatchSize
		if end > len(filteredBINs) {
			end = len(filteredBINs)
		}

		batch := filteredBINs[i:end]
		batchResult, err := r.getCompaniesBatch(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf(
				"%s: batch processing failed for range %d-%d: %w",
				op,
				i,
				end-1,
				err,
			)
		}

		// Merge batch results
		for bin, company := range batchResult {
			companies[bin] = company
		}
	}

	return companies, nil
}

// getCompaniesBatch processes a single batch of BINs.
func (r *Repository) getCompaniesBatch(
	ctx context.Context,
	bins []string,
) (map[string]*models.Company, error) {
	// Use covering index for optimal performance - avoids heap lookups
	query := `
		SELECT pid, bin, name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer,
			   mark_national_company, year, supplier, type_supplier::INTEGER
		FROM company
		WHERE bin = ANY($1)
		ORDER BY bin -- Ensure consistent ordering for better performance
	`

	rows, err := r.pool.Query(ctx, query, bins)
	if err != nil {
		return nil, fmt.Errorf("failed to execute batch query: %w", err)
	}
	defer rows.Close()

	companies := make(map[string]*models.Company, len(bins))
	for rows.Next() {
		var company models.Company
		if err = rows.Scan(
			&company.PID, &company.BIN,
			&company.NameRu, &company.FullNameRu, &company.Email, &company.Phone, &company.Website,
			&company.CountryCode, &company.Qvazi, &company.Customer, &company.Organizer,
			&company.MarkNationalCompany, &company.Year, &company.Supplier, &company.TypeSupplier,
		); err != nil {
			return nil, fmt.Errorf("failed to scan company row: %w", err)
		}
		companies[company.BIN] = &company
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return companies, nil
}

// GetCompaniesCount returns the total number of companies in the system.
func (r *Repository) GetCompaniesCount(ctx context.Context) (int64, error) {
	const op = "Repository.GetCompaniesCount"

	query := `SELECT COUNT(*) FROM company`

	var count int64
	err := r.pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

// GetCompaniesByType retrieves companies based on their type (customer, supplier).
func (r *Repository) GetCompaniesByType(
	ctx context.Context,
	isCustomer, isSupplier bool,
) ([]models.Company, error) {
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

	var companies []models.Company
	for rows.Next() {
		var c models.Company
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
