package vault

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/vault/api"
)

var ErrKeyNotFound = errors.New("key not found")

type Client struct {
	client *api.Client
}

func NewClient(address, token string) (*Client, error) {
	config := &api.Config{
		Address: address,
	}

	client, err := api.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create vault client: %w", err)
	}

	client.SetToken(token)

	return &Client{
		client: client,
	}, nil
}

func (c *Client) StoreWithTTL(
	ctx context.Context,
	key string,
	value interface{},
	ttl time.Duration,
) error {
	secret := map[string]interface{}{
		"data": value,
	}

	// Use KV v2 secrets engine
	path := fmt.Sprintf("secret/data/%s", key)
	_, err := c.client.Logical().WriteWithContext(ctx, path, secret)
	if err != nil {
		return fmt.Errorf("failed to store key %s: %w", key, err)
	}

	// Set TTL using metadata
	metadataPath := fmt.Sprintf("secret/metadata/%s", key)
	metadata := map[string]interface{}{
		"delete_version_after": ttl.String(),
	}
	_, err = c.client.Logical().WriteWithContext(ctx, metadataPath, metadata)
	if err != nil {
		return fmt.Errorf("failed to set TTL for key %s: %w", key, err)
	}

	return nil
}

func (c *Client) Get(ctx context.Context, key string) (interface{}, error) {
	path := fmt.Sprintf("secret/data/%s", key)

	secret, err := c.client.Logical().ReadWithContext(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to read key %s: %w", key, err)
	}

	if secret == nil {
		return nil, ErrKeyNotFound
	}

	data, ok := secret.Data["data"]
	if !ok {
		return nil, ErrKeyNotFound
	}

	return data, nil
}

func (c *Client) Delete(ctx context.Context, key string) error {
	path := fmt.Sprintf("secret/data/%s", key)

	_, err := c.client.Logical().DeleteWithContext(ctx, path)
	if err != nil {
		return fmt.Errorf("failed to delete key %s: %w", key, err)
	}

	return nil
}

func (c *Client) HealthCheck(ctx context.Context) error {
	_, err := c.client.Sys().HealthWithContext(ctx)
	if err != nil {
		return fmt.Errorf("vault health check failed: %w", err)
	}

	return nil
}
