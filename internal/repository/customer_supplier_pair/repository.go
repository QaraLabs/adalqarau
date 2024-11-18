package repository

import (
	"database/sql"

	"github.com/Masterminds/squirrel"
)

type CustomerSupplierPairRepository struct {
	db *sql.DB
	sb squirrel.StatementBuilderType
}

func NewCustomerSupplierPairRepository(db *sql.DB) *CustomerSupplierPairRepository {
	return &CustomerSupplierPairRepository{
		db: db,
		sb: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar).RunWith(db),
	}
}
