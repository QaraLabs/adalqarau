package syncing

// IngestionStore reads what the API keeps about contract ingestion: the regions,
// the sync times, and the ingestion generation. Facts themselves live in the analytics service.
type IngestionStore struct {
	queries IngestionQueries
}

func NewIngestionStore(queries IngestionQueries) *IngestionStore {
	return &IngestionStore{queries: queries}
}
