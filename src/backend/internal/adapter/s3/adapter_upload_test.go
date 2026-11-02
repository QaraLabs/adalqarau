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

func TestEnsureStagingLifecyclePreservesExistingRules(t *testing.T) {
	var putBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, `<LifecycleConfiguration xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><Rule><ID>existing</ID><Filter><Prefix>keep/</Prefix></Filter><Status>Enabled</Status><Expiration><Days>30</Days></Expiration></Rule></LifecycleConfiguration>`)
			return
		}
		var err error
		putBody, err = io.ReadAll(r.Body)
		require.NoError(t, err)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	client := awss3.NewFromConfig(aws.Config{
		Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider("access", "secret", ""), HTTPClient: server.Client(),
	}, func(o *awss3.Options) { o.BaseEndpoint = aws.String(server.URL); o.UsePathStyle = true })

	require.NoError(t, ensureStagingLifecycle(t.Context(), client, "bucket", 7))
	require.Contains(t, string(putBody), "<ID>existing</ID>")
	require.Contains(t, string(putBody), "<ID>"+stagingLifecycleRuleID+"</ID>")
	require.Contains(t, string(putBody), "<Prefix>.staging/</Prefix>")
	require.Contains(t, string(putBody), "<ID>"+stagingTagLifecycleRuleID+"</ID>")
	require.Contains(t, string(putBody), "<Key>"+stagingLifecycleTagKey+"</Key>")
	require.Contains(t, string(putBody), "<Days>7</Days>")
	require.Contains(t, string(putBody), "<ID>"+unloadLifecycleRuleID+"</ID>")
	require.Contains(t, string(putBody), "<Prefix>unloads/</Prefix>")
	require.Contains(t, string(putBody), "<Days>2</Days>")
}

func TestPublishAndDeleteStagingObject(t *testing.T) {
	var requests []struct {
		method           string
		path             string
		copySource       string
		tagging          string
		taggingDirective string
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, struct {
			method           string
			path             string
			copySource       string
			tagging          string
			taggingDirective string
		}{r.Method, r.URL.Path, r.Header.Get("X-Amz-Copy-Source"), r.Header.Get("X-Amz-Tagging"), r.Header.Get("X-Amz-Tagging-Directive")})
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodPut {
			_, _ = w.Write([]byte(`<CopyObjectResult><ETag>"etag"</ETag><LastModified>2026-01-01T00:00:00Z</LastModified></CopyObjectResult>`))
		}
	}))
	defer server.Close()
	client := awss3.NewFromConfig(aws.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("access", "secret", ""),
		HTTPClient:  server.Client(),
	}, func(o *awss3.Options) {
		o.BaseEndpoint = aws.String(server.URL)
		o.UsePathStyle = true
	})
	adapter := NewAdapter(client, "", "bucket")

	require.NoError(t, adapter.PublishObject(t.Context(), "bucket", ".staging/report-lease.xlsx", "report.xlsx"))
	require.NoError(t, adapter.DeleteObject(t.Context(), "bucket", ".staging/report-lease.xlsx"))
	require.Len(t, requests, 2)
	require.Equal(t, "PUT", requests[0].method)
	require.Equal(t, "/bucket/report.xlsx", requests[0].path)
	require.Contains(t, requests[0].copySource, "bucket")
	require.Contains(t, requests[0].copySource, ".staging")
	require.Empty(t, requests[0].tagging)
	require.Equal(t, "REPLACE", requests[0].taggingDirective)
	require.Equal(t, "DELETE", requests[1].method)
	require.Equal(t, "/bucket/.staging/report-lease.xlsx", requests[1].path)
}

func TestUploadObjectUsesManagerRetriesForNonSeekableStream(t *testing.T) {
	payload := []byte("streamed xlsx payload")
	var (
		mu       sync.Mutex
		attempts int
		bodies   [][]byte
		tagging  string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		mu.Lock()
		tagging = r.Header.Get("X-Amz-Tagging")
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
		"exports/run/unloads/.staging/report.xlsx",
		nonSeekableReader{reader: bytes.NewReader(payload)},
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)

	require.NoError(t, err)
	require.Equal(t, "exports/run/unloads/.staging/report.xlsx", key)
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, 2, attempts)
	require.Equal(t, payload, bodies[0])
	require.Equal(t, payload, bodies[1])
	require.Equal(t, stagingLifecycleTagKey+"="+stagingLifecycleTagValue, tagging)
}

// The upload timeout must not run while a streaming body waits for its first
// byte: an all-indicators workbook starts only once its sources are spooled.
func TestUploadTimeoutStartsWithTheFirstByte(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	client := awss3.NewFromConfig(aws.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("access", "secret", ""),
		HTTPClient:  server.Client(),
	}, func(o *awss3.Options) {
		o.BaseEndpoint = aws.String(server.URL)
		o.UsePathStyle = true
	})
	adapter := NewAdapter(client, "", "bucket")
	adapter.uploadTimeout = time.Second

	reader, writer := io.Pipe()
	go func() {
		time.Sleep(2 * adapter.uploadTimeout)
		_, _ = writer.Write([]byte("late workbook"))
		_ = writer.Close()
	}()

	_, err := adapter.UploadObject(t.Context(), "bucket", "report.xlsx", reader, "application/octet-stream")

	require.NoError(t, err)
}

func TestPublishIsBoundedLikeATransferNotAMetadataCall(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(200 * time.Millisecond)
		_, _ = io.WriteString(w, `<CopyObjectResult><ETag>"etag"</ETag></CopyObjectResult>`)
	}))
	defer server.Close()
	client := awss3.NewFromConfig(aws.Config{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("access", "secret", ""),
		HTTPClient:  server.Client(),
	}, func(o *awss3.Options) {
		o.BaseEndpoint = aws.String(server.URL)
		o.UsePathStyle = true
	})
	adapter := NewAdapter(client, "", "bucket")
	adapter.operationTimeout = 20 * time.Millisecond

	require.NoError(t, adapter.PublishObject(t.Context(), "bucket", ".staging/report.xlsx", "report.xlsx"))
}
