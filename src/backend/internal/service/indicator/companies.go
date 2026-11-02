package indicator

import (
	"context"
	"slices"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

// CompanyRepository resolves companies from the registry.
type CompanyRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

// party is a company a row names and the field that holds it.
type party struct {
	bin  string
	into *company.Company
}

// unregistered says what a row shows for a BIN the registry does not know.
type unregistered int

const (
	// keepRow leaves the field as the row was read.
	keepRow unregistered = iota
	// binOnly shows a company that has nothing but its BIN.
	binOnly
)

// attachCompanies returns an enrichment that fills every party of every row
// from one registry lookup. Without a BIN to look up it asks nothing.
func attachCompanies[T any](
	companies CompanyRepository,
	otherwise unregistered,
	parties func(*T) []party,
) func(context.Context, []T) ([]T, error) {
	return func(ctx context.Context, rows []T) ([]T, error) {
		byRow := make([][]party, len(rows))
		var bins []string
		for position := range rows {
			byRow[position] = parties(&rows[position])
			for _, named := range byRow[position] {
				if named.bin != "" {
					bins = append(bins, named.bin)
				}
			}
		}
		if len(bins) == 0 {
			return rows, nil
		}
		slices.Sort(bins)

		found, err := companies.GetCompaniesByBINs(ctx, slices.Compact(bins))
		if err != nil {
			return nil, err
		}
		for _, named := range byRow {
			for _, one := range named {
				if registered, ok := found[one.bin]; ok {
					*one.into = *registered
				} else if otherwise == binOnly && one.bin != "" {
					*one.into = company.Company{BIN: one.bin}
				}
			}
		}
		return rows, nil
	}
}
