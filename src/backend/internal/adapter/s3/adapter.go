package s3

import (
	"bufio"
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

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/retry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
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
	unloadLifecycleRuleID     = "adalqarau-unload-attempt-expiration"
	stagingLifecycleTagKey    = "adalqarau-staging"
	stagingLifecycleTagValue  = "true"
)

type Adapter struct {
	client           *s3.Client
	presigner        *s3.PresignClient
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

	var presigner *s3.PresignClient
	if strings.TrimSpace(publicURL) != "" {
		publicOptions := client.Options()
		publicOptions.BaseEndpoint = aws.String(strings.TrimRight(publicURL, "/"))
		presigner = s3.NewPresignClient(s3.New(publicOptions))
	}

	return &Adapter{
		client:           client,
		presigner:        presigner,
		bucket:           bucket,
		retrier:          s3Retrier,
		operationTimeout: s3OperationTimeout,
		uploadTimeout:    s3UploadTimeout,
	}
}

func NewClient(ctx context.Context, logger *slog.Logger, cfg *config.ObjectStorage) (*s3.Client, error) {
	logging.Required(logger)

	awsCfg, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion("us-east-1"),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true
		o.BaseEndpoint = aws.String(cfg.Endpoint)
	})

	logger.InfoContext(ctx, "S3-compatible storage client created",
		slog.String("endpoint", cfg.Endpoint),
		slog.String("bucket", cfg.Bucket))

	// Check if bucket exists, create if it doesn't
	err = ensureBucketExists(ctx, logger, client, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("ensure bucket exists: %w", err)
	}
	lifecycleDays, err := strconv.ParseInt(cfg.StagingLifecycleDays, 10, 32)
	if err != nil || lifecycleDays <= 0 {
		return nil, errors.New("invalid staging lifecycle days")
	}
	if err = ensureStagingLifecycle(ctx, client, cfg.Bucket, int32(lifecycleDays)); err != nil {
		return nil, fmt.Errorf("configure staging lifecycle: %w", err)
	}

	return client, nil
}

// ensureBucketExists checks if a bucket exists and creates it if it doesn't.
func ensureBucketExists(ctx context.Context, logger *slog.Logger, client *s3.Client, bucketName string) error {
	// Validate bucket name
	if bucketName == "" {
		return errors.New("bucket name cannot be empty - check RUSTFS_BUCKET environment variable")
	}

	logger.InfoContext(ctx, "Checking if bucket exists", slog.String("bucket", bucketName))

	// Try to check if bucket exists
	headCtx, cancel := context.WithTimeout(ctx, s3OperationTimeout)
	_, err := client.HeadBucket(headCtx, &s3.HeadBucketInput{
		Bucket: aws.String(bucketName),
	})
	cancel()
	if err != nil {
		// Check if this is a "bucket not found" error
		if isBucketNotFoundError(err) {
			return createBucketIfNotExists(ctx, logger, client, bucketName)
		}

		// Other errors (permission issues, network problems, etc.)
		return fmt.Errorf("failed to check bucket %s: %w", bucketName, err)
	}

	logger.InfoContext(ctx, "Bucket already exists", slog.String("bucket", bucketName))
	return nil
}

// createBucketIfNotExists attempts to create a bucket, handling race conditions.
func createBucketIfNotExists(ctx context.Context, logger *slog.Logger, client *s3.Client, bucketName string) error {
	logger.InfoContext(ctx, "Bucket does not exist, creating it",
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
			logger.InfoContext(ctx, "Bucket was created by another process",
				slog.String("bucket", bucketName))
			return nil
		}
		return fmt.Errorf("failed to create bucket %s: %w", bucketName, createErr)
	}

	logger.InfoContext(ctx, "Bucket created successfully", slog.String("bucket", bucketName))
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

	// Fallback for S3-compatible providers that do not expose typed errors.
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

	// Fallback for S3-compatible providers that do not expose typed errors.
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
		{
			// Sweeps objects of abandoned attempts; see export.UnloadObjectLifetimeDays.
			ID: aws.String(unloadLifecycleRuleID), Status: types.ExpirationStatusEnabled,
			Filter:     &types.LifecycleRuleFilter{Prefix: aws.String(export.UnloadObjectPrefix)},
			Expiration: &types.LifecycleExpiration{Days: aws.Int32(export.UnloadObjectLifetimeDays)},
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
	uploader := transfermanager.New(a.client, func(options *transfermanager.Options) {
		options.PartSizeBytes = s3UploadPartSize
		options.Concurrency = s3UploadConcurrency
	})
	// A streaming body may have nothing to send yet: an all-indicators workbook
	// starts only after its sources are spooled, under their own deadline. The
	// upload's time starts with its first byte.
	buffered := bufio.NewReader(body)
	if _, err := buffered.Peek(1); err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read upload body: %w", err)
	}
	input := &transfermanager.UploadObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        buffered,
		ContentType: aws.String(contentType),
	}
	if strings.HasPrefix(key, ".staging/") || strings.Contains(key, "/.staging/") {
		input.Tagging = aws.String(stagingLifecycleTagKey + "=" + stagingLifecycleTagValue)
	}
	uploadCtx, cancel := context.WithTimeout(ctx, a.uploadTimeout)
	defer cancel()
	_, err := uploader.UploadObject(uploadCtx, input)
	if err != nil {
		return "", fmt.Errorf("upload object: %w", err)
	}
	return key, nil
}

func (a *Adapter) PublishObject(ctx context.Context, bucket, stagingKey, finalKey string) error {
	copySource := url.PathEscape(bucket + "/" + stagingKey)
	// The store rewrites the whole object, which for a large workbook takes
	// as long as a transfer rather than a metadata call.
	err := a.retrier.Do(ctx, func(retryCtx context.Context) error {
		operationCtx, cancel := context.WithTimeout(retryCtx, a.uploadTimeout)
		defer cancel()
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
		return fmt.Errorf("copy staging object: %w", err)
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
		return "", fmt.Errorf("upload file: %w", err)
	}
	return key, nil
}

func (a *Adapter) GetFile(ctx context.Context, bucket, key string) ([]byte, error) {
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
		return nil, fmt.Errorf("get file: %w", err)
	}
	return result, nil
}

func (a *Adapter) DeleteFile(ctx context.Context, bucket, key string) error {
	err := a.retryOperation(ctx, func(operationCtx context.Context) error {
		_, err := a.client.DeleteObject(operationCtx, &s3.DeleteObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(key),
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("delete file: %w", err)
	}
	return nil
}

func (a *Adapter) PresignFileDownload(
	ctx context.Context,
	bucket, key string,
	expires time.Duration,
) (string, error) {
	if a.presigner == nil {
		return "", errors.New("public URL for S3 adapter is not configured")
	}
	if strings.TrimSpace(bucket) == "" || strings.TrimSpace(key) == "" {
		return "", errors.New("bucket and key must not be empty")
	}
	if expires <= 0 {
		return "", errors.New("expiry must be positive")
	}

	presignCtx, cancel := context.WithTimeout(ctx, a.operationTimeout)
	defer cancel()
	result, err := a.presigner.PresignGetObject(
		presignCtx,
		&s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)},
		func(options *s3.PresignOptions) { options.Expires = expires },
	)
	if err != nil {
		return "", fmt.Errorf("presign download: %w", err)
	}

	return result.URL, nil
}

func isObjectNotFound(err error) bool {
	if _, ok := errors.AsType[*types.NotFound](err); ok {
		return true
	}
	if apiErr, ok := errors.AsType[smithy.APIError](err); ok {
		switch apiErr.ErrorCode() {
		case "NotFound", "NoSuchKey", "NoSuchBucket":
			return true
		}
	}
	return false
}

func (a *Adapter) FileExists(ctx context.Context, bucket, key string) (bool, error) {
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
		return false, fmt.Errorf("check file existence: %w", err)
	}

	return true, nil
}

// HealthCheck verifies the S3-compatible storage connection.
func (a *Adapter) HealthCheck(ctx context.Context) error {
	if a.client == nil {
		return errors.New("s3 client not initialized")
	}

	err := a.retryOperation(ctx, func(operationCtx context.Context) error {
		// Use ListBuckets as a simple health check operation
		_, err := a.client.ListBuckets(operationCtx, &s3.ListBucketsInput{})
		return err
	})
	if err != nil {
		return fmt.Errorf("s3 health check failed: %w", err)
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
