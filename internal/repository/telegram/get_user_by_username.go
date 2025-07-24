package telegram

import "context"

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
