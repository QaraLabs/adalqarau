package telegram

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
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
	kvStore KeyValueStore
}

// NewConnectCodeStore creates a new instance of ConnectCodeStore with the provided key-value store.
func NewConnectCodeStore(kvStore KeyValueStore) *ConnectCodeStore {
	return &ConnectCodeStore{
		kvStore: kvStore,
	}
}

func (s *ConnectCodeStore) GenerateCode(ctx context.Context, telegramID int64) (string, error) {
	const op = "ConnectCodeStore.GenerateCode"

	logger.Info(ctx, "Generating connect code for Telegram user",
		logger.WithInt64("telegram_id", telegramID))

	// Remove existing code for this user
	userKey := fmt.Sprintf("%s%d", userKeyPrefix, telegramID)
	if existingData, err := s.kvStore.Get(ctx, userKey); err == nil && existingData != "" {
		var userData struct {
			Code string `json:"code"`
		}
		if jsonErr := json.Unmarshal([]byte(existingData), &userData); jsonErr == nil &&
			userData.Code != "" {
			logger.Debug(ctx, "Removing existing code for user",
				logger.WithInt64("telegram_id", telegramID),
				logger.WithString("existing_code", userData.Code))
			// Delete the old code
			_ = s.kvStore.Delete(ctx, fmt.Sprintf("%s%s", codeKeyPrefix, userData.Code))
		}
	}

	// Generate new 6-digit code
	code, err := s.generateSixDigitCode()
	if err != nil {
		logger.Error(ctx, "Failed to generate six digit code",
			logger.WithError(err),
			logger.WithInt64("telegram_id", telegramID))
		return "", fmt.Errorf("%s: %w", op, err)
	}

	logger.Debug(ctx, "Generated six digit code",
		logger.WithInt64("telegram_id", telegramID),
		logger.WithString("code", code))

	// Ensure code is unique
	for {
		codeKey := fmt.Sprintf("%s%s", codeKeyPrefix, code)
		if existingData, getErr := s.kvStore.Get(ctx, codeKey); getErr != nil ||
			existingData == "" {
			break
		}
		logger.Debug(ctx, "Code already exists, generating new one",
			logger.WithString("code", code))
		code, err = s.generateSixDigitCode()
		if err != nil {
			logger.Error(ctx, "Failed to regenerate six digit code",
				logger.WithError(err))
			return "", fmt.Errorf("%s: %w", op, err)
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
		logger.Error(ctx, "Failed to marshal connect code",
			logger.WithError(err))
		return "", fmt.Errorf("%s: failed to marshal code: %w", op, err)
	}

	codeKey := fmt.Sprintf("%s%s", codeKeyPrefix, code)
	err = s.kvStore.Set(ctx, codeKey, string(codeData), connectCodeExpiration)
	if err != nil {
		logger.Error(ctx, "Failed to store code",
			logger.WithError(err),
			logger.WithString("code", code),
			logger.WithInt64("telegram_id", telegramID))
		return "", fmt.Errorf("%s: failed to store code: %w", op, err)
	}

	// Also store user -> code mapping
	userCodeData, err := json.Marshal(struct {
		Code string `json:"code"`
	}{Code: code})
	if err != nil {
		logger.Error(ctx, "Failed to marshal user code data",
			logger.WithError(err))
		return "", fmt.Errorf("%s: failed to marshal user code: %w", op, err)
	}

	err = s.kvStore.Set(ctx, userKey, string(userCodeData), connectCodeExpiration)
	if err != nil {
		logger.Error(ctx, "Failed to store user code mapping",
			logger.WithError(err),
			logger.WithString("user_key", userKey),
			logger.WithString("code", code))
		return "", fmt.Errorf("%s: failed to store user code mapping: %w", op, err)
	}

	logger.Info(ctx, "Successfully generated and stored connect code",
		logger.WithInt64("telegram_id", telegramID),
		logger.WithString("code", code))

	return code, nil
}

func (s *ConnectCodeStore) ValidateAndConsume(ctx context.Context, code string) (int64, bool) {
	logger.Info(ctx, "Validating and consuming connect code",
		logger.WithString("code", code))

	// Retrieve and validate code data
	codeKey := fmt.Sprintf("%s%s", codeKeyPrefix, code)
	codeData, err := s.kvStore.Get(ctx, codeKey)
	if err != nil || codeData == "" {
		logger.Warn(ctx, "Code not found",
			logger.WithString("code", code))
		return 0, false
	}

	var connectCode ConnectCode
	if unmarshalErr := json.Unmarshal([]byte(codeData), &connectCode); unmarshalErr != nil {
		logger.Error(ctx, "Failed to unmarshal connect code",
			logger.WithError(unmarshalErr),
			logger.WithString("code", code))
		return 0, false
	}

	// Check if code has expired
	if time.Now().After(connectCode.ExpiresAt) {
		logger.Warn(ctx, "Connect code has expired",
			logger.WithString("code", code),
			logger.WithInt64("telegram_id", connectCode.TelegramID))
		s.cleanupCode(ctx, code, connectCode.TelegramID)
		return 0, false
	}

	logger.Info(ctx, "Connect code is valid, consuming it",
		logger.WithString("code", code),
		logger.WithInt64("telegram_id", connectCode.TelegramID))

	// Code is valid, consume it
	s.cleanupCode(ctx, code, connectCode.TelegramID)

	logger.Info(ctx, "Successfully validated and consumed connect code",
		logger.WithString("code", code),
		logger.WithInt64("telegram_id", connectCode.TelegramID))

	return connectCode.TelegramID, true
}

// cleanupCode removes the code and user mapping.
func (s *ConnectCodeStore) cleanupCode(ctx context.Context, code string, telegramID int64) {
	codeKey := fmt.Sprintf("%s%s", codeKeyPrefix, code)
	userKey := fmt.Sprintf("%s%d", userKeyPrefix, telegramID)

	_ = s.kvStore.Delete(ctx, codeKey)
	_ = s.kvStore.Delete(ctx, userKey)
}

func (s *ConnectCodeStore) generateSixDigitCode() (string, error) {
	const op = "ConnectCodeStore.generateSixDigitCode"
	// Generate a random 6-digit number
	maxValue := big.NewInt(maxSixDigitCode - minSixDigitCode + 1) // 999999 - 100000 + 1
	n, err := rand.Int(rand.Reader, maxValue)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	code := n.Int64() + minSixDigitCode // Add 100000 to ensure it's at least 6 digits
	return fmt.Sprintf("%06d", code), nil
}
