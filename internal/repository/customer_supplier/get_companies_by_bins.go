package customer_supplier

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/company"

	"github.com/jackc/pgx/v5"
)

// GetCompaniesByBINs retrieves multiple companies by their BINs in a single query.
// Returns a map of BIN -> Company for found companies. Missing companies are not included in the result.
// Implements batch processing to handle large BIN lists efficiently.
func (r *Repository) GetCompaniesByBINs(
	ctx context.Context,
	bins []string,
) (map[string]*company.Company, error) {
	const op = "Repository.GetCompaniesByBINs"

	if len(bins) == 0 {
		return make(map[string]*company.Company), nil
	}

	// Filter out empty BINs to avoid unnecessary queries
	filteredBINs := make([]string, 0, len(bins))
	for _, bin := range bins {
		if bin != "" {
			filteredBINs = append(filteredBINs, bin)
		}
	}

	if len(filteredBINs) == 0 {
		return make(map[string]*company.Company), nil
	}

	// Process in batches to avoid query parameter limits and optimize performance
	const maxBatchSize = 1000
	companies := make(map[string]*company.Company)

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
) (map[string]*company.Company, error) {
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

	companiesList, err := pgx.CollectRows(rows, pgx.RowToStructByName[company.Company])
	if err != nil {
		return nil, fmt.Errorf("failed to collect company rows: %w", err)
	}

	companies := make(map[string]*company.Company, len(companiesList))
	for i := range companiesList {
		comp := &companiesList[i]
		companies[comp.BIN] = comp
	}

	return companies, nil
}
