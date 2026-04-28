package telegram

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

func (r *repository) UpdateUserTelegramID(
	ctx context.Context,
	username string,
	telegramID int64,
) error {
	return r.queries.UpdateUserTelegramID(ctx, db.UpdateUserTelegramIDParams{
		TelegramID: &telegramID,
		Username:   username,
	})
}
