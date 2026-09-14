package postgreskv

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Client struct {
	queries Queries
}

func NewClient(queries Queries) *Client {
	return &Client{queries: queries}
}

func (c *Client) Set(
	ctx context.Context,
	key string,
	value any,
	expiration time.Duration,
) error {
	const op = "postgres_kv.Client.Set"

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

	if err := c.queries.DeleteKV(ctx, key); err != nil {
		return fmt.Errorf("%s: delete key %s: %w", op, key, err)
	}

	return nil
}

func (c *Client) DeletePattern(ctx context.Context, pattern string) error {
	const op = "postgres_kv.Client.DeletePattern"

	sqlPattern := strings.ReplaceAll(pattern, "*", "%")
	if err := c.queries.DeleteKVPattern(ctx, sqlPattern); err != nil {
		return fmt.Errorf("%s: delete keys by pattern %s: %w", op, pattern, err)
	}

	return nil
}

func (c *Client) HealthCheck(ctx context.Context) error {
	const op = "postgres_kv.Client.HealthCheck"

	if _, err := c.queries.CheckKVHealth(ctx); err != nil {
		return fmt.Errorf("%s: postgres kv health check failed: %w", op, err)
	}

	return nil
}
