package unloadexcel

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	s3adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel/mocks"
)

func TestRustFSPublicationFailureInjectionCrashRetryReconciliation(t *testing.T) {
	endpoint := os.Getenv("RUSTFS_INTEGRATION_ENDPOINT")
	accessKey := os.Getenv("RUSTFS_INTEGRATION_ACCESS_KEY")
	secretKey := os.Getenv("RUSTFS_INTEGRATION_SECRET_KEY")
	if endpoint == "" || accessKey == "" || secretKey == "" {
		t.Skip("RustFS integration credentials are not configured")
	}

	cfg, err := awsconfig.LoadDefaultConfig(t.Context(),
		awsconfig.WithRegion("us-east-1"),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
	)
	require.NoError(t, err)
	client := awss3.NewFromConfig(cfg, func(options *awss3.Options) {
		options.BaseEndpoint = aws.String(endpoint)
		options.UsePathStyle = true
	})

	for _, test := range []struct {
		name           string
		failure        string
		reconciled     export.Status
		objectSurvives bool
	}{
		{name: "CompleteUnload failure after copy", failure: "injected CompleteUnload failure", reconciled: export.UnloadStatusFailed},
		{name: "transaction commit rollback after copy", failure: "injected commit failure", reconciled: export.UnloadStatusCreated},
		{name: "uncertain commit that committed after copy", failure: "injected uncertain commit response", reconciled: export.UnloadStatusCompleted, objectSurvives: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			bucket := fmt.Sprintf("adalqarau-publication-%d", time.Now().UnixNano())
			_, err = client.CreateBucket(t.Context(), &awss3.CreateBucketInput{Bucket: aws.String(bucket)})
			require.NoError(t, err)
			finalKey := "report.xlsx"
			t.Cleanup(func() {
				_, _ = client.DeleteObject(context.Background(), &awss3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String(finalKey)})
				_, _ = client.DeleteBucket(context.Background(), &awss3.DeleteBucketInput{Bucket: aws.String(bucket)})
			})
			storage := s3adapter.NewAdapter(client, endpoint, bucket)

			mc := minimock.NewController(t)
			repo := mocks.NewRepositoryMock(mc)
			var publicationToken string
			repo.RecordUnloadStagingObjectMock.Return(nil)
			repo.ClearUnloadStagingObjectMock.Return(nil)
			repo.RecordUnloadPublicationObjectMock.Set(func(
				_ context.Context,
				_ int64,
				actualBucket, actualKey, token, _, _ string,
			) error {
				require.Equal(t, bucket, actualBucket)
				require.Equal(t, finalKey, actualKey)
				publicationToken = token
				return nil
			})
			repo.PublishUnloadMock.Set(func(
				ctx context.Context,
				_ int64,
				_, _, _ string,
				_ time.Duration,
				publish func(context.Context) error,
			) (bool, error) {
				require.NoError(t, publish(ctx))
				return false, errors.New(test.failure)
			})

			crashedWorker := NewUnloadExcelService(
				repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
				storage, config.ObjectStorage{}, mocks.NewTelegramServiceMock(mc), "secret",
			).WithWorkerID("crashed-worker")
			reader, writer := io.Pipe()
			go func() {
				_, _ = io.Copy(writer, bytes.NewReader([]byte("workbook")))
				_ = writer.Close()
			}()
			err = crashedWorker.uploadAndCompleteUnload(
				t.Context(),
				export.Unload{ID: 42, LeaseToken: "publication-lease"},
				reader,
				finalKey,
			)
			require.ErrorContains(t, err, test.failure)
			require.NotEmpty(t, publicationToken)
			exists, fileErr := storage.FileExists(t.Context(), bucket, finalKey)
			require.NoError(t, fileErr)
			require.True(t, exists)
			finalTags, tagErr := client.GetObjectTagging(t.Context(), &awss3.GetObjectTaggingInput{
				Bucket: aws.String(bucket), Key: aws.String(finalKey),
			})
			require.NoError(t, tagErr)
			require.Empty(t, finalTags.TagSet)

			retryMC := minimock.NewController(t)
			retryRepo := mocks.NewRepositoryMock(retryMC)
			cleanup := export.UnloadPublicationCleanup{
				UnloadID: 42, Status: test.reconciled, Bucket: bucket, Key: finalKey,
				PublicationToken: publicationToken, LeaseToken: "cleanup-lease",
			}
			claims := 0
			retryRepo.ClaimNextUnloadPublicationCleanupMock.Set(func(context.Context, string, time.Duration, time.Duration) (export.UnloadPublicationCleanup, error) {
				claims++
				if claims == 1 {
					return cleanup, nil
				}
				return export.UnloadPublicationCleanup{}, export.ErrNoPendingWork
			})
			retryRepo.CompleteUnloadPublicationCleanupMock.Expect(t.Context(), cleanup, "retry-worker").Return(nil)
			retryWorker := NewUnloadExcelService(
				retryRepo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
				storage, config.ObjectStorage{}, mocks.NewTelegramServiceMock(retryMC), "secret",
			).WithWorkerID("retry-worker")
			var processed int
			processed, err = retryWorker.ProcessUnloadPublicationCleanupOnce(t.Context())
			require.NoError(t, err)
			require.Equal(t, 1, processed)

			exists, fileErr = storage.FileExists(t.Context(), bucket, finalKey)
			require.NoError(t, fileErr)
			require.Equal(t, test.objectSurvives, exists)
			if test.objectSurvives {
				finalTags, tagErr = client.GetObjectTagging(t.Context(), &awss3.GetObjectTaggingInput{
					Bucket: aws.String(bucket), Key: aws.String(finalKey),
				})
				require.NoError(t, tagErr)
				require.Empty(t, finalTags.TagSet)
			}
		})
	}
}
