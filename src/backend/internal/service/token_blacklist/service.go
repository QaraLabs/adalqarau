package token_blacklist

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/adapter/valkey"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

const (
	// Key prefix for blacklisted tokens.
	blacklistKeyPrefix = "token:blacklist:"
	// Key prefix for user token invalidation.
	userTokensKeyPrefix = "user:tokens:"
)

type Service struct {
	valkey *valkey.Client
}

func NewService(valkey *valkey.Client) *Service {
	return &Service{
		valkey: valkey,
	}
}

// BlacklistToken adds a token to the blacklist with an expiration time.
func (s *Service) BlacklistToken(ctx context.Context, token string, expiresAt time.Time) error {
	logger.Debug(ctx, "Blacklisting token",
		logger.WithString("expires_at", expiresAt.Format(time.RFC3339)))

	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		logger.Debug(ctx, "Token already expired, skipping blacklist")
		return nil
	}

	key := blacklistKeyPrefix + token
	if err := s.valkey.Set(ctx, key, "1", ttl); err != nil {
		logger.Error(ctx, "Failed to blacklist token", logger.WithError(err))
		return fmt.Errorf("failed to blacklist token: %w", err)
	}

	logger.Debug(ctx, "Successfully blacklisted token")
	return nil
}

// IsBlacklisted checks if a token is blacklisted.
func (s *Service) IsBlacklisted(ctx context.Context, token string) (bool, error) {
	logger.Debug(ctx, "Checking if token is blacklisted")

	key := blacklistKeyPrefix + token
	exists, err := s.valkey.Exists(ctx, key)
	if err != nil {
		logger.Error(ctx, "Failed to check token blacklist status", logger.WithError(err))
		return false, fmt.Errorf("failed to check token blacklist status: %w", err)
	}

	logger.Debug(ctx, "Token blacklist check complete",
		logger.WithBool("is_blacklisted", exists))

	return exists, nil
}

// InvalidateUserTokens invalidates all tokens for a specific user.
// This is used when a user changes their password or deletes their account.
func (s *Service) InvalidateUserTokens(ctx context.Context, userID int64, ttl time.Duration) error {
	logger.Info(ctx, "Invalidating all tokens for user",
		logger.WithInt64("user_id", userID),
		logger.WithString("ttl", ttl.String()))

	// Store a marker that indicates all tokens issued before this timestamp are invalid
	key := fmt.Sprintf("%s%d", userTokensKeyPrefix, userID)
	timestamp := time.Now().Unix()

	if err := s.valkey.Set(ctx, key, timestamp, ttl); err != nil {
		logger.Error(ctx, "Failed to invalidate user tokens",
			logger.WithError(err),
			logger.WithInt64("user_id", userID))
		return fmt.Errorf("failed to invalidate user tokens: %w", err)
	}

	logger.Info(ctx, "Successfully invalidated all tokens for user",
		logger.WithInt64("user_id", userID))
	return nil
}

// IsUserTokenValid checks if a token is still valid for a user.
// This checks against the user token invalidation timestamp.
func (s *Service) IsUserTokenValid(
	ctx context.Context,
	userID int64,
	issuedAt time.Time,
) (bool, error) {
	logger.Debug(ctx, "Checking if user token is valid",
		logger.WithInt64("user_id", userID),
		logger.WithString("issued_at", issuedAt.Format(time.RFC3339)))

	key := fmt.Sprintf("%s%d", userTokensKeyPrefix, userID)
	val, err := s.valkey.Get(ctx, key)
	if err != nil {
		logger.Error(ctx, "Failed to check user token validity",
			logger.WithError(err),
			logger.WithInt64("user_id", userID))
		return false, fmt.Errorf("failed to check user token validity: %w", err)
	}

	// If no invalidation timestamp exists, token is valid
	if val == "" {
		logger.Debug(ctx, "No invalidation timestamp found, token is valid")
		return true, nil
	}

	// Parse the invalidation timestamp
	var invalidationTimestamp int64
	if _, scanErr := fmt.Sscanf(val, "%d", &invalidationTimestamp); scanErr != nil {
		logger.Error(ctx, "Failed to parse invalidation timestamp",
			logger.WithError(scanErr),
			logger.WithString("value", val))
		return false, fmt.Errorf("failed to parse invalidation timestamp: %w", scanErr)
	}

	// Token is invalid if it was issued before the invalidation timestamp
	isValid := issuedAt.Unix() >= invalidationTimestamp
	logger.Debug(ctx, "User token validity check complete",
		logger.WithBool("is_valid", isValid),
		logger.WithInt64("token_issued_at", issuedAt.Unix()),
		logger.WithInt64("invalidation_timestamp", invalidationTimestamp))

	return isValid, nil
}
