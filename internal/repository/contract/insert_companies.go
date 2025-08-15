package contract

import (
	"context"
	"fmt"
	"strconv"

	"github.com/DACA-Project/daca-api/internal/model/company"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) InsertCompanies(ctx context.Context, companies []company.Company) error {
	if len(companies) == 0 {
		return nil
	}

	uniqueCompanies := make(map[int64]company.Company)
	for _, company := range companies {
		uniqueCompanies[company.PID] = company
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

	for _, company := range uniqueCompanies {
		insertBuilder = insertBuilder.Values(
			company.PID,
			company.BIN,
			company.NameRu,
			company.FullNameRu,
			company.Email,
			company.Phone,
			company.Website,
			company.CountryCode,
			company.Qvazi,
			company.Customer,
			company.Organizer,
			company.MarkNationalCompany,
			company.Year,
			company.Supplier,
			strconv.Itoa(company.TypeSupplier),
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

	_, err = r.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute SQL query for companies: %w", err)
	}

	return nil
}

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
	for _, company := range companies {
		uniqueCompanies[company.PID] = company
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

	for _, company := range uniqueCompanies {
		insertBuilder = insertBuilder.Values(
			company.PID,
			company.BIN,
			company.NameRu,
			company.FullNameRu,
			company.Email,
			company.Phone,
			company.Website,
			company.CountryCode,
			company.Qvazi,
			company.Customer,
			company.Organizer,
			company.MarkNationalCompany,
			company.Year,
			company.Supplier,
			strconv.Itoa(company.TypeSupplier),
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
