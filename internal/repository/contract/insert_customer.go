package contract

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) InsertCustomers(ctx context.Context, customers []models.Customer) error {
	if len(customers) == 0 {
		return nil
	}

	uniqueCustomers := make(map[int64]models.Customer)
	for _, customer := range customers {
		uniqueCustomers[customer.PID] = customer
	}

	insertBuilder := sq.Insert("customers").Columns(
		"pid",
		"bin",
		"iin",
		"inn",
		"unp",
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

	for _, customer := range uniqueCustomers {
		insertBuilder = insertBuilder.Values(
			customer.PID,
			customer.BIN,
			customer.IIN,
			customer.INN,
			customer.UNP,
			customer.NameRu,
			customer.FullNameRu,
			customer.Email,
			customer.Phone,
			customer.Website,
			customer.CountryCode,
			customer.Qvazi,
			customer.Customer,
			customer.Organizer,
			customer.MarkNationalCompany,
			customer.Year,
			customer.Supplier,
			customer.TypeSupplier,
		)
	}

	insertBuilder = insertBuilder.Suffix(`
        ON CONFLICT (pid) DO UPDATE SET
            bin = EXCLUDED.bin,
            iin = EXCLUDED.iin,
            inn = EXCLUDED.inn,
            unp = EXCLUDED.unp,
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
		return fmt.Errorf("failed to build SQL query for customers: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute SQL query for customers: %w", err)
	}

	return nil
}
