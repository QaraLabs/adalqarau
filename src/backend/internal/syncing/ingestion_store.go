package syncing

import (
	"sync"
	"time"
)

const regionLookupCacheTTL = 5 * time.Minute

type regionLookup struct {
	regionMap     map[string]int32
	sortedAliases []string
}

// IngestionStore reads what the API keeps about contract ingestion: the regions,
// the sync times, and the ingestion generation. Facts themselves live in the analytics service.
type IngestionStore struct {
	queries IngestionQueries

	regionMu        sync.RWMutex
	cachedRegions   *regionLookup
	regionsCachedAt time.Time
}

func NewIngestionStore(queries IngestionQueries) *IngestionStore {
	return &IngestionStore{queries: queries}
}
