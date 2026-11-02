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
	expiresAt := time.Now().UTC().Add(expiration)
	if err := c.queries.SetKV(ctx, db.SetKVParams{
		KvKey:     key,
		KvValue:   fmt.Sprint(value),
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	}); err != nil {
		return fmt.Errorf("set key: %w", err)
	}

	return nil
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
	value, err := c.queries.GetKV(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("get key: %w", err)
	}

	return value, nil
}

func (c *Client) Delete(ctx context.Context, key string) error {
	if err := c.queries.DeleteKV(ctx, key); err != nil {
		return fmt.Errorf("delete key: %w", err)
	}

	return nil
}

func (c *Client) DeletePattern(ctx context.Context, pattern string) error {
	sqlPattern := strings.ReplaceAll(pattern, "*", "%")
	if err := c.queries.DeleteKVPattern(ctx, sqlPattern); err != nil {
		return fmt.Errorf("delete keys by pattern: %w", err)
	}

	return nil
}

func (c *Client) HealthCheck(ctx context.Context) error {
	if _, err := c.queries.CheckKVHealth(ctx); err != nil {
		return fmt.Errorf("postgres kv health check failed: %w", err)
	}

	return nil
}
