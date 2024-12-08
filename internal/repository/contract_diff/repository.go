package contract_diff

import (
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewContractDiffRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}
