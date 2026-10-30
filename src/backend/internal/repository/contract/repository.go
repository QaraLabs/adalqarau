package contract

// Repository reads what the API keeps about contract ingestion: the regions,
// the sync times, and the ingestion generation. Facts themselves live in Argus.
type Repository struct {
	queries Queries
}

func NewRepository(queries Queries) *Repository {
	return &Repository{queries: queries}
}
