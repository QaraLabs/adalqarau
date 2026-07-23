package s3

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"strconv"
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
	s3MaxRetries              = 3
	s3BaseDelayMs             = 200
	s3MaxDelaySeconds         = 10
	s3BackoffFactor           = 2.0
	s3UploadPartSize          = 8 * 1024 * 1024
	s3UploadConcurrency       = 1
	s3OperationTimeout        = 15 * time.Second
	s3UploadTimeout           = 30 * time.Minute
	stagingLifecycleRuleID    = "adalqarau-unload-staging-prefix-expiration"
	stagingTagLifecycleRuleID = "adalqarau-unload-staging-tag-expiration"
	stagingLifecycleTagKey    = "adalqarau-staging"
	stagingLifecycleTagValue  = "true"
)

type Adapter struct {
	client           *s3.Client
	publicURL        string
	bucket           string
	retrier          *retry.Retrier
	operationTimeout time.Duration
	uploadTimeout    time.Duration
}

func NewAdapter(client *s3.Client, publicURL, bucket string) *Adapter {
	// Configure retrier with circuit breaker for S3 operations
	defaultConfig := retry.DefaultConfig()
	defaultConfig.MaxRetries = s3MaxRetries
	defaultConfig.BaseDelay = s3BaseDelayMs * time.Millisecond
	defaultConfig.MaxDelay = s3MaxDelaySeconds * time.Second
	defaultConfig.BackoffFactor = s3BackoffFactor
	defaultConfig.Jitter = true

	s3Retrier := retry.New(defaultConfig)

	return &Adapter{
		client:           client,
		publicURL:        publicURL,
		bucket:           bucket,
		retrier:          s3Retrier,
		operationTimeout: s3OperationTimeout,
		uploadTimeout:    s3UploadTimeout,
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
	lifecycleDays, err := strconv.ParseInt(cfg.StagingLifecycleDays, 10, 32)
	if err != nil || lifecycleDays <= 0 {
		return nil, fmt.Errorf("%s: invalid staging lifecycle days", op)
	}
	if err = ensureStagingLifecycle(ctx, client, cfg.Bucket, int32(lifecycleDays)); err != nil {
		return nil, fmt.Errorf("%s: configure staging lifecycle: %w", op, err)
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
	headCtx, cancel := context.WithTimeout(ctx, s3OperationTimeout)
	_, err := client.HeadBucket(headCtx, &s3.HeadBucketInput{
		Bucket: aws.String(bucketName),
	})
	cancel()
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
	createCtx, cancel := context.WithTimeout(ctx, s3OperationTimeout)
	_, createErr := client.CreateBucket(createCtx, &s3.CreateBucketInput{
		Bucket: aws.String(bucketName),
	})
	cancel()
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

func ensureStagingLifecycle(ctx context.Context, client *s3.Client, bucket string, days int32) error {
	getCtx, cancel := context.WithTimeout(ctx, s3OperationTimeout)
	output, err := client.GetBucketLifecycleConfiguration(getCtx, &s3.GetBucketLifecycleConfigurationInput{
		Bucket: aws.String(bucket),
	})
	cancel()
	var rules []types.LifecycleRule
	if err != nil {
		var apiErr smithy.APIError
		if !errors.As(err, &apiErr) || apiErr.ErrorCode() != "NoSuchLifecycleConfiguration" {
			return fmt.Errorf("get bucket lifecycle: %w", err)
		}
	} else {
		rules = output.Rules
	}

	managedRules := []types.LifecycleRule{
		{
			ID: aws.String(stagingLifecycleRuleID), Status: types.ExpirationStatusEnabled,
			Filter:                         &types.LifecycleRuleFilter{Prefix: aws.String(".staging/")},
			Expiration:                     &types.LifecycleExpiration{Days: aws.Int32(days)},
			AbortIncompleteMultipartUpload: &types.AbortIncompleteMultipartUpload{DaysAfterInitiation: aws.Int32(days)},
		},
		{
			ID: aws.String(stagingTagLifecycleRuleID), Status: types.ExpirationStatusEnabled,
			Filter:     &types.LifecycleRuleFilter{Tag: &types.Tag{Key: aws.String(stagingLifecycleTagKey), Value: aws.String(stagingLifecycleTagValue)}},
			Expiration: &types.LifecycleExpiration{Days: aws.Int32(days)},
		},
	}
	for _, managedRule := range managedRules {
		updated := false
		for index := range rules {
			if aws.ToString(rules[index].ID) == aws.ToString(managedRule.ID) {
				rules[index] = managedRule
				updated = true
				break
			}
		}
		if !updated {
			rules = append(rules, managedRule)
		}
	}
	putCtx, cancel := context.WithTimeout(ctx, s3OperationTimeout)
	_, err = client.PutBucketLifecycleConfiguration(putCtx, &s3.PutBucketLifecycleConfigurationInput{
		Bucket:                 aws.String(bucket),
		LifecycleConfiguration: &types.BucketLifecycleConfiguration{Rules: rules},
	})
	cancel()
	if err != nil {
		return fmt.Errorf("put bucket lifecycle: %w", err)
	}
	return nil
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
	input := &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
	}
	if strings.HasPrefix(key, ".staging/") || strings.Contains(key, "/.staging/") {
		input.Tagging = aws.String(stagingLifecycleTagKey + "=" + stagingLifecycleTagValue)
	}
	uploadCtx, cancel := context.WithTimeout(ctx, a.uploadTimeout)
	defer cancel()
	_, err := uploader.Upload(uploadCtx, input)
	if err != nil {
		return "", fmt.Errorf("%s: failed to upload object: %w", op, err)
	}
	return key, nil
}

func (a *Adapter) PublishObject(ctx context.Context, bucket, stagingKey, finalKey string) error {
	const op = "s3.Adapter.PublishObject"
	copySource := url.PathEscape(bucket + "/" + stagingKey)
	err := a.retryOperation(ctx, func(operationCtx context.Context) error {
		_, copyErr := a.client.CopyObject(operationCtx, &s3.CopyObjectInput{
			Bucket:           aws.String(bucket),
			CopySource:       aws.String(copySource),
			Key:              aws.String(finalKey),
			Tagging:          aws.String(""),
			TaggingDirective: types.TaggingDirectiveReplace,
		})
		return copyErr
	})
	if err != nil {
		return fmt.Errorf("%s: copy staging object: %w", op, err)
	}
	return nil
}

func (a *Adapter) DeleteObject(ctx context.Context, bucket, key string) error {
	return a.DeleteFile(ctx, bucket, key)
}

func (a *Adapter) UploadFile(
	ctx context.Context,
	bucket, key string,
	data []byte,
	contentType string,
) (string, error) {
	const op = "s3.Adapter.UploadFile"

	err := a.retryOperation(ctx, func(operationCtx context.Context) error {
		r := bytes.NewReader(data)
		_, err := a.client.PutObject(operationCtx, &s3.PutObjectInput{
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
	err := a.retryOperation(ctx, func(operationCtx context.Context) error {
		output, err := a.client.GetObject(operationCtx, &s3.GetObjectInput{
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

	err := a.retryOperation(ctx, func(operationCtx context.Context) error {
		_, err := a.client.DeleteObject(operationCtx, &s3.DeleteObjectInput{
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

func isObjectNotFound(err error) bool {
	var notFound *types.NotFound
	if errors.As(err, &notFound) {
		return true
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NotFound", "NoSuchKey", "NoSuchBucket":
			return true
		}
	}
	return false
}

func (a *Adapter) FileExists(ctx context.Context, bucket, key string) (bool, error) {
	const op = "s3.Adapter.FileExists"

	err := a.retryOperation(ctx, func(operationCtx context.Context) error {
		_, headErr := a.client.HeadObject(operationCtx, &s3.HeadObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(key),
		})

		return headErr
	})
	if err != nil {
		if isObjectNotFound(err) {
			return false, nil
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

	err := a.retryOperation(ctx, func(operationCtx context.Context) error {
		// Use ListBuckets as a simple health check operation
		_, err := a.client.ListBuckets(operationCtx, &s3.ListBucketsInput{})
		return err
	})
	if err != nil {
		return fmt.Errorf("%s: s3 health check failed: %w", op, err)
	}

	return nil
}

func (a *Adapter) retryOperation(ctx context.Context, operation func(context.Context) error) error {
	return a.retrier.Do(ctx, func(retryCtx context.Context) error {
		operationCtx, cancel := context.WithTimeout(retryCtx, a.operationTimeout)
		defer cancel()
		return operation(operationCtx)
	})
}

// GetBucket returns the configured bucket name.
func (a *Adapter) GetBucket() string {
	return a.bucket
}
