package telegram

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/internal/adapter/telegram"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	telegramRepo "github.com/DACA-Project/daca-api/internal/repository/telegram"
)

//go:generate minimock -i Adapter -o ./mocks/ -s "_mock.go"

// Adapter defines the interface for sending messages via Telegram.
type Adapter interface {
	SendMessage(ctx context.Context, text string, topicID *int) error
	SendMessageWithFormat(ctx context.Context, text string, topicID *int, parseMode string) error
	GetToken() string
}

//go:generate minimock -i Repository -o ./mocks/ -s "_mock.go"

// Repository defines the interface for telegram-related database operations.
type Repository interface {
	UpdateUserTelegramID(ctx context.Context, username string, telegramID int64) error
	GetUserByUsername(ctx context.Context, username string) (*telegramRepo.User, error)
}

//go:generate minimock -i VaultClient -o ./mocks/ -s "_mock.go"

// VaultClient defines the interface for interacting with HashiCorp Vault.
type VaultClient interface {
	StoreWithTTL(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Get(ctx context.Context, key string) (interface{}, error)
	Delete(ctx context.Context, key string) error
}

// TopicIDs contains the topic IDs for different notification types.
type TopicIDs struct {
	Errors      int
	Unloads     int
	UserActions int
}

type Service struct {
	telegram     Adapter
	codeStore    *ConnectCodeStore
	telegramRepo Repository
	topics       TopicIDs
}

func New(
	telegram Adapter,
	telegramRepo Repository,
	vaultClient VaultClient,
	topics TopicIDs,
) *Service {
	return &Service{
		telegram:     telegram,
		codeStore:    NewConnectCodeStore(vaultClient),
		telegramRepo: telegramRepo,
		topics:       topics,
	}
}

func (s *Service) GenerateConnectCode(ctx context.Context, telegramID int64) (string, error) {
	const op = "Service.GenerateConnectCode"

	code, err := s.codeStore.GenerateCode(ctx, telegramID)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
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
	var topicID *int
	if s.topics.Errors > 0 {
		topicID = &s.topics.Errors
	}

	err := s.telegram.SendMessageWithFormat(ctx, message, topicID, "Markdown")
	if err != nil {
		return fmt.Errorf("%s: failed to send admin notification: %w", op, err)
	}

	logger.Info(ctx, "Admin notification sent successfully", logger.WithString("operation", op))

	return nil
}
