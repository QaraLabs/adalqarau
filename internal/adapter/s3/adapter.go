package adapter

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"

	"github.com/DACA-Project/daca-api/config"
	"github.com/aws/aws-sdk-go-v2/aws"
	aws_config "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/rs/zerolog/log"
)

type Adapter struct {
	client    *s3.Client
	publicURL string
}

func NewAdapter(client *s3.Client, publicURL string) *Adapter {
	return &Adapter{
		client:    client,
		publicURL: publicURL,
	}
}

func NewMinioClient(ctx context.Context, cfg *config.Minio) (*s3.Client, error) {
	awsCfg, err := aws_config.LoadDefaultConfig(
		ctx,
		aws_config.WithRegion("us-east-1"),
		aws_config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load aws config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true                     // MinIO typically requires path-style addressing
		o.BaseEndpoint = aws.String(cfg.Endpoint) // Set custom endpoint for MinIO
	})

	log.Info().Str("endpoint", cfg.Endpoint).Msg("S3 client for Minio created")

	_, err = client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(cfg.Bucket),
	})
	if err != nil {
		// Check if the error indicates the bucket doesn't exist.
		// This part is AWS SDK v2 specific and might need adjustment based on exact error types.
		// For simplicity, we'll try to create it. A more robust check would be to inspect the error.
		log.Warn().
			Err(err).
			Str("bucket", cfg.Bucket).
			Msg("Failed to head bucket, attempting to create")
		_, createErr := client.CreateBucket(ctx, &s3.CreateBucketInput{
			Bucket: aws.String(cfg.Bucket),
		})
		if createErr != nil {
			return nil, fmt.Errorf("failed to create bucket %s: %w", cfg.Bucket, createErr)
		}
		log.Info().Str("bucket", cfg.Bucket).Msg("Bucket created successfully")
	} else {
		log.Info().Str("bucket", cfg.Bucket).Msg("Bucket already exists")
	}

	return client, nil
}

func (a *Adapter) UploadFile(
	ctx context.Context,
	bucket, key string,
	data []byte,
	contentType string,
) (string, error) {
	r := bytes.NewReader(data)
	_, err := a.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        r,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}
	return key, nil
}

func (a *Adapter) GetFile(ctx context.Context, bucket, key string) ([]byte, error) {
	output, err := a.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get file: %w", err)
	}
	defer output.Body.Close()

	content, err := io.ReadAll(output.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read file content: %w", err)
	}
	return content, nil
}

func (a *Adapter) DeleteFile(ctx context.Context, bucket, key string) error {
	_, err := a.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

func (a *Adapter) GetPermanentFileURL(bucket, key string) (string, error) {
	// For MinIO with path-style access and a known public URL structure.
	// This might need adjustment if your MinIO public access is configured differently.
	// The AWS SDK S3 presigner is more for generating temporary signed URLs.
	// If MinIO is fronted by a CDN or reverse proxy, that URL should be used.
	if a.publicURL == "" {
		return "", errors.New("public URL for S3 adapter is not configured")
	}
	// Ensure no double slashes and include bucket in path
	base, _ := url.Parse(a.publicURL)
	path, _ := url.Parse(bucket + "/" + key)
	return base.ResolveReference(path).String(), nil
}
