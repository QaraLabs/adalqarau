package telegram

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	GetTelegramUserByUsername(ctx context.Context, username string) (db.GetTelegramUserByUsernameRow, error)
	NotifyUnloadCreated(ctx context.Context, arg db.NotifyUnloadCreatedParams) error
	UpdateUserTelegramID(ctx context.Context, arg db.UpdateUserTelegramIDParams) error
}
