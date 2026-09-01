package s3

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"
)

func TestPresignFileDownloadUsesPublicOriginAndExpiry(t *testing.T) {
	client := awss3.New(awss3.Options{
		BaseEndpoint: aws.String("http://rustfs:9000"),
		Region:       "us-east-1",
		Credentials:  credentials.NewStaticCredentialsProvider("access", "secret", ""),
		UsePathStyle: true,
	})
	adapter := NewAdapter(client, "https://files.example.com", "exports")

	rawURL, err := adapter.PresignFileDownload(t.Context(), "exports", "reports/report.docx", 24*time.Hour)

	require.NoError(t, err)
	parsed, err := url.Parse(rawURL)
	require.NoError(t, err)
	require.Equal(t, "files.example.com", parsed.Host)
	require.Equal(t, "/exports/reports/report.docx", parsed.Path)
	require.Equal(t, "86400", parsed.Query().Get("X-Amz-Expires"))
	require.NotEmpty(t, parsed.Query().Get("X-Amz-Signature"))
}

func TestPresignFileDownloadRequiresConfiguredPublicOrigin(t *testing.T) {
	client := awss3.New(awss3.Options{
		Region:      "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider("access", "secret", ""),
	})
	adapter := NewAdapter(client, "", "exports")

	_, err := adapter.PresignFileDownload(context.Background(), "exports", "file.xlsx", time.Hour)

	require.ErrorContains(t, err, "public URL")
}
