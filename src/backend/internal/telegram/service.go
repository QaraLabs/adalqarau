package telegram

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	telegrammodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
)

//go:generate minimock -i Adapter -o ./mocks/ -s "_mock.go"

// Adapter defines the interface for sending messages via Telegram.
type Adapter interface {
	SendMessage(ctx context.Context, text string, topicID *int) error
	SendMessageToChat(ctx context.Context, chatID int64, text string) error
	SendMessageWithFormat(ctx context.Context, text string, topicID *int, parseMode string) error
}

//go:generate minimock -i KeyValueStore -o ./mocks/ -s "_mock.go"

//go:generate minimock -i Repository -o ./mocks/ -s "_mock.go"

type Repository interface {
	GetUserByUsername(context.Context, string) (*telegrammodel.PersistedUser, error)
	UpdateUserTelegramID(context.Context, string, int64) error
}

// KeyValueStore defines the interface for key-value storage (Valkey/Redis).
type KeyValueStore interface {
	Set(ctx context.Context, key string, value any, expiration time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
}

// TopicIDs contains the topic IDs for different notification types.
type TopicIDs struct {
	Errors      int
	Unloads     int
	UserActions int
}

type Service struct {
	logger     *slog.Logger
	telegram   Adapter
	codeStore  *ConnectCodeStore
	repository Repository
	topics     TopicIDs
}

func NewService(
	logger *slog.Logger,
	telegram Adapter,
	repository Repository,
	kvStore KeyValueStore,
	topics TopicIDs,
) *Service {
	return &Service{
		logger:     logging.Required(logger),
		telegram:   telegram,
		codeStore:  NewConnectCodeStore(logger, kvStore),
		repository: repository,
		topics:     topics,
	}
}

func (s *Service) GenerateConnectCode(ctx context.Context, telegramID int64) (string, error) {
	const op = "telegram.Service.GenerateConnectCode"

	code, err := s.codeStore.GenerateCode(ctx, telegramID)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return code, nil
}

func (s *Service) ConnectUser(ctx context.Context, code string, username string) error {
	const op = "telegram.Service.ConnectUser"

	telegramID, valid := s.codeStore.ValidateAndConsume(ctx, code)
	if !valid {
		return fmt.Errorf("%s: invalid or expired code", op)
	}

	user, err := s.getUserByUsername(ctx, username)
	if err != nil {
		return fmt.Errorf("%s: user not found: %w", op, err)
	}

	err = s.updateUserTelegramID(ctx, user.Username, telegramID)
	if err != nil {
		return fmt.Errorf("%s: update user telegram ID: %w", op, err)
	}

	return nil
}

func (s *Service) SendNotificationToUser(
	ctx context.Context,
	username string,
	message string,
) error {
	const op = "telegram.Service.SendNotificationToUser"

	user, err := s.getUserByUsername(ctx, username)
	if err != nil {
		return fmt.Errorf("%s: user not found: %w", op, err)
	}

	if user.TelegramID == nil {
		return fmt.Errorf("%s: user has no telegram ID connected", op)
	}

	err = s.telegram.SendMessageToChat(ctx, *user.TelegramID, message)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// SendNotificationToAdminChat sends a notification to the configured admin chat.
func (s *Service) SendNotificationToAdminChat(ctx context.Context, message string) error {
	const op = "telegram.Service.SendNotificationToAdminChat"

	// Send the message with Markdown parsing
	var topicID *int
	if s.topics.Errors > 0 {
		topicID = &s.topics.Errors
	}

	err := s.telegram.SendMessageWithFormat(ctx, message, topicID, "Markdown")
	if err != nil {
		return fmt.Errorf("%s: send admin notification: %w", op, err)
	}

	s.logger.InfoContext(ctx, "Admin notification sent successfully", slog.String("operation", op))

	return nil
}

func (s *Service) getUserByUsername(ctx context.Context, username string) (*telegrammodel.PersistedUser, error) {
	user, err := s.repository.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("telegram.Service.getUserByUsername: %w", err)
	}
	return user, nil
}

func (s *Service) updateUserTelegramID(ctx context.Context, username string, telegramID int64) error {
	if err := s.repository.UpdateUserTelegramID(ctx, username, telegramID); err != nil {
		return fmt.Errorf("telegram.Service.updateUserTelegramID: %w", err)
	}
	return nil
}
