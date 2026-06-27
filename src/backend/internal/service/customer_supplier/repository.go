package customersupplier

import (
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/jackc/pgx/v5/pgxpool"
)

const companyByBINCacheTTL = 5 * time.Minute

type Service struct {
	pool              *pgxpool.Pool
	queries           *db.Queries
	companyByBINCache map[string]cachedCompany
	companyCacheMu    sync.RWMutex
}

type cachedCompany struct {
	company   *company.Company
	expiresAt time.Time
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{
		pool:              pool,
		queries:           db.New(pool),
		companyByBINCache: make(map[string]cachedCompany),
	}
}
