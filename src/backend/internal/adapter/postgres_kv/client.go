package postgres_kv

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/jackc/pgx/v5"
)

// Client provides key-value operations backed by PostgreSQL.
type Client struct {
	pool database.DBPool
}

func NewClient(pool database.DBPool) *Client {
	return &Client{pool: pool}
}

func (c *Client) Set(
	ctx context.Context,
	key string,
	value interface{},
	expiration time.Duration,
) error {
	if c == nil || c.pool == nil {
		return nil
	}

	expiresAt := time.Now().UTC().Add(expiration)
	query := `
		INSERT INTO app_kv_store (kv_key, kv_value, expires_at, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (kv_key) DO UPDATE SET
			kv_value = EXCLUDED.kv_value,
			expires_at = EXCLUDED.expires_at,
			updated_at = NOW()
	`

	if _, err := c.pool.Exec(ctx, query, key, fmt.Sprint(value), expiresAt); err != nil {
		return fmt.Errorf("set key %s: %w", key, err)
	}

	return nil
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
	if c == nil || c.pool == nil {
		return "", nil
	}

	const query = `
		SELECT kv_value
		FROM app_kv_store
		WHERE kv_key = $1 AND expires_at > NOW()
		LIMIT 1
	`

	var value string
	err := c.pool.QueryRow(ctx, query, key).Scan(&value)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("get key %s: %w", key, err)
	}

	return value, nil
}

func (c *Client) Delete(ctx context.Context, key string) error {
	if c == nil || c.pool == nil {
		return nil
	}

	if _, err := c.pool.Exec(ctx, `DELETE FROM app_kv_store WHERE kv_key = $1`, key); err != nil {
		return fmt.Errorf("delete key %s: %w", key, err)
	}

	return nil
}

func (c *Client) DeletePattern(ctx context.Context, pattern string) error {
	if c == nil || c.pool == nil {
		return nil
	}

	sqlPattern := strings.ReplaceAll(pattern, "*", "%")
	if _, err := c.pool.Exec(ctx, `DELETE FROM app_kv_store WHERE kv_key LIKE $1`, sqlPattern); err != nil {
		return fmt.Errorf("delete keys by pattern %s: %w", pattern, err)
	}

	return nil
}

func (c *Client) HealthCheck(ctx context.Context) error {
	if c == nil || c.pool == nil {
		return nil
	}

	var marker int
	if err := c.pool.QueryRow(ctx, `SELECT 1`).Scan(&marker); err != nil {
		return fmt.Errorf("postgres kv health check failed: %w", err)
	}

	return nil
}
