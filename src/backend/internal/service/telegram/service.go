package telegram

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegram"
	telegrammodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

//go:generate minimock -i Adapter -o ./mocks/ -s "_mock.go"

// Adapter defines the interface for sending messages via Telegram.
type Adapter interface {
	SendMessage(ctx context.Context, text string, topicID *int) error
	SendMessageWithFormat(ctx context.Context, text string, topicID *int, parseMode string) error
	GetToken() string
}

//go:generate minimock -i KeyValueStore -o ./mocks/ -s "_mock.go"

type Repository interface {
	GetUserByUsername(context.Context, string) (*telegrammodel.PersistedUser, error)
	UpdateUserTelegramID(context.Context, string, int64) error
}

// KeyValueStore defines the interface for key-value storage (Valkey/Redis).
type KeyValueStore interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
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
	telegram   Adapter
	codeStore  *ConnectCodeStore
	repository Repository
	topics     TopicIDs
}

func New(
	telegram Adapter,
	repository Repository,
	kvStore KeyValueStore,
	topics TopicIDs,
) *Service {
	return &Service{
		telegram:   telegram,
		codeStore:  NewConnectCodeStore(kvStore),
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

	suppress, err := s.shouldSuppressE2ETelegram(ctx, username)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if suppress {
		return nil
	}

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

	suppress, err := s.shouldSuppressE2ETelegram(ctx, username)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if suppress {
		return nil
	}

	user, err := s.getUserByUsername(ctx, username)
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
	const op = "telegram.Service.SendNotificationToAdminChat"

	if context_info.IsE2E(ctx) {
		return nil
	}

	// Send the message with Markdown parsing
	var topicID *int
	if s.topics.Errors > 0 {
		topicID = &s.topics.Errors
	}

	err := s.telegram.SendMessageWithFormat(ctx, message, topicID, "Markdown")
	if err != nil {
		return fmt.Errorf("%s: send admin notification: %w", op, err)
	}

	logger.Info(ctx, "Admin notification sent successfully", slog.String("operation", op))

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
