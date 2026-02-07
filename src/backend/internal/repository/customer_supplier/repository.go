package customer_supplier

import "github.com/DACA-Project/daca/src/backend/internal/tools/database"

type Repository struct {
	pool database.DBPool
}

func NewCustomerSupplierRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}
