package token_blacklist

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, queries: db.New(pool)}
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

	if err := s.queries.UpsertBlacklistedToken(ctx, db.UpsertBlacklistedTokenParams{
		TokenHash: hashToken(token),
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt.UTC(), Valid: true},
	}); err != nil {
		return fmt.Errorf("failed to blacklist token: %w", err)
	}

	return nil
}

// IsBlacklisted checks if a token is blacklisted.
func (s *Service) IsBlacklisted(ctx context.Context, token string) (bool, error) {
	if err := s.cleanupExpired(ctx); err != nil {
		return false, fmt.Errorf("failed to cleanup expired tokens: %w", err)
	}

	exists, err := s.queries.IsTokenBlacklisted(ctx, hashToken(token))
	if err != nil {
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

	if err := s.queries.UpsertUserTokenInvalidation(ctx, db.UpsertUserTokenInvalidationParams{
		UserID:        userID,
		InvalidatedAt: pgtype.Timestamptz{Time: invalidationTime, Valid: true},
		ExpiresAt:     pgtype.Timestamptz{Time: expiresAt, Valid: true},
	}); err != nil {
		return fmt.Errorf("failed to store token invalidation marker: %w", err)
	}

	if err := s.queries.RevokeUserRefreshTokens(ctx, userID); err != nil {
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

	invalidatedAt, err := s.queries.GetUserTokenInvalidatedAt(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return true, nil
		}
		return false, fmt.Errorf("failed to check user token validity: %w", err)
	}

	return !issuedAt.UTC().Before(invalidatedAt.Time.UTC()), nil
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

	if err := s.queries.UpsertRefreshSession(ctx, db.UpsertRefreshSessionParams{
		TokenHash:  hashToken(refreshToken),
		UserID:     userID,
		RememberMe: rememberMe,
		ExpiresAt:  pgtype.Timestamptz{Time: expiresAt.UTC(), Valid: true},
	}); err != nil {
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

	oldTokenHash := hashToken(oldRefreshToken)
	queries := s.queries.WithTx(tx)

	_, err = queries.LockRefreshSession(ctx, db.LockRefreshSessionParams{TokenHash: oldTokenHash, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("refresh token session not found")
		}
		return fmt.Errorf("failed to lock refresh token session: %w", err)
	}

	if err = queries.RevokeRefreshSession(ctx, oldTokenHash); err != nil {
		return fmt.Errorf("failed to revoke old refresh token: %w", err)
	}

	if err = queries.InsertRefreshSession(ctx, db.InsertRefreshSessionParams{
		TokenHash:  hashToken(newRefreshToken),
		UserID:     userID,
		RememberMe: rememberMe,
		ExpiresAt:  pgtype.Timestamptz{Time: newExpiresAt.UTC(), Valid: true},
	}); err != nil {
		return fmt.Errorf("failed to store new refresh token: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit refresh token rotation: %w", err)
	}

	return nil
}

func (s *Service) cleanupExpired(ctx context.Context) error {
	if s == nil || s.queries == nil {
		return nil
	}

	if err := s.queries.CleanupExpiredBlacklistedTokens(ctx); err != nil {
		return err
	}
	if err := s.queries.CleanupExpiredUserTokenInvalidations(ctx); err != nil {
		return err
	}
	if err := s.queries.CleanupExpiredRefreshSessions(ctx); err != nil {
		return err
	}

	return nil
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
