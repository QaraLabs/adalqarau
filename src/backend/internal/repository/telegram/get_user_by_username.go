package telegram

import "context"

func (r *repository) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	row, err := r.queries.GetTelegramUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	return &User{
		ID:         row.ID,
		Username:   row.Username,
		TelegramID: row.TelegramID,
	}, nil
}
