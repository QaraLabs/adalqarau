package s3

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"
)

type nonSeekableReader struct {
	reader *bytes.Reader
}

func (r nonSeekableReader) Read(p []byte) (int, error) {
	return r.reader.Read(p)
}

func TestUploadObjectUsesManagerRetriesForNonSeekableStream(t *testing.T) {
	payload := []byte("streamed xlsx payload")
	var (
		mu       sync.Mutex
		attempts int
		bodies   [][]byte
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		mu.Lock()
		attempts++
		bodies = append(bodies, body)
		currentAttempt := attempts
		mu.Unlock()
		if currentAttempt == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	awsCfg := aws.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("access", "secret", ""),
		HTTPClient:  server.Client(),
		Retryer: func() aws.Retryer {
			return retry.NewStandard(func(o *retry.StandardOptions) {
				o.MaxAttempts = 2
				o.Backoff = retry.BackoffDelayerFunc(func(int, error) (time.Duration, error) {
					return 0, nil
				})
			})
		},
	}
	client := awss3.NewFromConfig(awsCfg, func(o *awss3.Options) {
		o.BaseEndpoint = aws.String(server.URL)
		o.UsePathStyle = true
	})
	adapter := NewAdapter(client, "", "bucket")

	key, err := adapter.UploadObject(
		context.Background(),
		"bucket",
		"report.xlsx",
		nonSeekableReader{reader: bytes.NewReader(payload)},
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)

	require.NoError(t, err)
	require.Equal(t, "report.xlsx", key)
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, 2, attempts)
	require.Equal(t, payload, bodies[0])
	require.Equal(t, payload, bodies[1])
}
