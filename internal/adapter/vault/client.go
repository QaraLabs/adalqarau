package vault

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/vault/api"
	"github.com/rs/zerolog/log"
)

const (
	loggerTokenLength = 10
)

var ErrKeyNotFound = errors.New("key not found")

type Client struct {
	client *api.Client
}

func NewClient(address, token string) (*Client, error) {
	log.Info().
		Str("address", address).
		Str("token", token[:min(len(token), loggerTokenLength)]+"...").
		Msg("Creating Vault client")

	config := &api.Config{
		Address: address,
	}

	client, err := api.NewClient(config)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create vault client")
		return nil, fmt.Errorf("failed to create vault client: %w", err)
	}

	client.SetToken(token)

	log.Info().Msg("Vault client created successfully")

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
	log.Debug().
		Str("key", key).
		Dur("ttl", ttl).
		Msg("Storing key in Vault")

	secret := map[string]interface{}{
		"data": value,
	}

	// Use KV v2 secrets engine
	path := fmt.Sprintf("secret/data/%s", key)
	_, err := c.client.Logical().WriteWithContext(ctx, path, secret)
	if err != nil {
		log.Error().
			Err(err).
			Str("key", key).
			Str("path", path).
			Msg("Failed to store key in Vault")
		return fmt.Errorf("failed to store key %s: %w", key, err)
	}

	// Set TTL using metadata
	metadataPath := fmt.Sprintf("secret/metadata/%s", key)
	metadata := map[string]interface{}{
		"delete_version_after": ttl.String(),
	}
	_, err = c.client.Logical().WriteWithContext(ctx, metadataPath, metadata)
	if err != nil {
		log.Error().
			Err(err).
			Str("key", key).
			Str("metadata_path", metadataPath).
			Msg("Failed to set TTL for key in Vault")
		return fmt.Errorf("failed to set TTL for key %s: %w", key, err)
	}

	log.Debug().
		Str("key", key).
		Msg("Successfully stored key in Vault")

	return nil
}

func (c *Client) Get(ctx context.Context, key string) (interface{}, error) {
	path := fmt.Sprintf("secret/data/%s", key)

	log.Debug().
		Str("key", key).
		Str("path", path).
		Msg("Reading key from Vault")

	secret, err := c.client.Logical().ReadWithContext(ctx, path)
	if err != nil {
		log.Error().
			Err(err).
			Str("key", key).
			Str("path", path).
			Msg("Failed to read key from Vault")
		return nil, fmt.Errorf("failed to read key %s: %w", key, err)
	}

	if secret == nil {
		log.Debug().
			Str("key", key).
			Msg("Key not found in Vault")
		return nil, ErrKeyNotFound
	}

	data, ok := secret.Data["data"]
	if !ok {
		log.Debug().
			Str("key", key).
			Msg("No data field found in Vault secret")
		return nil, ErrKeyNotFound
	}

	log.Debug().
		Str("key", key).
		Msg("Successfully retrieved key from Vault")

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
