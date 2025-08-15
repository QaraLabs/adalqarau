package adapter

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	timeoutCtx "github.com/DACA-Project/daca-api/internal/tools/context/ctx_timeout"
	"github.com/DACA-Project/daca-api/internal/tools/retry"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/config"
	"github.com/aws/aws-sdk-go-v2/aws"
	aws_config "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

const (
	s3MaxRetries               = 3
	s3BaseDelayMs              = 200
	s3MaxDelaySeconds          = 10
	s3BackoffFactor            = 2.0
	s3CBRecoveryTimeoutSeconds = 30
)

type Adapter struct {
	client    *s3.Client
	publicURL string
	retrier   *retry.Retrier
}

func NewAdapter(client *s3.Client, publicURL string) *Adapter {
	// Configure retrier with circuit breaker for S3 operations
	config := retry.DefaultConfig()
	config.MaxRetries = s3MaxRetries
	config.BaseDelay = s3BaseDelayMs * time.Millisecond
	config.MaxDelay = s3MaxDelaySeconds * time.Second
	config.BackoffFactor = s3BackoffFactor
	config.EnableCircuitBreaker = true
	config.CBRecoveryTimeout = s3CBRecoveryTimeoutSeconds * time.Second

	s3Retrier := retry.New(config)

	return &Adapter{
		client:    client,
		publicURL: publicURL,
		retrier:   s3Retrier,
	}
}

func NewMinioClient(ctx context.Context, cfg *config.Minio) (*s3.Client, error) {
	var awsCfg aws.Config
	err := timeoutCtx.ExecuteWithS3Timeout(ctx, func(ctxWithTimeout context.Context) error {
		var err error
		awsCfg, err = aws_config.LoadDefaultConfig(
			ctxWithTimeout,
			aws_config.WithRegion("us-east-1"),
			aws_config.WithCredentialsProvider(
				credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
			),
		)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to load aws config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true                     // MinIO typically requires path-style addressing
		o.BaseEndpoint = aws.String(cfg.Endpoint) // Set custom endpoint for MinIO
	})

	logger.Info(ctx, "S3 client for MinIO created",
		logger.WithString("endpoint", cfg.Endpoint),
		logger.WithString("bucket", cfg.Bucket),
		logger.WithString("access_key", cfg.AccessKey))

	// Check if bucket exists, create if it doesn't
	err = ensureBucketExists(ctx, client, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("failed to ensure bucket exists: %w", err)
	}

	return client, nil
}

// ensureBucketExists checks if a bucket exists and creates it if it doesn't.
func ensureBucketExists(ctx context.Context, client *s3.Client, bucketName string) error {
	// Validate bucket name
	if bucketName == "" {
		return errors.New("bucket name cannot be empty - check MINIO_BUCKET environment variable")
	}

	logger.Info(ctx, "Checking if bucket exists", logger.WithString("bucket", bucketName))

	// Try to check if bucket exists
	_, err := client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucketName),
	})
	if err != nil {
		// Check if this is a "bucket not found" error
		if isBucketNotFoundError(err) {
			return createBucketIfNotExists(ctx, client, bucketName)
		}

		// Other errors (permission issues, network problems, etc.)
		return fmt.Errorf("failed to check bucket %s: %w", bucketName, err)
	}

	logger.Info(ctx, "Bucket already exists", logger.WithString("bucket", bucketName))
	return nil
}

// createBucketIfNotExists attempts to create a bucket, handling race conditions.
func createBucketIfNotExists(ctx context.Context, client *s3.Client, bucketName string) error {
	logger.Info(ctx, "Bucket does not exist, creating it",
		logger.WithString("bucket", bucketName))

	// Create the bucket
	_, createErr := client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(bucketName),
	})
	if createErr != nil {
		// Check if bucket already exists (race condition)
		if isBucketAlreadyExistsError(createErr) {
			logger.Info(ctx, "Bucket was created by another process",
				logger.WithString("bucket", bucketName))
			return nil
		}
		return fmt.Errorf("failed to create bucket %s: %w", bucketName, createErr)
	}

	logger.Info(ctx, "Bucket created successfully", logger.WithString("bucket", bucketName))
	return nil
}

// isBucketNotFoundError checks if the error indicates the bucket doesn't exist.
func isBucketNotFoundError(err error) bool {
	if err == nil {
		return false
	}

	// Check for AWS SDK v2 error types
	var notFound *types.NotFound
	var noSuchBucket *types.NoSuchBucket

	if errors.As(err, &notFound) || errors.As(err, &noSuchBucket) {
		return true
	}

	// Fallback to string matching for MinIO-specific errors
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "notfound") ||
		strings.Contains(errStr, "nosuchbucket") ||
		strings.Contains(errStr, "bucket does not exist") ||
		strings.Contains(errStr, "404")
}

// isBucketAlreadyExistsError checks if the error indicates the bucket already exists.
func isBucketAlreadyExistsError(err error) bool {
	if err == nil {
		return false
	}

	// Check for AWS SDK v2 error types
	var bucketExists *types.BucketAlreadyExists
	var bucketOwnedByYou *types.BucketAlreadyOwnedByYou

	if errors.As(err, &bucketExists) || errors.As(err, &bucketOwnedByYou) {
		return true
	}

	// Fallback to string matching for MinIO-specific errors
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "bucketalreadyexists") ||
		strings.Contains(errStr, "bucketalreadyownedby") ||
		strings.Contains(errStr, "bucket already exists")
}

func (a *Adapter) UploadFile(
	ctx context.Context,
	bucket, key string,
	data []byte,
	contentType string,
) (string, error) {
	err := a.retrier.Do(ctx, func(ctx context.Context) error {
		return timeoutCtx.ExecuteWithS3Timeout(ctx, func(ctxWithTimeout context.Context) error {
			r := bytes.NewReader(data)
			_, err := a.client.PutObject(ctxWithTimeout, &s3.PutObjectInput{
				Bucket:      aws.String(bucket),
				Key:         aws.String(key),
				Body:        r,
				ContentType: aws.String(contentType),
			})
			return err
		})
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}
	return key, nil
}

func (a *Adapter) GetFile(ctx context.Context, bucket, key string) ([]byte, error) {
	var result []byte
	err := a.retrier.Do(ctx, func(ctx context.Context) error {
		return timeoutCtx.ExecuteWithS3Timeout(ctx, func(ctxWithTimeout context.Context) error {
			output, err := a.client.GetObject(ctxWithTimeout, &s3.GetObjectInput{
				Bucket: aws.String(bucket),
				Key:    aws.String(key),
			})
			if err != nil {
				return err
			}
			defer output.Body.Close()

			content, err := io.ReadAll(output.Body)
			if err != nil {
				return err
			}
			result = content
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get file: %w", err)
	}
	return result, nil
}

func (a *Adapter) DeleteFile(ctx context.Context, bucket, key string) error {
	err := a.retrier.Do(ctx, func(ctx context.Context) error {
		return timeoutCtx.ExecuteWithS3Timeout(ctx, func(ctxWithTimeout context.Context) error {
			_, err := a.client.DeleteObject(ctxWithTimeout, &s3.DeleteObjectInput{
				Bucket: aws.String(bucket),
				Key:    aws.String(key),
			})
			return err
		})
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

// HealthCheck performs a health check on the S3/MinIO connection.
func (a *Adapter) HealthCheck(ctx context.Context) error {
	if a.client == nil {
		return errors.New("S3 client not initialized")
	}

	err := a.retrier.Do(ctx, func(ctx context.Context) error {
		return timeoutCtx.ExecuteWithS3Timeout(ctx, func(ctxWithTimeout context.Context) error {
			// Use ListBuckets as a simple health check operation
			_, err := a.client.ListBuckets(ctxWithTimeout, &s3.ListBucketsInput{})
			return err
		})
	})
	if err != nil {
		return fmt.Errorf("S3 health check failed: %w", err)
	}

	return nil
}
