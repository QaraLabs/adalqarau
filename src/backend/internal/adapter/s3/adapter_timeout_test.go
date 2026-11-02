package s3

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	internalretry "github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/retry"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsretry "github.com/aws/aws-sdk-go-v2/aws/retry"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"
)

func TestFileExistsBoundsEachAttemptAndRetriesWithCappedJitter(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt := attempts.Add(1)
		if attempt == 1 {
			<-r.Context().Done()
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := awss3.NewFromConfig(aws.Config{
		Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider("access", "secret", ""),
		HTTPClient: server.Client(), Retryer: func() aws.Retryer {
			return awsretry.NewStandard(func(options *awsretry.StandardOptions) { options.MaxAttempts = 1 })
		},
	}, func(options *awss3.Options) {
		options.BaseEndpoint = aws.String(server.URL)
		options.UsePathStyle = true
	})
	adapter := NewAdapter(client, "", "bucket")
	adapter.operationTimeout = 200 * time.Millisecond
	adapter.retrier = internalretry.New(internalretry.Config{
		MaxRetries: 2, BaseDelay: time.Millisecond, MaxDelay: 2 * time.Millisecond,
		BackoffFactor: 2, Jitter: true,
	})

	startedAt := time.Now()
	exists, err := adapter.FileExists(context.Background(), "bucket", "object")

	require.NoError(t, err)
	require.True(t, exists)
	require.Equal(t, int32(2), attempts.Load())
	require.Less(t, time.Since(startedAt), time.Second)
}
