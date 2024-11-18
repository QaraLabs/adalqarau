package contract

import (
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewContractRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}
