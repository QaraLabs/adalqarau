package telegram

import (
	"context"
	"fmt"
)

func (r *repository) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	const op = "telegram.repository.GetUserByUsername"

	row, err := r.queries.GetTelegramUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &User{
		ID:         row.ID,
		Username:   row.Username,
		TelegramID: row.TelegramID,
	}, nil
}
