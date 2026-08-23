package s3

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"
)

func TestRustFSPublishKeepsStagingLifecycleTagOffFinalObject(t *testing.T) {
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
	bucket := fmt.Sprintf("adalqarau-publish-%d", time.Now().UnixNano())
	_, err = client.CreateBucket(t.Context(), &awss3.CreateBucketInput{Bucket: aws.String(bucket)})
	require.NoError(t, err)
	stagingKey := ".staging/report.xlsx"
	finalKey := "report.xlsx"
	t.Cleanup(func() {
		_, _ = client.DeleteObject(context.Background(), &awss3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String(stagingKey)})
		_, _ = client.DeleteObject(context.Background(), &awss3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String(finalKey)})
		_, _ = client.DeleteBucket(context.Background(), &awss3.DeleteBucketInput{Bucket: aws.String(bucket)})
	})

	require.NoError(t, ensureStagingLifecycle(t.Context(), client, bucket, 1))
	_, err = client.PutObject(t.Context(), &awss3.PutObjectInput{
		Bucket:  aws.String(bucket),
		Key:     aws.String(stagingKey),
		Body:    bytes.NewReader([]byte("workbook")),
		Tagging: aws.String(stagingLifecycleTagKey + "=" + stagingLifecycleTagValue),
	})
	require.NoError(t, err)

	adapter := NewAdapter(client, endpoint, bucket)
	stagingTags, err := client.GetObjectTagging(t.Context(), &awss3.GetObjectTaggingInput{Bucket: aws.String(bucket), Key: aws.String(stagingKey)})
	require.NoError(t, err)
	require.Len(t, stagingTags.TagSet, 1)
	require.Equal(t, stagingLifecycleTagKey, aws.ToString(stagingTags.TagSet[0].Key))
	require.Equal(t, stagingLifecycleTagValue, aws.ToString(stagingTags.TagSet[0].Value))
	require.NoError(t, adapter.PublishObject(t.Context(), bucket, stagingKey, finalKey))
	require.NoError(t, adapter.DeleteObject(t.Context(), bucket, stagingKey))

	finalTags, err := client.GetObjectTagging(t.Context(), &awss3.GetObjectTaggingInput{Bucket: aws.String(bucket), Key: aws.String(finalKey)})
	require.NoError(t, err)
	require.Empty(t, finalTags.TagSet)
	object, err := client.GetObject(t.Context(), &awss3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(finalKey)})
	require.NoError(t, err)
	body, err := io.ReadAll(object.Body)
	require.NoError(t, err)
	require.NoError(t, object.Body.Close())
	require.Equal(t, "workbook", string(body))

	lifecycle, err := client.GetBucketLifecycleConfiguration(t.Context(), &awss3.GetBucketLifecycleConfigurationInput{Bucket: aws.String(bucket)})
	require.NoError(t, err)
	var hasStagingTagRule bool
	for _, rule := range lifecycle.Rules {
		hasStagingTagRule = hasStagingTagRule || aws.ToString(rule.ID) == stagingTagLifecycleRuleID
	}
	require.True(t, hasStagingTagRule)
	_, err = client.HeadObject(t.Context(), &awss3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(finalKey)})
	require.NoError(t, err)
	_, err = client.HeadObject(t.Context(), &awss3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(stagingKey)})
	require.Error(t, err)
	require.True(t, strings.Contains(strings.ToLower(err.Error()), "not found") || strings.Contains(err.Error(), "404"))
}
