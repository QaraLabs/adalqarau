package telegram

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/DACA-Project/daca-api/internal/adapter/vault"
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
	// Remove existing code for this user
	userKey := fmt.Sprintf("telegram_user_%d", telegramID)
	if existingCodeData, err := s.vaultClient.Get(ctx, userKey); err == nil {
		if codeMap, ok := existingCodeData.(map[string]interface{}); ok {
			if existingCode, exists := codeMap["code"].(string); exists {
				// Delete the old code
				_ = s.vaultClient.Delete(ctx, fmt.Sprintf("telegram_code_%s", existingCode))
			}
		}
	}

	// Generate new 6-digit code
	code, err := s.generateSixDigitCode()
	if err != nil {
		return "", err
	}

	// Ensure code is unique
	for {
		codeKey := fmt.Sprintf("telegram_code_%s", code)
		if _, getErr := s.vaultClient.Get(ctx, codeKey); errors.Is(getErr, vault.ErrKeyNotFound) {
			break
		}
		code, err = s.generateSixDigitCode()
		if err != nil {
			return "", err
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
		return "", fmt.Errorf("failed to store code: %w", err)
	}

	// Also store user -> code mapping
	userCodeData := map[string]interface{}{
		"code": code,
	}
	err = s.vaultClient.StoreWithTTL(ctx, userKey, userCodeData, connectCodeExpiration)
	if err != nil {
		return "", fmt.Errorf("failed to store user code mapping: %w", err)
	}

	return code, nil
}

func (s *ConnectCodeStore) ValidateAndConsume(ctx context.Context, code string) (int64, bool) {
	codeKey := fmt.Sprintf("telegram_code_%s", code)

	data, err := s.vaultClient.Get(ctx, codeKey)
	if err != nil {
		return 0, false
	}

	// Parse the stored ConnectCode
	codeMap, ok := data.(map[string]interface{})
	if !ok {
		return 0, false
	}

	telegramIDFloat, ok := codeMap["telegram_id"].(float64)
	if !ok {
		return 0, false
	}
	telegramID := int64(telegramIDFloat)

	expiresAtStr, ok := codeMap["expires_at"].(string)
	if !ok {
		return 0, false
	}

	expiresAt, err := time.Parse(time.RFC3339, expiresAtStr)
	if err != nil {
		return 0, false
	}

	if time.Now().After(expiresAt) {
		// Code expired, remove it
		_ = s.vaultClient.Delete(ctx, codeKey)
		_ = s.vaultClient.Delete(ctx, fmt.Sprintf("telegram_user_%d", telegramID))
		return 0, false
	}

	// Code is valid, consume it
	_ = s.vaultClient.Delete(ctx, codeKey)
	_ = s.vaultClient.Delete(ctx, fmt.Sprintf("telegram_user_%d", telegramID))

	return telegramID, true
}

func (s *ConnectCodeStore) generateSixDigitCode() (string, error) {
	// Generate a random 6-digit number
	maxValue := big.NewInt(maxSixDigitCode - minSixDigitCode + 1) // 999999 - 100000 + 1
	n, err := rand.Int(rand.Reader, maxValue)
	if err != nil {
		return "", err
	}

	code := n.Int64() + minSixDigitCode // Add 100000 to ensure it's at least 6 digits
	return fmt.Sprintf("%06d", code), nil
}
