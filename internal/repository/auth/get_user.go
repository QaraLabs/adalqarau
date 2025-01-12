package auth

import (
	"database/sql"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/lib/pq"
)

func (r *Repository) GetUser(username, passwordHash string) (models.User, []int32, error) {
	query := `
		SELECT username, password, region_id
		FROM users
		WHERE username = $1 AND password = $2;
	`

	var user models.User
	var regions []int32

	err := r.db.QueryRow(query, username, passwordHash).Scan(&user.Username, &user.Password, pq.Array(&regions))
	if err != nil {
		if err == sql.ErrNoRows {
			return models.User{}, nil, models.ErrUserNotFound
		}
		return models.User{}, nil, fmt.Errorf("failed to execute query: %w", err)
	}

	return user, regions, nil
}
