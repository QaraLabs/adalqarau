package customer_supplier

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/Masterminds/squirrel"
)

type Repository struct {
	db *sql.DB
	sb squirrel.StatementBuilderType
}

func NewCustomerSupplierRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
		sb: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar).RunWith(db),
	}
}

func (r *Repository) GetSupplierByBIN(ctx context.Context, identifier string) (*models.Supplier, error) {
	query := r.sb.
		Select("pid, bin, iin, inn, unp, name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer, mark_national_company, year, supplier, type_supplier").
		From("suppliers").
		Where(squirrel.Or{
			squirrel.Eq{"bin": identifier},
			squirrel.Eq{"iin": identifier},
			squirrel.Eq{"inn": identifier},
			squirrel.Eq{"unp": identifier},
		})

	var supplier models.Supplier
	if err := query.QueryRowContext(ctx).Scan(
		&supplier.PID, &supplier.BIN, &supplier.IIN, &supplier.INN, &supplier.UNP,
		&supplier.NameRu, &supplier.FullNameRu, &supplier.Email, &supplier.Phone, &supplier.Website,
		&supplier.CountryCode, &supplier.Qvazi, &supplier.Customer, &supplier.Organizer,
		&supplier.MarkNationalCompany, &supplier.Year, &supplier.Supplier, &supplier.TypeSupplier,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, fmt.Errorf("failed to get supplier by identifier: %w", err)
	}
	return &supplier, nil
}

func (r *Repository) GetCustomerByBIN(ctx context.Context, identifier string) (*models.Customer, error) {
	query := r.sb.
		Select("pid, bin, iin, inn, unp, name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer, mark_national_company, year, supplier, type_supplier").
		From("customers").
		Where(squirrel.Or{
			squirrel.Eq{"bin": identifier},
			squirrel.Eq{"iin": identifier},
			squirrel.Eq{"inn": identifier},
			squirrel.Eq{"unp": identifier},
		})

	var customer models.Customer
	if err := query.QueryRowContext(ctx).Scan(
		&customer.PID, &customer.BIN, &customer.IIN, &customer.INN, &customer.UNP,
		&customer.NameRu, &customer.FullNameRu, &customer.Email, &customer.Phone, &customer.Website,
		&customer.CountryCode, &customer.Qvazi, &customer.Customer, &customer.Organizer,
		&customer.MarkNationalCompany, &customer.Year, &customer.Supplier, &customer.TypeSupplier,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, fmt.Errorf("failed to get customer by identifier: %w", err)
	}
	return &customer, nil
}

func (r *Repository) GetSuppliersByBINs(ctx context.Context, bins []string) (map[string]*models.Supplier, error) {
	query := r.sb.
		Select("pid, bin, iin, inn, unp, name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer, mark_national_company, year, supplier, type_supplier").
		From("suppliers").
		Where(squirrel.Eq{"bin": bins})

	rows, err := query.QueryContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get suppliers by bins: %w", err)
	}
	defer rows.Close()

	suppliers := make(map[string]*models.Supplier)
	for rows.Next() {
		var supplier models.Supplier
		if err := rows.Scan(
			&supplier.PID, &supplier.BIN, &supplier.IIN, &supplier.INN, &supplier.UNP,
			&supplier.NameRu, &supplier.FullNameRu, &supplier.Email, &supplier.Phone, &supplier.Website,
			&supplier.CountryCode, &supplier.Qvazi, &supplier.Customer, &supplier.Organizer,
			&supplier.MarkNationalCompany, &supplier.Year, &supplier.Supplier, &supplier.TypeSupplier,
		); err != nil {
			return nil, fmt.Errorf("failed to scan supplier: %w", err)
		}
		suppliers[supplier.BIN] = &supplier
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return suppliers, nil
}

func (r *Repository) GetCustomersByBINs(ctx context.Context, bins []string) (map[string]*models.Customer, error) {
	query := r.sb.
		Select("pid, bin, iin, inn, unp, name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer, mark_national_company, year, supplier, type_supplier").
		From("customers").
		Where(squirrel.Eq{"bin": bins})

	rows, err := query.QueryContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get customers by bins: %w", err)
	}
	defer rows.Close()

	customers := make(map[string]*models.Customer)
	for rows.Next() {
		var customer models.Customer
		if err := rows.Scan(
			&customer.PID, &customer.BIN, &customer.IIN, &customer.INN, &customer.UNP,
			&customer.NameRu, &customer.FullNameRu, &customer.Email, &customer.Phone, &customer.Website,
			&customer.CountryCode, &customer.Qvazi, &customer.Customer, &customer.Organizer,
			&customer.MarkNationalCompany, &customer.Year, &customer.Supplier, &customer.TypeSupplier,
		); err != nil {
			return nil, fmt.Errorf("failed to scan customer: %w", err)
		}
		customers[customer.BIN] = &customer
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return customers, nil
}
