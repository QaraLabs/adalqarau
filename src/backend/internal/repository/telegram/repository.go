package telegram

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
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
	queries *db.Queries
}

func New(pool *pgxpool.Pool) Repository {
	return &repository{
		queries: db.New(pool),
	}
}
