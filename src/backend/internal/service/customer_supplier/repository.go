package customersupplier

import (
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

const companyByBINCacheTTL = 5 * time.Minute

type Service struct {
	queries           Queries
	companyByBINCache map[string]cachedCompany
	companyCacheMu    sync.RWMutex
}

type cachedCompany struct {
	company   *company.Company
	expiresAt time.Time
}

func NewService(queries Queries) *Service {
	return &Service{
		queries:           queries,
		companyByBINCache: make(map[string]cachedCompany),
	}
}
