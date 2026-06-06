package telegram

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

func (r *repository) UpdateUserTelegramID(
	ctx context.Context,
	username string,
	telegramID int64,
) error {
	const op = "telegram.repository.UpdateUserTelegramID"

	err := r.queries.UpdateUserTelegramID(ctx, db.UpdateUserTelegramIDParams{
		TelegramID: &telegramID,
		Username:   username,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
