package contract

import (
	"database/sql"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/Masterminds/squirrel"
)

type Repository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetUser(username, passwordHash string) (models.User, error) {
	query, args, err := squirrel.Select("username", "password").
		From("users").
		Where(squirrel.Eq{"username": username, "password": passwordHash}).
		ToSql()
	if err != nil {
		return models.User{}, fmt.Errorf("failed to build query: %w", err)
	}

	var user models.User
	err = r.db.QueryRow(query, args...).Scan(&user.Username, &user.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.User{}, fmt.Errorf("user not found")
		}
		return models.User{}, fmt.Errorf("failed to execute query: %w", err)
	}

	return user, nil
}
