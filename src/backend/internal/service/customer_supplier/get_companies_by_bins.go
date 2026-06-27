package customersupplier

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

func (r *Service) GetCompaniesByBINs(
	ctx context.Context,
	bins []string,
) (map[string]*company.Company, error) {
	const op = "customer_supplier.Service.GetCompaniesByBINs"

	if len(bins) == 0 {
		return make(map[string]*company.Company), nil
	}

	uniqueBINs := make([]string, 0, len(bins))
	seen := make(map[string]struct{}, len(bins))
	for _, bin := range bins {
		if bin == "" {
			continue
		}
		if _, ok := seen[bin]; ok {
			continue
		}
		seen[bin] = struct{}{}
		uniqueBINs = append(uniqueBINs, bin)
	}

	if len(uniqueBINs) == 0 {
		return make(map[string]*company.Company), nil
	}

	const maxBatchSize = 1000
	companies := make(map[string]*company.Company, len(uniqueBINs))
	missingBINs := make([]string, 0, len(uniqueBINs))
	now := time.Now()

	r.companyCacheMu.RLock()
	for _, bin := range uniqueBINs {
		cached, ok := r.companyByBINCache[bin]
		if ok && now.Before(cached.expiresAt) {
			companies[bin] = cached.company
			continue
		}
		missingBINs = append(missingBINs, bin)
	}
	r.companyCacheMu.RUnlock()

	for i := 0; i < len(missingBINs); i += maxBatchSize {
		end := i + maxBatchSize
		if end > len(missingBINs) {
			end = len(missingBINs)
		}

		batch := missingBINs[i:end]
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

		r.companyCacheMu.Lock()
		for bin, c := range batchResult {
			r.companyByBINCache[bin] = cachedCompany{
				company:   c,
				expiresAt: now.Add(companyByBINCacheTTL),
			}
		}
		r.companyCacheMu.Unlock()
	}

	return companies, nil
}

func (r *Service) getCompaniesBatch(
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
