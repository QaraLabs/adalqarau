package telegram

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/adapter/telegram"
	"github.com/DACA-Project/daca-api/internal/adapter/vault"
	telegramRepo "github.com/DACA-Project/daca-api/internal/repository/telegram"
)

type Service struct {
	telegram     *telegram.Adapter
	codeStore    *ConnectCodeStore
	telegramRepo telegramRepo.Repository
}

func New(
	telegram *telegram.Adapter,
	telegramRepo telegramRepo.Repository,
	vaultClient *vault.Client,
) *Service {
	return &Service{
		telegram:     telegram,
		codeStore:    NewConnectCodeStore(vaultClient),
		telegramRepo: telegramRepo,
	}
}

func (s *Service) GenerateConnectCode(ctx context.Context, telegramID int64) (string, error) {
	code, err := s.codeStore.GenerateCode(ctx, telegramID)
	if err != nil {
		return "", fmt.Errorf("failed to generate connect code: %w", err)
	}

	return code, nil
}

func (s *Service) ConnectUser(ctx context.Context, code string, username string) error {
	telegramID, valid := s.codeStore.ValidateAndConsume(ctx, code)
	if !valid {
		return errors.New("invalid or expired code")
	}

	// Check if user exists
	user, err := s.telegramRepo.GetUserByUsername(ctx, username)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// Update user's telegram ID
	err = s.telegramRepo.UpdateUserTelegramID(ctx, user.Username, telegramID)
	if err != nil {
		return fmt.Errorf("failed to update user telegram ID: %w", err)
	}

	return nil
}

func (s *Service) SendNotificationToUser(
	ctx context.Context,
	username string,
	message string,
) error {
	user, err := s.telegramRepo.GetUserByUsername(ctx, username)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	if user.TelegramID == nil {
		return errors.New("user has no telegram ID connected")
	}

	// Create a temporary adapter for this specific user
	userAdapter := telegram.New(s.telegram.GetToken(), *user.TelegramID)

	return userAdapter.SendMessage(ctx, message, nil)
}
