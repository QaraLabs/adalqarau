package telegram

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	telegrammodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
)

type Queries interface {
	GetTelegramUserByUsername(context.Context, string) (db.GetTelegramUserByUsernameRow, error)
	UpdateUserTelegramID(context.Context, db.UpdateUserTelegramIDParams) error
}

type Repository struct{ queries Queries }

func NewRepository(queries Queries) *Repository { return &Repository{queries: queries} }

func (r *Repository) GetUserByUsername(ctx context.Context, username string) (*telegrammodel.PersistedUser, error) {
	row, err := r.queries.GetTelegramUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("get telegram user by username: %w", err)
	}
	return &telegrammodel.PersistedUser{ID: row.ID, Username: row.Username, TelegramID: row.TelegramID}, nil
}

func (r *Repository) UpdateUserTelegramID(ctx context.Context, username string, telegramID int64) error {
	if err := r.queries.UpdateUserTelegramID(ctx, db.UpdateUserTelegramIDParams{TelegramID: &telegramID, Username: username}); err != nil {
		return fmt.Errorf("update user telegram ID: %w", err)
	}
	return nil
}
