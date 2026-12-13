package customersupplier

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

func (s *Service) GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error) {
	if bin == "" {
		return nil, nil
	}
	now := time.Now()
	s.companyCacheMu.RLock()
	cached, ok := s.companyByBINCache[bin]
	s.companyCacheMu.RUnlock()
	if ok && now.Before(cached.expiresAt) {
		return cached.company, nil
	}
	value, err := s.repository.GetByBIN(ctx, bin)
	if err != nil {
		return nil, fmt.Errorf("get company by BIN %q: %w", bin, err)
	}
	if value != nil {
		s.companyCacheMu.Lock()
		s.cacheCompanyLocked(bin, value, now)
		s.companyCacheMu.Unlock()
	}
	return value, nil
}
