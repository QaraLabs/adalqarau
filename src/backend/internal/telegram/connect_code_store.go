package telegram

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
)

const (
	minSixDigitCode       = 100000 // Minimum value for a 6-digit code
	maxSixDigitCode       = 999999 // Maximum value for a 6-digit code
	connectCodeExpiration = 5 * time.Minute
	codeKeyPrefix         = "telegram_code_"
	userKeyPrefix         = "telegram_user_"
)

type ConnectCode struct {
	Code       string    `json:"code"`
	TelegramID int64     `json:"telegram_id"`
	ExpiresAt  time.Time `json:"expires_at"`
}

type ConnectCodeStore struct {
	logger  *slog.Logger
	kvStore KeyValueStore
}

// NewConnectCodeStore creates a new instance of ConnectCodeStore with the provided key-value store.
func NewConnectCodeStore(logger *slog.Logger, kvStore KeyValueStore) *ConnectCodeStore {
	return &ConnectCodeStore{
		logger:  logging.Required(logger),
		kvStore: kvStore,
	}
}

func (s *ConnectCodeStore) GenerateCode(ctx context.Context, telegramID int64) (string, error) {
	const op = "telegram.ConnectCodeStore.GenerateCode"

	s.logger.InfoContext(ctx, "Generating connect code for Telegram user",
		slog.Int64("telegram_id", telegramID))

	// Remove existing code for this user
	userKey := fmt.Sprintf("%s%d", userKeyPrefix, telegramID)
	if existingData, err := s.kvStore.Get(ctx, userKey); err == nil && existingData != "" {
		var userData struct {
			Code string `json:"code"`
		}
		if jsonErr := json.Unmarshal([]byte(existingData), &userData); jsonErr == nil &&
			userData.Code != "" {
			s.logger.DebugContext(ctx, "Removing existing code for user",
				slog.Int64("telegram_id", telegramID))
			// A code left behind still expires; the user only gets a new one.
			if deleteErr := s.kvStore.Delete(ctx, fmt.Sprintf("%s%s", codeKeyPrefix, userData.Code)); deleteErr != nil {
				s.logger.WarnContext(ctx, "Failed to delete the previous connect code",
					slog.Int64("telegram_id", telegramID),
					logging.WithError(deleteErr))
			}
		}
	}

	// Generate new 6-digit code
	code, err := s.generateSixDigitCode()
	if err != nil {
		return "", fmt.Errorf("%s: generate six digit code: %w", op, err)
	}

	s.logger.DebugContext(ctx, "Generated six digit code",
		slog.Int64("telegram_id", telegramID))

	// Ensure code is unique
	for {
		codeKey := fmt.Sprintf("%s%s", codeKeyPrefix, code)
		if existingData, getErr := s.kvStore.Get(ctx, codeKey); getErr != nil ||
			existingData == "" {
			break
		}
		s.logger.DebugContext(ctx, "Code already exists, generating new one")
		code, err = s.generateSixDigitCode()
		if err != nil {
			return "", fmt.Errorf("%s: regenerate six digit code: %w", op, err)
		}
	}

	// Store the code with TTL
	connectCode := ConnectCode{
		Code:       code,
		TelegramID: telegramID,
		ExpiresAt:  time.Now().Add(connectCodeExpiration),
	}

	codeData, err := json.Marshal(connectCode)
	if err != nil {
		return "", fmt.Errorf("%s: marshal code: %w", op, err)
	}

	codeKey := fmt.Sprintf("%s%s", codeKeyPrefix, code)
	err = s.kvStore.Set(ctx, codeKey, string(codeData), connectCodeExpiration)
	if err != nil {
		return "", fmt.Errorf("%s: store code: %w", op, err)
	}

	// Also store user -> code mapping
	userCodeData, err := json.Marshal(struct {
		Code string `json:"code"`
	}{Code: code})
	if err != nil {
		return "", fmt.Errorf("%s: marshal user code: %w", op, err)
	}

	err = s.kvStore.Set(ctx, userKey, string(userCodeData), connectCodeExpiration)
	if err != nil {
		return "", fmt.Errorf("%s: store user code mapping: %w", op, err)
	}

	s.logger.InfoContext(ctx, "Successfully generated and stored connect code",
		slog.Int64("telegram_id", telegramID))

	return code, nil
}

func (s *ConnectCodeStore) ValidateAndConsume(ctx context.Context, code string) (int64, bool) {
	const op = "telegram.ConnectCodeStore.ValidateAndConsume"

	s.logger.InfoContext(ctx, "Validating and consuming connect code",
		slog.String("operation", op))

	// Retrieve and validate code data
	codeKey := fmt.Sprintf("%s%s", codeKeyPrefix, code)
	codeData, err := s.kvStore.Get(ctx, codeKey)
	if err != nil || codeData == "" {
		s.logger.WarnContext(ctx, "Code not found",
			slog.String("operation", op))
		return 0, false
	}

	var connectCode ConnectCode
	if unmarshalErr := json.Unmarshal([]byte(codeData), &connectCode); unmarshalErr != nil {
		s.logger.ErrorContext(ctx, "Failed to unmarshal connect code",
			slog.String("operation", op),
			logging.WithError(unmarshalErr))
		return 0, false
	}

	// Check if code has expired
	if time.Now().After(connectCode.ExpiresAt) {
		s.logger.WarnContext(ctx, "Connect code has expired",
			slog.String("operation", op),
			slog.Int64("telegram_id", connectCode.TelegramID))
		if cleanupErr := s.cleanupCode(ctx, code, connectCode.TelegramID); cleanupErr != nil {
			s.logger.WarnContext(ctx, "Failed to delete expired connect code",
				slog.String("operation", op),
				logging.WithError(cleanupErr))
		}
		return 0, false
	}

	s.logger.InfoContext(ctx, "Connect code is valid, consuming it",
		slog.String("operation", op),
		slog.Int64("telegram_id", connectCode.TelegramID))

	// A code is single-use: one that cannot be deleted is not accepted.
	if cleanupErr := s.cleanupCode(ctx, code, connectCode.TelegramID); cleanupErr != nil {
		s.logger.ErrorContext(ctx, "Failed to consume connect code",
			slog.String("operation", op),
			logging.WithError(cleanupErr))
		return 0, false
	}

	s.logger.InfoContext(ctx, "Successfully validated and consumed connect code",
		slog.String("operation", op),
		slog.Int64("telegram_id", connectCode.TelegramID))

	return connectCode.TelegramID, true
}

// cleanupCode removes the code and its user mapping. Only the code itself
// must go: the mapping just points at it.
func (s *ConnectCodeStore) cleanupCode(ctx context.Context, code string, telegramID int64) error {
	codeKey := fmt.Sprintf("%s%s", codeKeyPrefix, code)
	userKey := fmt.Sprintf("%s%d", userKeyPrefix, telegramID)

	if err := s.kvStore.Delete(ctx, codeKey); err != nil {
		return fmt.Errorf("delete connect code: %w", err)
	}
	if err := s.kvStore.Delete(ctx, userKey); err != nil {
		s.logger.WarnContext(ctx, "Failed to delete connect code user mapping",
			slog.Int64("telegram_id", telegramID),
			logging.WithError(err))
	}
	return nil
}

func (s *ConnectCodeStore) generateSixDigitCode() (string, error) {
	const op = "telegram.ConnectCodeStore.generateSixDigitCode"
	// Generate a random 6-digit number
	maxValue := big.NewInt(maxSixDigitCode - minSixDigitCode + 1) // 999999 - 100000 + 1
	n, err := rand.Int(rand.Reader, maxValue)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	code := n.Int64() + minSixDigitCode // Add 100000 to ensure it's at least 6 digits
	return fmt.Sprintf("%06d", code), nil
}
