package telegram

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/internal/adapter/telegram"
	"github.com/DACA-Project/daca-api/internal/adapter/vault"
	telegramRepo "github.com/DACA-Project/daca-api/internal/repository/telegram"
)

var errorsTopic = 3 //nolint:gochecknoglobals // errorsTopic is the topic ID for error notifications in Telegram.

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
	const op = "Service.GenerateConnectCode"

	code, err := s.codeStore.GenerateCode(ctx, telegramID)
	if err != nil {
		return "", fmt.Errorf("%s: failed to generate connect code: %w", op, err)
	}

	return code, nil
}

func (s *Service) ConnectUser(ctx context.Context, code string, username string) error {
	const op = "Service.ConnectUser"

	telegramID, valid := s.codeStore.ValidateAndConsume(ctx, code)
	if !valid {
		return fmt.Errorf("%s: invalid or expired code", op)
	}

	// Check if user exists
	user, err := s.telegramRepo.GetUserByUsername(ctx, username)
	if err != nil {
		return fmt.Errorf("%s: user not found: %w", op, err)
	}

	// Update user's telegram ID
	err = s.telegramRepo.UpdateUserTelegramID(ctx, user.Username, telegramID)
	if err != nil {
		return fmt.Errorf("%s: failed to update user telegram ID: %w", op, err)
	}

	return nil
}

func (s *Service) SendNotificationToUser(
	ctx context.Context,
	username string,
	message string,
) error {
	const op = "Service.SendNotificationToUser"

	user, err := s.telegramRepo.GetUserByUsername(ctx, username)
	if err != nil {
		return fmt.Errorf("%s: user not found: %w", op, err)
	}

	if user.TelegramID == nil {
		return fmt.Errorf("%s: user has no telegram ID connected", op)
	}

	// Create a temporary adapter for this specific user
	userAdapter := telegram.New(s.telegram.GetToken(), *user.TelegramID)

	err = userAdapter.SendMessage(ctx, message, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// SendNotificationToAdminChat sends a notification to the configured admin chat.
func (s *Service) SendNotificationToAdminChat(ctx context.Context, message string) error {
	const op = "Service.SendNotificationToAdminChat"

	// Send the message with Markdown parsing
	err := s.telegram.SendMessageWithFormat(ctx, message, &errorsTopic, "Markdown")
	if err != nil {
		return fmt.Errorf("%s: failed to send admin notification: %w", op, err)
	}

	logger.Info(ctx, "Admin notification sent successfully", logger.WithString("operation", op))

	return nil
}
