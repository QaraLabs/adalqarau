package telegram

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegram"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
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
	telegram  Adapter
	codeStore *ConnectCodeStore
	queries   Queries
	topics    TopicIDs
}

func New(
	telegram Adapter,
	queries Queries,
	kvStore KeyValueStore,
	topics TopicIDs,
) *Service {
	return &Service{
		telegram:  telegram,
		codeStore: NewConnectCodeStore(kvStore),
		queries:   queries,
		topics:    topics,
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

type user struct {
	ID         int32
	Username   string
	TelegramID *int64
}

func (s *Service) getUserByUsername(ctx context.Context, username string) (*user, error) {
	const op = "telegram.Service.getUserByUsername"

	row, err := s.queries.GetTelegramUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &user{
		ID:         row.ID,
		Username:   row.Username,
		TelegramID: row.TelegramID,
	}, nil
}

func (s *Service) updateUserTelegramID(
	ctx context.Context,
	username string,
	telegramID int64,
) error {
	const op = "telegram.Service.updateUserTelegramID"

	err := s.queries.UpdateUserTelegramID(ctx, db.UpdateUserTelegramIDParams{
		TelegramID: &telegramID,
		Username:   username,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
