package telegram

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	UpdateUserTelegramID(ctx context.Context, username string, telegramID int64) error
	GetUserByUsername(ctx context.Context, username string) (*User, error)
}

type User struct {
	ID         int32  `db:"id"`
	Username   string `db:"username"`
	TelegramID *int64 `db:"telegram_id"`
}

type repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) Repository {
	return &repository{
		pool: pool,
	}
}

func (r *repository) UpdateUserTelegramID(
	ctx context.Context,
	username string,
	telegramID int64,
) error {
	query := `UPDATE users SET telegram_id = $1, updated_at = NOW() WHERE username = $2`
	_, err := r.pool.Exec(ctx, query, telegramID, username)
	return err
}

func (r *repository) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	query := `SELECT id, username, telegram_id FROM users WHERE username = $1`

	var user User
	err := r.pool.QueryRow(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&user.TelegramID,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
