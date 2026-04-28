package postgres_kv

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Client struct {
	queries *db.Queries
}

func NewClient(pool *pgxpool.Pool) *Client {
	return &Client{queries: db.New(pool)}
}

func (c *Client) Set(
	ctx context.Context,
	key string,
	value interface{},
	expiration time.Duration,
) error {
	if c == nil || c.queries == nil {
		return nil
	}

	expiresAt := time.Now().UTC().Add(expiration)
	if err := c.queries.SetKV(ctx, db.SetKVParams{
		KvKey:     key,
		KvValue:   fmt.Sprint(value),
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	}); err != nil {
		return fmt.Errorf("set key %s: %w", key, err)
	}

	return nil
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
	if c == nil || c.queries == nil {
		return "", nil
	}

	value, err := c.queries.GetKV(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("get key %s: %w", key, err)
	}

	return value, nil
}

func (c *Client) Delete(ctx context.Context, key string) error {
	if c == nil || c.queries == nil {
		return nil
	}

	if err := c.queries.DeleteKV(ctx, key); err != nil {
		return fmt.Errorf("delete key %s: %w", key, err)
	}

	return nil
}

func (c *Client) DeletePattern(ctx context.Context, pattern string) error {
	if c == nil || c.queries == nil {
		return nil
	}

	sqlPattern := strings.ReplaceAll(pattern, "*", "%")
	if err := c.queries.DeleteKVPattern(ctx, sqlPattern); err != nil {
		return fmt.Errorf("delete keys by pattern %s: %w", pattern, err)
	}

	return nil
}

func (c *Client) HealthCheck(ctx context.Context) error {
	if c == nil || c.queries == nil {
		return nil
	}

	if _, err := c.queries.CheckKVHealth(ctx); err != nil {
		return fmt.Errorf("postgres kv health check failed: %w", err)
	}

	return nil
}
