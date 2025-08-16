package vault

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/hashicorp/vault/api"
)

const (
	loggerTokenLength = 10
)

var ErrKeyNotFound = errors.New("key not found")

type Client struct {
	client *api.Client
}

func NewClient(ctx context.Context, address, token string) (*Client, error) {
	logger.Info(ctx, "Creating Vault client",
		logger.WithString("address", address),
		logger.WithString("token", token[:min(len(token), loggerTokenLength)]+"..."))

	config := &api.Config{
		Address: address,
	}

	client, err := api.NewClient(config)
	if err != nil {
		logger.Error(ctx, "Failed to create vault client", logger.WithError(err))
		return nil, fmt.Errorf("failed to create vault client: %w", err)
	}

	client.SetToken(token)

	logger.Info(ctx, "Vault client created successfully")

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
	logger.Debug(ctx, "Storing key in Vault",
		logger.WithString("key", key),
		logger.WithString("ttl", ttl.String()))

	secret := map[string]interface{}{
		"data": value,
	}

	// Use KV v2 secrets engine
	path := fmt.Sprintf("secret/data/%s", key)
	_, err := c.client.Logical().WriteWithContext(ctx, path, secret)
	if err != nil {
		logger.Error(ctx, "Failed to store key in Vault",
			logger.WithError(err),
			logger.WithString("key", key),
			logger.WithString("path", path))
		return fmt.Errorf("failed to store key %s: %w", key, err)
	}

	// Set TTL using metadata
	metadataPath := fmt.Sprintf("secret/metadata/%s", key)
	metadata := map[string]interface{}{
		"delete_version_after": ttl.String(),
	}
	_, err = c.client.Logical().WriteWithContext(ctx, metadataPath, metadata)
	if err != nil {
		logger.Error(ctx, "Failed to set TTL for key in Vault",
			logger.WithError(err),
			logger.WithString("key", key),
			logger.WithString("metadata_path", metadataPath))
		return fmt.Errorf("failed to set TTL for key %s: %w", key, err)
	}

	logger.Debug(ctx, "Successfully stored key in Vault",
		logger.WithString("key", key))

	return nil
}

func (c *Client) Get(ctx context.Context, key string) (interface{}, error) {
	path := fmt.Sprintf("secret/data/%s", key)

	logger.Debug(ctx, "Reading key from Vault",
		logger.WithString("key", key),
		logger.WithString("path", path))

	secret, err := c.client.Logical().ReadWithContext(ctx, path)
	if err != nil {
		logger.Error(ctx, "Failed to read key from Vault",
			logger.WithError(err),
			logger.WithString("key", key),
			logger.WithString("path", path))
		return nil, fmt.Errorf("failed to read key %s: %w", key, err)
	}

	if secret == nil {
		logger.Debug(ctx, "Key not found in Vault",
			logger.WithString("key", key))
		return nil, ErrKeyNotFound
	}

	data, ok := secret.Data["data"]
	if !ok {
		logger.Debug(ctx, "No data field found in Vault secret",
			logger.WithString("key", key))
		return nil, ErrKeyNotFound
	}

	logger.Debug(ctx, "Successfully retrieved key from Vault",
		logger.WithString("key", key))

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
