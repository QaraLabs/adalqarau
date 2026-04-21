package token_blacklist

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

type Service struct {
	pool database.DBPool
}

func NewService(pool database.DBPool) *Service {
	return &Service{pool: pool}
}

// BlacklistToken adds a token to the blacklist with an expiration time.
func (s *Service) BlacklistToken(ctx context.Context, token string, expiresAt time.Time) error {
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return nil
	}

	if err := s.cleanupExpired(ctx); err != nil {
		return fmt.Errorf("failed to cleanup expired tokens: %w", err)
	}

	const query = `
		INSERT INTO auth_token_blacklist (token_hash, expires_at)
		VALUES ($1, $2)
		ON CONFLICT (token_hash) DO UPDATE SET expires_at = EXCLUDED.expires_at;
	`

	if _, err := s.pool.Exec(ctx, query, hashToken(token), expiresAt.UTC()); err != nil {
		return fmt.Errorf("failed to blacklist token: %w", err)
	}

	return nil
}

// IsBlacklisted checks if a token is blacklisted.
func (s *Service) IsBlacklisted(ctx context.Context, token string) (bool, error) {
	if err := s.cleanupExpired(ctx); err != nil {
		return false, fmt.Errorf("failed to cleanup expired tokens: %w", err)
	}

	const query = `
		SELECT EXISTS(
			SELECT 1
			FROM auth_token_blacklist
			WHERE token_hash = $1 AND expires_at > NOW()
		);
	`

	var exists bool
	if err := s.pool.QueryRow(ctx, query, hashToken(token)).Scan(&exists); err != nil {
		return false, fmt.Errorf("failed to check token blacklist status: %w", err)
	}

	return exists, nil
}

// InvalidateUserTokens invalidates all tokens for a specific user.
// This is used when a user changes their password or deletes their account.
func (s *Service) InvalidateUserTokens(ctx context.Context, userID int64, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}

	invalidationTime := time.Now().UTC()
	expiresAt := invalidationTime.Add(ttl)

	if err := s.cleanupExpired(ctx); err != nil {
		return fmt.Errorf("failed to cleanup expired tokens: %w", err)
	}

	const invalidateQuery = `
		INSERT INTO auth_user_token_invalidations (user_id, invalidated_at, expires_at, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id) DO UPDATE SET
			invalidated_at = EXCLUDED.invalidated_at,
			expires_at = EXCLUDED.expires_at,
			updated_at = NOW();
	`

	if _, err := s.pool.Exec(ctx, invalidateQuery, userID, invalidationTime, expiresAt); err != nil {
		return fmt.Errorf("failed to store token invalidation marker: %w", err)
	}

	const revokeRefreshTokensQuery = `
		UPDATE auth_refresh_sessions
		SET revoked_at = NOW()
		WHERE user_id = $1 AND revoked_at IS NULL;
	`

	if _, err := s.pool.Exec(ctx, revokeRefreshTokensQuery, userID); err != nil {
		return fmt.Errorf("failed to revoke user refresh tokens: %w", err)
	}

	return nil
}

// IsUserTokenValid checks if a token is still valid for a user.
// This checks against the user token invalidation timestamp.
func (s *Service) IsUserTokenValid(
	ctx context.Context,
	userID int64,
	issuedAt time.Time,
) (bool, error) {
	if err := s.cleanupExpired(ctx); err != nil {
		return false, fmt.Errorf("failed to cleanup expired tokens: %w", err)
	}

	const query = `
		SELECT invalidated_at
		FROM auth_user_token_invalidations
		WHERE user_id = $1 AND expires_at > NOW();
	`

	var invalidatedAt time.Time
	err := s.pool.QueryRow(ctx, query, userID).Scan(&invalidatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return true, nil
		}
		return false, fmt.Errorf("failed to check user token validity: %w", err)
	}

	return !issuedAt.UTC().Before(invalidatedAt.UTC()), nil
}

// StoreRefreshToken persists a refresh token as an active server-managed session.
func (s *Service) StoreRefreshToken(
	ctx context.Context,
	userID int64,
	refreshToken string,
	rememberMe bool,
	expiresAt time.Time,
) error {
	if time.Until(expiresAt) <= 0 {
		return nil
	}

	if err := s.cleanupExpired(ctx); err != nil {
		return fmt.Errorf("failed to cleanup expired tokens: %w", err)
	}

	const query = `
		INSERT INTO auth_refresh_sessions (
			token_hash,
			user_id,
			remember_me,
			expires_at,
			created_at,
			last_used_at
		)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		ON CONFLICT (token_hash) DO UPDATE SET
			user_id = EXCLUDED.user_id,
			remember_me = EXCLUDED.remember_me,
			expires_at = EXCLUDED.expires_at,
			revoked_at = NULL,
			last_used_at = NOW();
	`

	if _, err := s.pool.Exec(ctx, query, hashToken(refreshToken), userID, rememberMe, expiresAt.UTC()); err != nil {
		return fmt.Errorf("failed to persist refresh token: %w", err)
	}

	return nil
}

// RotateRefreshToken invalidates old refresh token and creates new one atomically.
func (s *Service) RotateRefreshToken(
	ctx context.Context,
	userID int64,
	oldRefreshToken string,
	newRefreshToken string,
	rememberMe bool,
	newExpiresAt time.Time,
) error {
	if err := s.cleanupExpired(ctx); err != nil {
		return fmt.Errorf("failed to cleanup expired tokens: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil &&
			!errors.Is(rollbackErr, pgx.ErrTxClosed) {
			logger.Error(
				ctx,
				"Failed to rollback refresh token transaction",
				logger.WithError(rollbackErr),
			)
		}
	}()

	const selectQuery = `
		SELECT 1
		FROM auth_refresh_sessions
		WHERE token_hash = $1
			AND user_id = $2
			AND revoked_at IS NULL
			AND expires_at > NOW()
		FOR UPDATE;
	`

	oldTokenHash := hashToken(oldRefreshToken)
	var marker int

	err = tx.QueryRow(ctx, selectQuery, oldTokenHash, userID).Scan(&marker)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("refresh token session not found")
		}
		return fmt.Errorf("failed to lock refresh token session: %w", err)
	}

	const revokeOldQuery = `
		UPDATE auth_refresh_sessions
		SET revoked_at = NOW(), last_used_at = NOW()
		WHERE token_hash = $1;
	`

	if _, err = tx.Exec(ctx, revokeOldQuery, oldTokenHash); err != nil {
		return fmt.Errorf("failed to revoke old refresh token: %w", err)
	}

	const insertNewQuery = `
		INSERT INTO auth_refresh_sessions (
			token_hash,
			user_id,
			remember_me,
			expires_at,
			created_at,
			last_used_at
		)
		VALUES ($1, $2, $3, $4, NOW(), NOW());
	`

	if _, err = tx.Exec(
		ctx,
		insertNewQuery,
		hashToken(newRefreshToken),
		userID,
		rememberMe,
		newExpiresAt.UTC(),
	); err != nil {
		return fmt.Errorf("failed to store new refresh token: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit refresh token rotation: %w", err)
	}

	return nil
}

func (s *Service) cleanupExpired(ctx context.Context) error {
	if s == nil || s.pool == nil {
		return nil
	}

	const cleanupQuery = `
		DELETE FROM auth_token_blacklist WHERE expires_at <= NOW();
		DELETE FROM auth_user_token_invalidations WHERE expires_at <= NOW();
		DELETE FROM auth_refresh_sessions WHERE expires_at <= NOW();
	`

	if _, err := s.pool.Exec(ctx, cleanupQuery); err != nil {
		return err
	}

	return nil
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
