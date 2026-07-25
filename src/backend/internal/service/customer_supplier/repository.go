package customersupplier

import (
	"context"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

const companyByBINCacheTTL = 5 * time.Minute

type Repository interface {
	Count(ctx context.Context) (int64, error)
	GetByBIN(ctx context.Context, bin string) (*company.Company, error)
	ListByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
	ListByType(ctx context.Context, isCustomer, isSupplier bool) ([]company.Company, error)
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
