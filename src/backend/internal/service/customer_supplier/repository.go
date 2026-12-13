package customersupplier

import (
	"context"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

const (
	companyByBINCacheTTL        = 5 * time.Minute
	maxCompanyByBINCacheEntries = 4096
)

type Repository interface {
	GetByBIN(ctx context.Context, bin string) (*company.Company, error)
	ListByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

type Service struct {
	repository        Repository
	companyByBINCache map[string]cachedCompany
	companyCacheMu    sync.RWMutex
}

type cachedCompany struct {
	company   *company.Company
	expiresAt time.Time
}

func NewService(repository Repository) *Service {
	return &Service{
		repository:        repository,
		companyByBINCache: make(map[string]cachedCompany),
	}
}

func (s *Service) cacheCompanyLocked(bin string, c *company.Company, now time.Time) {
	if len(s.companyByBINCache) >= maxCompanyByBINCacheEntries {
		for k, entry := range s.companyByBINCache {
			if !now.Before(entry.expiresAt) {
				delete(s.companyByBINCache, k)
			}
		}
		if len(s.companyByBINCache) >= maxCompanyByBINCacheEntries {
			clear(s.companyByBINCache)
		}
	}
	s.companyByBINCache[bin] = cachedCompany{
		company:   c,
		expiresAt: now.Add(companyByBINCacheTTL),
	}
}
