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
	const op = "postgres_kv.Client.Set"

	if c == nil || c.queries == nil {
		return nil
	}

	expiresAt := time.Now().UTC().Add(expiration)
	if err := c.queries.SetKV(ctx, db.SetKVParams{
		KvKey:     key,
		KvValue:   fmt.Sprint(value),
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	}); err != nil {
		return fmt.Errorf("%s: set key %s: %w", op, key, err)
	}

	return nil
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
	const op = "postgres_kv.Client.Get"

	if c == nil || c.queries == nil {
		return "", nil
	}

	value, err := c.queries.GetKV(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("%s: get key %s: %w", op, key, err)
	}

	return value, nil
}

func (c *Client) Delete(ctx context.Context, key string) error {
	const op = "postgres_kv.Client.Delete"

	if c == nil || c.queries == nil {
		return nil
	}

	if err := c.queries.DeleteKV(ctx, key); err != nil {
		return fmt.Errorf("%s: delete key %s: %w", op, key, err)
	}

	return nil
}

func (c *Client) DeletePattern(ctx context.Context, pattern string) error {
	const op = "postgres_kv.Client.DeletePattern"

	if c == nil || c.queries == nil {
		return nil
	}

	sqlPattern := strings.ReplaceAll(pattern, "*", "%")
	if err := c.queries.DeleteKVPattern(ctx, sqlPattern); err != nil {
		return fmt.Errorf("%s: delete keys by pattern %s: %w", op, pattern, err)
	}

	return nil
}

func (c *Client) HealthCheck(ctx context.Context) error {
	const op = "postgres_kv.Client.HealthCheck"

	if c == nil || c.queries == nil {
		return nil
	}

	if _, err := c.queries.CheckKVHealth(ctx); err != nil {
		return fmt.Errorf("%s: postgres kv health check failed: %w", op, err)
	}

	return nil
}
