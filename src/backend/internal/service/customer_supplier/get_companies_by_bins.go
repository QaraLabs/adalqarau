package customersupplier

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

func (s *Service) GetCompaniesByBINs(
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

	s.companyCacheMu.RLock()
	for _, bin := range uniqueBINs {
		cached, ok := s.companyByBINCache[bin]
		if ok && now.Before(cached.expiresAt) {
			companies[bin] = cached.company
			continue
		}
		missingBINs = append(missingBINs, bin)
	}
	s.companyCacheMu.RUnlock()

	for i := 0; i < len(missingBINs); i += maxBatchSize {
		end := i + maxBatchSize
		if end > len(missingBINs) {
			end = len(missingBINs)
		}

		batch := missingBINs[i:end]
		batchResult, err := s.getCompaniesBatch(ctx, batch)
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

		s.companyCacheMu.Lock()
		for bin, c := range batchResult {
			s.companyByBINCache[bin] = cachedCompany{
				company:   c,
				expiresAt: now.Add(companyByBINCacheTTL),
			}
		}
		s.companyCacheMu.Unlock()
	}

	return companies, nil
}

func (s *Service) getCompaniesBatch(
	ctx context.Context,
	bins []string,
) (map[string]*company.Company, error) {
	companies, err := s.repository.ListByBINs(ctx, bins)
	if err != nil {
		return nil, fmt.Errorf("list companies by BIN: %w", err)
	}
	return companies, nil
}
