// Package jointbidders reads the contracts of the tenders joint bidders
// shared, from the contract facts.
package jointbidders

type Repository struct {
	queries Queries
}

func NewRepository(queries Queries) *Repository {
	return &Repository{queries: queries}
}
