package s3

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

const (
	s3MaxRetries        = 3
	s3BaseDelayMs       = 200
	s3MaxDelaySeconds   = 10
	s3BackoffFactor     = 2.0
	s3UploadPartSize    = 8 * 1024 * 1024
	s3UploadConcurrency = 1
)

type Adapter struct {
	client    *s3.Client
	publicURL string
	bucket    string
	retrier   *retry.Retrier
}

func NewAdapter(client *s3.Client, publicURL, bucket string) *Adapter {
	// Configure retrier with circuit breaker for S3 operations
	defaultConfig := retry.DefaultConfig()
	defaultConfig.MaxRetries = s3MaxRetries
	defaultConfig.BaseDelay = s3BaseDelayMs * time.Millisecond
	defaultConfig.MaxDelay = s3MaxDelaySeconds * time.Second
	defaultConfig.BackoffFactor = s3BackoffFactor

	s3Retrier := retry.New(defaultConfig)

	return &Adapter{
		client:    client,
		publicURL: publicURL,
		bucket:    bucket,
		retrier:   s3Retrier,
	}
}

func NewMinioClient(ctx context.Context, cfg *config.Minio) (*s3.Client, error) {
	const op = "s3.NewMinioClient"

	awsCfg, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion("us-east-1"),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to load aws config: %w", op, err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true                     // MinIO typically requires path-style addressing
		o.BaseEndpoint = aws.String(cfg.Endpoint) // Set custom endpoint for MinIO
	})

	logger.Info(ctx, "S3 client for MinIO created",
		slog.String("operation", op),
		slog.String("endpoint", cfg.Endpoint),
		slog.String("bucket", cfg.Bucket))

	// Check if bucket exists, create if it doesn't
	err = ensureBucketExists(ctx, client, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to ensure bucket exists: %w", op, err)
	}

	return client, nil
}

// ensureBucketExists checks if a bucket exists and creates it if it doesn't.
func ensureBucketExists(ctx context.Context, client *s3.Client, bucketName string) error {
	// Validate bucket name
	if bucketName == "" {
		return errors.New("bucket name cannot be empty - check MINIO_BUCKET environment variable")
	}

	logger.Info(ctx, "Checking if bucket exists", slog.String("bucket", bucketName))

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

	logger.Info(ctx, "Bucket already exists", slog.String("bucket", bucketName))
	return nil
}

// createBucketIfNotExists attempts to create a bucket, handling race conditions.
func createBucketIfNotExists(ctx context.Context, client *s3.Client, bucketName string) error {
	logger.Info(ctx, "Bucket does not exist, creating it",
		slog.String("bucket", bucketName))

	// Create the bucket
	_, createErr := client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(bucketName),
	})
	if createErr != nil {
		// Check if bucket already exists (race condition)
		if isBucketAlreadyExistsError(createErr) {
			logger.Info(ctx, "Bucket was created by another process",
				slog.String("bucket", bucketName))
			return nil
		}
		return fmt.Errorf("failed to create bucket %s: %w", bucketName, createErr)
	}

	logger.Info(ctx, "Bucket created successfully", slog.String("bucket", bucketName))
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

func (a *Adapter) UploadObject(
	ctx context.Context,
	bucket, key string,
	body io.Reader,
	contentType string,
) (string, error) {
	const op = "s3.Adapter.UploadObject"

	uploader := manager.NewUploader(a.client, func(u *manager.Uploader) {
		u.PartSize = s3UploadPartSize
		u.Concurrency = s3UploadConcurrency
	})
	_, err := uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("%s: failed to upload object: %w", op, err)
	}
	return key, nil
}

func (a *Adapter) UploadFile(
	ctx context.Context,
	bucket, key string,
	data []byte,
	contentType string,
) (string, error) {
	const op = "s3.Adapter.UploadFile"

	err := a.retrier.Do(ctx, func(ctx context.Context) error {
		r := bytes.NewReader(data)
		_, err := a.client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(bucket),
			Key:         aws.String(key),
			Body:        r,
			ContentType: aws.String(contentType),
		})
		return err
	})
	if err != nil {
		return "", fmt.Errorf("%s: failed to upload file: %w", op, err)
	}
	return key, nil
}

func (a *Adapter) GetFile(ctx context.Context, bucket, key string) ([]byte, error) {
	const op = "s3.Adapter.GetFile"

	var result []byte
	err := a.retrier.Do(ctx, func(ctx context.Context) error {
		output, err := a.client.GetObject(ctx, &s3.GetObjectInput{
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
	if err != nil {
		return nil, fmt.Errorf("%s: failed to get file: %w", op, err)
	}
	return result, nil
}

func (a *Adapter) DeleteFile(ctx context.Context, bucket, key string) error {
	const op = "s3.Adapter.DeleteFile"

	err := a.retrier.Do(ctx, func(ctx context.Context) error {
		_, err := a.client.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(key),
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("%s: failed to delete file: %w", op, err)
	}
	return nil
}

func (a *Adapter) GetPermanentFileURL(bucket, key string) (string, error) {
	const op = "s3.Adapter.GetPermanentFileURL"

	// For MinIO with path-style access and a known public URL structure.
	// This might need adjustment if your MinIO public access is configured differently.
	// The AWS SDK S3 presigner is more for generating temporary signed URLs.
	// If MinIO is fronted by a CDN or reverse proxy, that URL should be used.
	if a.publicURL == "" {
		return "", fmt.Errorf("%s: public URL for S3 adapter is not configured", op)
	}
	// Ensure no double slashes and include bucket in path
	base, _ := url.Parse(a.publicURL)
	path, _ := url.Parse(bucket + "/" + key)
	return base.ResolveReference(path).String(), nil
}

func (a *Adapter) FileExists(ctx context.Context, bucket, key string) (bool, error) {
	const op = "s3.Adapter.FileExists"

	err := a.retrier.Do(ctx, func(ctx context.Context) error {
		_, headErr := a.client.HeadObject(ctx, &s3.HeadObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(key),
		})

		return headErr
	})
	if err != nil {
		var notFound *types.NotFound
		if errors.As(err, &notFound) {
			return false, nil
		}

		var apiErr smithy.APIError
		if errors.As(err, &apiErr) {
			code := apiErr.ErrorCode()
			if code == "NotFound" || code == "NoSuchKey" || code == "NoSuchBucket" {
				return false, nil
			}
		}

		return false, fmt.Errorf("%s: failed to check file existence: %w", op, err)
	}

	return true, nil
}

// HealthCheck performs a health check on the S3/MinIO connection.
func (a *Adapter) HealthCheck(ctx context.Context) error {
	const op = "s3.Adapter.HealthCheck"

	if a.client == nil {
		return fmt.Errorf("%s: s3 client not initialized", op)
	}

	err := a.retrier.Do(ctx, func(ctx context.Context) error {
		// Use ListBuckets as a simple health check operation
		_, err := a.client.ListBuckets(ctx, &s3.ListBucketsInput{})
		return err
	})
	if err != nil {
		return fmt.Errorf("%s: s3 health check failed: %w", op, err)
	}

	return nil
}

// GetBucket returns the configured bucket name.
func (a *Adapter) GetBucket() string {
	return a.bucket
}
