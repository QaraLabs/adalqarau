// Package companyindicators stores the company reports generated each day
// and who asked for them.
package companyindicators

type Repository struct {
	queries Queries
}

func NewCompanyIndicatorsRepository(queries Queries) *Repository {
	return &Repository{queries: queries}
}
