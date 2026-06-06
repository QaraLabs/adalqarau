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
	const op = "token_blacklist.Service.BlacklistToken"

	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return nil
	}

	if err := s.cleanupExpired(ctx); err != nil {
		return fmt.Errorf("%s: cleanup expired tokens: %w", op, err)
	}

	if err := s.queries.UpsertBlacklistedToken(ctx, db.UpsertBlacklistedTokenParams{
		TokenHash: hashToken(token),
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt.UTC(), Valid: true},
	}); err != nil {
		return fmt.Errorf("%s: upsert blacklisted token: %w", op, err)
	}

	return nil
}

// IsBlacklisted checks if a token is blacklisted.
func (s *Service) IsBlacklisted(ctx context.Context, token string) (bool, error) {
	const op = "token_blacklist.Service.IsBlacklisted"

	exists, err := s.queries.IsTokenBlacklisted(ctx, hashToken(token))
	if err != nil {
		return false, fmt.Errorf("%s: check token blacklist status: %w", op, err)
	}

	return exists, nil
}

// InvalidateUserTokens invalidates all tokens for a specific user.
// This is used when a user changes their password or deletes their account.
func (s *Service) InvalidateUserTokens(ctx context.Context, userID int64, ttl time.Duration) error {
	const op = "token_blacklist.Service.InvalidateUserTokens"

	if ttl <= 0 {
		return nil
	}

	invalidationTime := time.Now().UTC()
	expiresAt := invalidationTime.Add(ttl)

	if err := s.cleanupExpired(ctx); err != nil {
		return fmt.Errorf("%s: cleanup expired tokens: %w", op, err)
	}

	if err := s.queries.UpsertUserTokenInvalidation(ctx, db.UpsertUserTokenInvalidationParams{
		UserID:        userID,
		InvalidatedAt: pgtype.Timestamptz{Time: invalidationTime, Valid: true},
		ExpiresAt:     pgtype.Timestamptz{Time: expiresAt, Valid: true},
	}); err != nil {
		return fmt.Errorf("%s: store token invalidation marker: %w", op, err)
	}

	if err := s.queries.RevokeUserRefreshTokens(ctx, userID); err != nil {
		return fmt.Errorf("%s: revoke user refresh tokens: %w", op, err)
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
	const op = "token_blacklist.Service.IsUserTokenValid"

	invalidatedAt, err := s.queries.GetUserTokenInvalidatedAt(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return true, nil
		}
		return false, fmt.Errorf("%s: check user token validity: %w", op, err)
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
	const op = "token_blacklist.Service.StoreRefreshToken"

	if time.Until(expiresAt) <= 0 {
		return nil
	}

	if err := s.cleanupExpired(ctx); err != nil {
		return fmt.Errorf("%s: cleanup expired tokens: %w", op, err)
	}

	if err := s.queries.UpsertRefreshSession(ctx, db.UpsertRefreshSessionParams{
		TokenHash:  hashToken(refreshToken),
		UserID:     userID,
		RememberMe: rememberMe,
		ExpiresAt:  pgtype.Timestamptz{Time: expiresAt.UTC(), Valid: true},
	}); err != nil {
		return fmt.Errorf("%s: persist refresh token: %w", op, err)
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
	const op = "token_blacklist.Service.RotateRefreshToken"

	if err := s.cleanupExpired(ctx); err != nil {
		return fmt.Errorf("%s: cleanup expired tokens: %w", op, err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: begin refresh token rotation transaction: %w", op, err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil &&
			!errors.Is(rollbackErr, pgx.ErrTxClosed) {
			logger.Error(
				ctx,
				"Failed to rollback refresh token transaction",
				logger.WithError(rollbackErr),
				logger.WithOperation(op),
			)
		}
	}()

	oldTokenHash := hashToken(oldRefreshToken)
	queries := s.queries.WithTx(tx)

	_, err = queries.LockRefreshSession(
		ctx,
		db.LockRefreshSessionParams{TokenHash: oldTokenHash, UserID: userID},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%s: refresh token session not found", op)
		}
		return fmt.Errorf("%s: lock refresh token session: %w", op, err)
	}

	if err = queries.RevokeRefreshSession(ctx, oldTokenHash); err != nil {
		return fmt.Errorf("%s: revoke old refresh token: %w", op, err)
	}

	if err = queries.InsertRefreshSession(ctx, db.InsertRefreshSessionParams{
		TokenHash:  hashToken(newRefreshToken),
		UserID:     userID,
		RememberMe: rememberMe,
		ExpiresAt:  pgtype.Timestamptz{Time: newExpiresAt.UTC(), Valid: true},
	}); err != nil {
		return fmt.Errorf("%s: store new refresh token: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit refresh token rotation: %w", op, err)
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
