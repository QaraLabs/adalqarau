package auth

import (
	"database/sql"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (r *Repository) GetUser(username, passwordHash string) (models.User, error) {
	query := `
		SELECT username, password, regions
		FROM users
		WHERE username = $1 AND password = $2;
	`

	var user models.User
	err := r.db.QueryRow(query, username, passwordHash).Scan(&user.Username, &user.Password, &user.Regions)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.User{}, models.ErrUserNotFound
		}
		return models.User{}, fmt.Errorf("failed to execute query: %w", err)
	}

	return user, nil
}
