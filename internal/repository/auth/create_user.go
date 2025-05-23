package auth

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) CreateUser(ctx context.Context, user models.User) error {
	query := `
		INSERT INTO users (username, password, region_id)
		VALUES ($1, $2, $3);
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		user.Username,
		user.Password,
		pgtype.Array[int32]{Elements: user.Regions, Valid: true},
	)
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	return nil
}
