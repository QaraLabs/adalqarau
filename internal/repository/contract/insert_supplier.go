package contract

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) InsertSuppliers(ctx context.Context, suppliers []models.Supplier) error {
	if len(suppliers) == 0 {
		return nil
	}

	uniqueSuppliers := make(map[int64]models.Supplier)
	for _, supplier := range suppliers {
		uniqueSuppliers[supplier.PID] = supplier
	}

	insertBuilder := sq.Insert("suppliers").Columns(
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

	for _, supplier := range uniqueSuppliers {
		insertBuilder = insertBuilder.Values(
			supplier.PID,
			supplier.BIN,
			supplier.IIN,
			supplier.INN,
			supplier.UNP,
			supplier.NameRu,
			supplier.FullNameRu,
			supplier.Email,
			supplier.Phone,
			supplier.Website,
			supplier.CountryCode,
			supplier.Qvazi,
			supplier.Customer,
			supplier.Organizer,
			supplier.MarkNationalCompany,
			supplier.Year,
			supplier.Supplier,
			supplier.TypeSupplier,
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
		return fmt.Errorf("failed to build SQL query for suppliers: %w", err)
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute SQL query for suppliers: %w", err)
	}

	return nil
}
