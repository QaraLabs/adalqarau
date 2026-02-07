package auth

import "github.com/DACA-Project/daca-api/internal/tools/database"

type Repository struct {
	pool database.DBPool
}

func NewAuthRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}
