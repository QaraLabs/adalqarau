package auth

import (
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/lib/pq"
)

func (r *Repository) CreateUser(user models.User) error {
	query := `
		INSERT INTO users (username, password, region_id)
		VALUES ($1, $2, $3);
	`

	_, err := r.db.Exec(query, user.Username, user.Password, pq.Array(user.Regions))
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	return nil
}
