package telegram

import "context"

func (r *repository) UpdateUserTelegramID(
	ctx context.Context,
	username string,
	telegramID int64,
) error {
	query := `UPDATE users SET telegram_id = $1, updated_at = NOW() WHERE username = $2`
	_, err := r.pool.Exec(ctx, query, telegramID, username)
	return err
}
