package exports

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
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
	// The test owns its transport so that no idle connection outlives it.
	transport := &http.Transport{}
	t.Cleanup(transport.CloseIdleConnections)
	client := awss3.NewFromConfig(cfg, func(options *awss3.Options) {
		options.BaseEndpoint = aws.String(endpoint)
		options.UsePathStyle = true
		options.HTTPClient = &http.Client{Transport: transport}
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
			const fileName = "report.xlsx"
			var finalKey string
			t.Cleanup(func() {
				_, _ = client.DeleteObject(context.Background(), &awss3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String(finalKey)})
				_, _ = client.DeleteBucket(context.Background(), &awss3.DeleteBucketInput{Bucket: aws.String(bucket)})
			})
			storage := s3.NewAdapter(client, endpoint, bucket)

			repo := newFakeRepository()
			repo.failDone = errors.New(test.failure)
			unload := repo.seedClaimed(export.Unload{ID: 42}, "crashed-worker", 1)
			crashedWorker := newTestService(
				repo, nil, nil, nil, nil, nil, nil, nil, nil, nil,
				storage, config.ObjectStorage{}, &fakeTelegram{}, "secret",
			).withWorkerID("crashed-worker")
			reader, writer := io.Pipe()
			go func() {
				_, _ = io.Copy(writer, bytes.NewReader([]byte("workbook")))
				_ = writer.Close()
			}()
			err = crashedWorker.uploadAndCompleteUnload(
				t.Context(),
				unload,
				reader,
				fileName,
			)
			require.ErrorContains(t, err, test.failure)
			record := repo.row(42).publication
			require.NotNil(t, record)
			require.NotEmpty(t, record.token)
			require.Equal(t, bucket, record.bucket)
			finalKey = unloadAttemptKey(unload.LeaseToken, fileName)
			require.Equal(t, finalKey, record.key)
			exists, fileErr := storage.FileExists(t.Context(), bucket, finalKey)
			require.NoError(t, fileErr)
			require.True(t, exists)
			finalTags, tagErr := client.GetObjectTagging(t.Context(), &awss3.GetObjectTaggingInput{
				Bucket: aws.String(bucket), Key: aws.String(finalKey),
			})
			require.NoError(t, tagErr)
			require.Empty(t, finalTags.TagSet)

			repo.setStatus(42, test.reconciled)
			retryWorker := newTestService(
				repo, nil, nil, nil, nil, nil, nil, nil, nil, nil,
				storage, config.ObjectStorage{}, &fakeTelegram{}, "secret",
			).withWorkerID("retry-worker")
			var processed int
			processed, err = retryWorker.ProcessUnloadPublicationCleanupOnce(t.Context())
			require.NoError(t, err)
			require.Equal(t, 1, processed)
			require.Nil(t, repo.row(42).publication)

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
