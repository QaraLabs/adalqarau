package contract

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) InsertCompanies(ctx context.Context, companies []company.Company) error {
	const op = "contract.Repository.InsertCompanies"

	if len(companies) == 0 {
		return nil
	}

	uniqueCompanies := uniqueCompaniesByPID(companies)

	insertBuilder := sq.Insert("company").Columns(
		"pid",
		"bin",
		"name_ru",
		"full_name_ru",
		"name_kk",
		"full_name_kk",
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

	for _, companyEl := range uniqueCompanies {
		insertBuilder = insertBuilder.Values(
			companyEl.PID,
			companyEl.BIN,
			companyEl.NameRu,
			companyEl.FullNameRu,
			companyEl.NameKk,
			companyEl.FullNameKk,
			companyEl.Email,
			companyEl.Phone,
			companyEl.Website,
			companyEl.CountryCode,
			companyEl.Qvazi,
			companyEl.Customer,
			companyEl.Organizer,
			companyEl.MarkNationalCompany,
			companyEl.Year,
			companyEl.Supplier,
			strconv.Itoa(companyEl.TypeSupplier),
		)
	}

	insertBuilder = insertBuilder.Suffix(`
        ON CONFLICT (pid) DO UPDATE SET
	            bin = EXCLUDED.bin,
	            name_ru = EXCLUDED.name_ru,
	            full_name_ru = EXCLUDED.full_name_ru,
	            name_kk = EXCLUDED.name_kk,
	            full_name_kk = EXCLUDED.full_name_kk,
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
		return fmt.Errorf("%s: failed to build SQL query for companies: %w", op, err)
	}

	_, err = r.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: failed to execute SQL query for companies: %w", op, err)
	}

	return nil
}

// InsertCompaniesTx inserts companies within an existing transaction.
func (r *Repository) InsertCompaniesTx(
	ctx context.Context,
	tx pgx.Tx,
	companies []company.Company,
) error {
	const op = "contract.Repository.InsertCompaniesTx"

	if len(companies) == 0 {
		return nil
	}

	uniqueCompanies := uniqueCompaniesByPID(companies)

	insertBuilder := sq.Insert("company").Columns(
		"pid",
		"bin",
		"name_ru",
		"full_name_ru",
		"name_kk",
		"full_name_kk",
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
			c.NameKk,
			c.FullNameKk,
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
	            name_kk = EXCLUDED.name_kk,
	            full_name_kk = EXCLUDED.full_name_kk,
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
		return fmt.Errorf("%s: failed to build SQL query for companies: %w", op, err)
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: failed to execute SQL query for companies: %w", op, err)
	}

	return nil
}

func uniqueCompaniesByPID(companies []company.Company) []company.Company {
	if len(companies) == 0 {
		return nil
	}

	unique := make(map[int64]company.Company, len(companies))
	for _, c := range companies {
		unique[c.PID] = c
	}

	pids := make([]int64, 0, len(unique))
	for pid := range unique {
		pids = append(pids, pid)
	}
	sort.Slice(pids, func(i, j int) bool {
		return pids[i] < pids[j]
	})

	result := make([]company.Company, 0, len(unique))
	for _, pid := range pids {
		result = append(result, unique[pid])
	}

	return result
}
