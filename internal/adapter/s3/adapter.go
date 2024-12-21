package adapter

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
)

type Adapter struct {
	client *minio.Client
}

func NewAdapter(client *minio.Client) *Adapter {
	return &Adapter{
		client: client,
	}
}

func (a *Adapter) UploadFile(ctx context.Context, bucket, key string, data []byte, contentType string) (string, error) {
	r := bytes.NewReader(data)
	_, err := a.client.PutObject(ctx, bucket, key, r, int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}
	return key, nil
}

func (a *Adapter) GetFile(ctx context.Context, bucket, key string) ([]byte, error) {
	object, err := a.client.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get file: %w", err)
	}
	defer object.Close()

	content, err := io.ReadAll(object)
	if err != nil {
		return nil, fmt.Errorf("failed to read file content: %w", err)
	}
	return content, nil
}

func (a *Adapter) DeleteFile(ctx context.Context, bucket, key string) error {
	err := a.client.RemoveObject(ctx, bucket, key, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}
