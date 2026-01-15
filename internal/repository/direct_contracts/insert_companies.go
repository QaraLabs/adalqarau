package direct_contracts

import (
	"context"
	"fmt"
	"strconv"

	"github.com/DACA-Project/daca-api/internal/model/company"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

// InsertCompaniesTx inserts companies within an existing transaction.
func (r *Repository) InsertCompaniesTx(
	ctx context.Context,
	tx pgx.Tx,
	companies []company.Company,
) error {
	if len(companies) == 0 {
		return nil
	}

	uniqueCompanies := make(map[int64]company.Company)
	for _, c := range companies {
		uniqueCompanies[c.PID] = c
	}

	insertBuilder := sq.Insert("company").Columns(
		"pid",
		"bin",
		"name_ru",
		"full_name_ru",
		"email",
		"phone",
		"website",
		"country_code",
		"qvazi",
		"customer",
		"organizer",
		"mark_national_company",
		"year",
		"supplier",
		"type_supplier",
	)

	for _, c := range uniqueCompanies {
		insertBuilder = insertBuilder.Values(
			c.PID,
			c.BIN,
			c.NameRu,
			c.FullNameRu,
			c.Email,
			c.Phone,
			c.Website,
			c.CountryCode,
			c.Qvazi,
			c.Customer,
			c.Organizer,
			c.MarkNationalCompany,
			c.Year,
			c.Supplier,
			strconv.Itoa(c.TypeSupplier),
		)
	}

	insertBuilder = insertBuilder.Suffix(`
        ON CONFLICT (pid) DO UPDATE SET
            bin = EXCLUDED.bin,
            name_ru = EXCLUDED.name_ru,
            full_name_ru = EXCLUDED.full_name_ru,
            email = EXCLUDED.email,
            phone = EXCLUDED.phone,
            website = EXCLUDED.website,
            country_code = EXCLUDED.country_code,
            qvazi = EXCLUDED.qvazi,
            customer = EXCLUDED.customer,
            organizer = EXCLUDED.organizer,
            mark_national_company = EXCLUDED.mark_national_company,
            year = EXCLUDED.year,
            supplier = EXCLUDED.supplier,
            type_supplier = EXCLUDED.type_supplier;
    `)

	query, args, err := insertBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query for companies: %w", err)
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute SQL query for companies: %w", err)
	}

	return nil
}
