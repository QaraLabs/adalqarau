package auth

import (
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (r *Repository) CreateUser(user models.User) error {
	query := `
		INSERT INTO users (username, password)
		VALUES ($1, $2);
	`

	_, err := r.db.Exec(query, user.Username, user.Password)
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	return nil
}
