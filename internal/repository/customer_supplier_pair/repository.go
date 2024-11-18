package repository

import (
	"database/sql"

	"github.com/Masterminds/squirrel"
)

type Repository struct {
	db *sql.DB
	sb squirrel.StatementBuilderType
}

func NewCustomerSupplierPairRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
		sb: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar).RunWith(db),
	}
}
