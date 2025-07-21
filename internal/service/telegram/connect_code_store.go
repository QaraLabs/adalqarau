package telegram

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"time"

	"github.com/DACA-Project/daca-api/internal/adapter/vault"
	"github.com/rs/zerolog/log"
)

const (
	sixDigitCodeLength    = 6
	minSixDigitCode       = 100000 // Minimum value for a 6-digit code
	maxSixDigitCode       = 999999 // Maximum value for a 6-digit code
	connectCodeExpiration = 5 * time.Minute
)

type ConnectCode struct {
	Code       string
	TelegramID int64
	ExpiresAt  time.Time
}

type ConnectCodeStore struct {
	vaultClient *vault.Client
}

func NewConnectCodeStore(vaultClient *vault.Client) *ConnectCodeStore {
	return &ConnectCodeStore{
		vaultClient: vaultClient,
	}
}

func (s *ConnectCodeStore) GenerateCode(ctx context.Context, telegramID int64) (string, error) {
	const op = "ConnectCodeStore.GenerateCode"

	log.Info().
		Int64("telegram_id", telegramID).
		Msg("Generating connect code for Telegram user")

	// Remove existing code for this user
	userKey := fmt.Sprintf("telegram_user_%d", telegramID)
	if existingCodeData, err := s.vaultClient.Get(ctx, userKey); err == nil {
		if codeMap, ok := existingCodeData.(map[string]interface{}); ok {
			if existingCode, exists := codeMap["code"].(string); exists {
				log.Debug().
					Int64("telegram_id", telegramID).
					Str("existing_code", existingCode).
					Msg("Removing existing code for user")
				// Delete the old code
				_ = s.vaultClient.Delete(ctx, fmt.Sprintf("telegram_code_%s", existingCode))
			}
		}
	}

	// Generate new 6-digit code
	code, err := s.generateSixDigitCode()
	if err != nil {
		log.Error().
			Err(err).
			Int64("telegram_id", telegramID).
			Msg("Failed to generate six digit code")
		return "", fmt.Errorf("%s: %w", op, err)
	}

	log.Debug().
		Int64("telegram_id", telegramID).
		Str("code", code).
		Msg("Generated six digit code")

	// Ensure code is unique
	for {
		codeKey := fmt.Sprintf("telegram_code_%s", code)
		if _, getErr := s.vaultClient.Get(ctx, codeKey); errors.Is(getErr, vault.ErrKeyNotFound) {
			break
		}
		log.Debug().
			Str("code", code).
			Msg("Code already exists, generating new one")
		code, err = s.generateSixDigitCode()
		if err != nil {
			log.Error().
				Err(err).
				Msg("Failed to regenerate six digit code")
			return "", fmt.Errorf("%s: %w", op, err)
		}
	}

	// Store the code with TTL
	connectCode := ConnectCode{
		Code:       code,
		TelegramID: telegramID,
		ExpiresAt:  time.Now().Add(connectCodeExpiration),
	}

	codeKey := fmt.Sprintf("telegram_code_%s", code)
	err = s.vaultClient.StoreWithTTL(ctx, codeKey, connectCode, connectCodeExpiration)
	if err != nil {
		log.Error().
			Err(err).
			Str("code", code).
			Int64("telegram_id", telegramID).
			Msg("Failed to store code in Vault")
		return "", fmt.Errorf("%s: failed to store code: %w", op, err)
	}

	// Also store user -> code mapping
	userCodeData := map[string]interface{}{
		"code": code,
	}
	err = s.vaultClient.StoreWithTTL(ctx, userKey, userCodeData, connectCodeExpiration)
	if err != nil {
		log.Error().
			Err(err).
			Str("user_key", userKey).
			Str("code", code).
			Msg("Failed to store user code mapping in Vault")
		return "", fmt.Errorf("%s: failed to store user code mapping: %w", op, err)
	}

	log.Info().
		Int64("telegram_id", telegramID).
		Str("code", code).
		Dur("ttl", connectCodeExpiration).
		Msg("Successfully generated and stored connect code")

	return code, nil
}

func (s *ConnectCodeStore) ValidateAndConsume(ctx context.Context, code string) (int64, bool) {
	log.Info().
		Str("code", code).
		Msg("Validating and consuming connect code")

	// Retrieve and validate code data from Vault
	codeMap, err := s.retrieveCodeData(ctx, code)
	if err != nil {
		return 0, false
	}

	// Parse the ConnectCode from the retrieved data
	telegramID, expiresAt, err := s.parseConnectCode(code, codeMap)
	if err != nil {
		return 0, false
	}

	// Check if code has expired
	if time.Now().After(expiresAt) {
		log.Warn().
			Str("code", code).
			Int64("telegram_id", telegramID).
			Time("expires_at", expiresAt).
			Msg("Connect code has expired")
		s.cleanupCode(ctx, code, telegramID)
		return 0, false
	}

	log.Info().
		Str("code", code).
		Int64("telegram_id", telegramID).
		Msg("Connect code is valid, consuming it")

	// Code is valid, consume it
	s.cleanupCode(ctx, code, telegramID)

	log.Info().
		Str("code", code).
		Int64("telegram_id", telegramID).
		Msg("Successfully validated and consumed connect code")

	return telegramID, true
}

// retrieveCodeData retrieves and validates the basic structure of code data from Vault.
func (s *ConnectCodeStore) retrieveCodeData(
	ctx context.Context,
	code string,
) (map[string]interface{}, error) {
	const op = "ConnectCodeStore.retrieveCodeData"
	codeKey := fmt.Sprintf("telegram_code_%s", code)

	data, err := s.vaultClient.Get(ctx, codeKey)
	if err != nil {
		log.Error().
			Err(err).
			Str("code", code).
			Str("code_key", codeKey).
			Msg("Failed to get code from Vault")
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	codeMap, ok := data.(map[string]interface{})
	if !ok {
		log.Error().
			Str("code", code).
			Msg("Invalid data format in Vault for connect code")
		return nil, fmt.Errorf("%s: invalid data format", op)
	}

	return codeMap, nil
}

// parseConnectCode parses and validates the ConnectCode from the retrieved data.
func (s *ConnectCodeStore) parseConnectCode(
	code string,
	codeMap map[string]interface{},
) (int64, time.Time, error) {
	const op = "ConnectCodeStore.parseConnectCode"
	// Parse telegram ID
	telegramIDInterface, ok := codeMap["TelegramID"]
	if !ok {
		log.Error().
			Str("code", code).
			Msg("Missing telegram_id in connect code")
		return 0, time.Time{}, fmt.Errorf("%s: missing telegram_id", op)
	}

	var telegramIDString string
	switch v := telegramIDInterface.(type) {
	case json.Number:
		telegramIDString = string(v)
	default:
		log.Error().
			Str("code", code).
			Interface("telegram_id_type", v).
			Msg("Unexpected telegram_id type in connect code")
		return 0, time.Time{}, fmt.Errorf("%s: invalid telegram_id type", op)
	}

	telegramID, err := strconv.ParseInt(telegramIDString, 10, 64)
	if err != nil {
		log.Error().
			Err(err).
			Str("code", code).
			Str("telegram_id", telegramIDString).
			Msg("Failed to parse telegram_id from connect code")
		return 0, time.Time{}, fmt.Errorf("%s: %w", op, err)
	}

	// Parse expiration time
	expiresAtStr, ok := codeMap["ExpiresAt"].(string)
	if !ok {
		log.Error().
			Str("code", code).
			Msg("Invalid expires_at format in connect code")
		return 0, time.Time{}, fmt.Errorf("%s: invalid expires_at format", op)
	}

	expiresAt, err := time.Parse(time.RFC3339, expiresAtStr)
	if err != nil {
		log.Error().
			Err(err).
			Str("code", code).
			Str("expires_at", expiresAtStr).
			Msg("Failed to parse expires_at from connect code")
		return 0, time.Time{}, fmt.Errorf("%s: %w", op, err)
	}

	return telegramID, expiresAt, nil
}

// cleanupCode removes the code and user mapping from Vault.
func (s *ConnectCodeStore) cleanupCode(ctx context.Context, code string, telegramID int64) {
	codeKey := fmt.Sprintf("telegram_code_%s", code)
	userKey := fmt.Sprintf("telegram_user_%d", telegramID)

	_ = s.vaultClient.Delete(ctx, codeKey)
	_ = s.vaultClient.Delete(ctx, userKey)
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
