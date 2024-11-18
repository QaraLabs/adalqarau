package repository

import (
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewProblematicContractRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}
