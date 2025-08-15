package customer_supplier

import "github.com/jackc/pgx/v5/pgxpool"

type Repository struct {
	pool *pgxpool.Pool
}

func NewCustomerSupplierRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}
