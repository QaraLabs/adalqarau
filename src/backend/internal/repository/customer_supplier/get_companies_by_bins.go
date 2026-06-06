package customer_supplier

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/samber/lo"
)

func (r *Repository) GetCompaniesByBINs(
	ctx context.Context,
	bins []string,
) (map[string]*company.Company, error) {
	const op = "customer_supplier.Repository.GetCompaniesByBINs"

	if len(bins) == 0 {
		return make(map[string]*company.Company), nil
	}

	filteredBINs := lo.Filter(bins, func(bin string, _ int) bool { return bin != "" })

	if len(filteredBINs) == 0 {
		return make(map[string]*company.Company), nil
	}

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

		for bin, c := range batchResult {
			companies[bin] = c
		}
	}

	return companies, nil
}

func (r *Repository) getCompaniesBatch(
	ctx context.Context,
	bins []string,
) (map[string]*company.Company, error) {
	rows, err := r.queries.ListCompaniesByBINs(ctx, bins)
	if err != nil {
		return nil, fmt.Errorf("failed to execute batch query: %w", err)
	}

	companies := make(map[string]*company.Company, len(bins))
	for _, row := range rows {
		companies[row.Bin] = &company.Company{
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
		}
	}

	return companies, nil
}
