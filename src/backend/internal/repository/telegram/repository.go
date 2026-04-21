package telegram

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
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
	pool database.DBPool
}

func New(pool database.DBPool) Repository {
	return &repository{
		pool: pool,
	}
}
