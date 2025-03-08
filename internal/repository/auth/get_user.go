package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/jackc/pgx"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) GetUser(ctx context.Context, username, passwordHash string) (models.User, []int32, error) {
	query := `
		SELECT username, password, region_id
		FROM users
		WHERE username = $1 AND password = $2;
	`

	var user models.User
	var regionArray pgtype.Array[int32]

	err := r.pool.QueryRow(ctx, query, username, passwordHash).Scan(
		&user.Username,
		&user.Password,
		&regionArray,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, nil, models.ErrUserNotFound
		}
		return models.User{}, nil, fmt.Errorf("failed to execute query: %w", err)
	}

	var regions []int32
	if regionArray.Valid {
		regions = regionArray.Elements
	}

	return user, regions, nil
}
