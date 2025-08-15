package telegram_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/adapter/telegram"
	"github.com/DACA-Project/daca-api/internal/adapter/vault"
	telegramRepo "github.com/DACA-Project/daca-api/internal/repository/telegram"
	telegramService "github.com/DACA-Project/daca-api/internal/service/telegram"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockTelegramRepo mocks the telegram repository.
type MockTelegramRepo struct {
	getUser          func(ctx context.Context, username string) (*telegramRepo.User, error)
	updateTelegramID func(ctx context.Context, username string, telegramID int64) error
}

func (m *MockTelegramRepo) GetUserByUsername(
	ctx context.Context,
	username string,
) (*telegramRepo.User, error) {
	if m.getUser != nil {
		return m.getUser(ctx, username)
	}
	return nil, errors.New("not implemented")
}

func (m *MockTelegramRepo) UpdateUserTelegramID(
	ctx context.Context,
	username string,
	telegramID int64,
) error {
	if m.updateTelegramID != nil {
		return m.updateTelegramID(ctx, username, telegramID)
	}
	return errors.New("not implemented")
}

func TestNew(t *testing.T) {
	t.Parallel()
	telegramAdapter := telegram.New("test-token", 0)
	telegramRepo := &MockTelegramRepo{}
	vaultClient := (*vault.Client)(nil)

	service := telegramService.New(telegramAdapter, telegramRepo, vaultClient)

	assert.NotNil(t, service)
}

func TestService_SendNotificationToUser_UserNotFound(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	telegramAdapter := telegram.New("test-token", 0)
	telegramRepo := &MockTelegramRepo{
		getUser: func(_ context.Context, _ string) (*telegramRepo.User, error) {
			return nil, errors.New("user not found")
		},
	}
	vaultClient := (*vault.Client)(nil)

	service := telegramService.New(telegramAdapter, telegramRepo, vaultClient)

	err := service.SendNotificationToUser(ctx, "nonexistent", "test message")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "user not found")
}

func TestService_SendNotificationToUser_NoTelegramID(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	telegramAdapter := telegram.New("test-token", 0)
	telegramRepo := &MockTelegramRepo{
		getUser: func(_ context.Context, _ string) (*telegramRepo.User, error) {
			return &telegramRepo.User{
				ID:         1,
				Username:   "testuser",
				TelegramID: nil,
			}, nil
		},
	}
	vaultClient := (*vault.Client)(nil)

	service := telegramService.New(telegramAdapter, telegramRepo, vaultClient)

	err := service.SendNotificationToUser(ctx, "testuser", "test message")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "user has no telegram ID connected")
}

func TestMockTelegramRepo_Methods(t *testing.T) {
	t.Parallel()
	repo := &MockTelegramRepo{}
	ctx := t.Context()

	// Test default implementations return errors
	_, err := repo.GetUserByUsername(ctx, "test")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not implemented")

	err = repo.UpdateUserTelegramID(ctx, "test", 123)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not implemented")
}
