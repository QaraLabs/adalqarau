package unloadexcel

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateFileName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		indicatorName string
		id            int64
		secretKey     string
		wantPrefix    string
		wantErr       bool
	}{
		{
			name:          "contract diff indicator",
			indicatorName: "contract_diff",
			id:            123,
			secretKey:     "test-secret",
			wantPrefix:    "contract_diff_123_",
			wantErr:       false,
		},
		{
			name:          "dumping contracts indicator",
			indicatorName: "dumping_contracts",
			id:            456,
			secretKey:     "another-secret",
			wantPrefix:    "dumping_contracts_456_",
			wantErr:       false,
		},
		{
			name:          "large ID",
			indicatorName: "pairs",
			id:            9999999999,
			secretKey:     "secret",
			wantPrefix:    "pairs_9999999999_",
			wantErr:       false,
		},
		{
			name:          "zero ID",
			indicatorName: "test",
			id:            0,
			secretKey:     "secret",
			wantPrefix:    "test_0_",
			wantErr:       false,
		},
		{
			name:          "empty secret key returns error",
			indicatorName: "test",
			id:            1,
			secretKey:     "",
			wantPrefix:    "",
			wantErr:       true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fileName, err := generateFileName(tc.indicatorName, tc.id, tc.secretKey)

			if tc.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, fileName, "filename should not be empty")
			assert.Contains(t, fileName, tc.wantPrefix)
			assert.Contains(t, fileName, ".xlsx")
		})
	}
}

func TestGenerateFileName_ConsistentOutput(t *testing.T) {
	t.Parallel()

	// Same inputs should produce same outputs
	fileName1, err1 := generateFileName("test", 123, "secret")
	require.NoError(t, err1)

	fileName2, err2 := generateFileName("test", 123, "secret")
	require.NoError(t, err2)

	assert.Equal(t, fileName1, fileName2)
}

func TestGenerateFileName_DifferentSecrets(t *testing.T) {
	t.Parallel()

	// Different secrets should produce different file names
	fileName1, err1 := generateFileName("test", 123, "secret1")
	require.NoError(t, err1)

	fileName2, err2 := generateFileName("test", 123, "secret2")
	require.NoError(t, err2)

	assert.NotEqual(t, fileName1, fileName2)
}

func TestProcessUnloadRequests_NoRowsError(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)

	// Return pgx.ErrNoRows to indicate no pending requests
	repo.ClaimNextUnloadRequestMock.Expect(minimock.AnyContext).
		Return(export.Unload{}, pgx.ErrNoRows)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	)

	err := service.ProcessUnloadRequests(t.Context())

	require.NoError(t, err)
}

func TestProcessUnloadRequests_RepositoryError(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)

	expectedErr := errors.New("database connection failed")
	repo.ClaimNextUnloadRequestMock.Expect(minimock.AnyContext).Return(export.Unload{}, expectedErr)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	)

	err := service.ProcessUnloadRequests(t.Context())

	require.Error(t, err)
	assert.ErrorIs(t, err, expectedErr)
}

func TestProcessUnloadRequests_UnknownIndicator(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)

	callCount := 0
	repo.ClaimNextUnloadRequestMock.Set(func(_ context.Context) (export.Unload, error) {
		callCount++
		if callCount == 1 {
			return export.Unload{
				ID:        1,
				Indicator: export.IndicatorUnknown,
			}, nil
		}
		return export.Unload{}, pgx.ErrNoRows
	})

	repo.UpdateUnloadStatusMock.Return(nil)
	telegram.NotifyUserUnloadCompletedMock.Return(nil)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	)

	count, err := service.ProcessUnloadRequestsOnce(t.Context())

	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestProcessUnloadRequests_CountFromErrors(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)

	callCount := 0
	repo.ClaimNextUnloadRequestMock.Set(func(_ context.Context) (export.Unload, error) {
		callCount++
		if callCount == 1 {
			return export.Unload{
				ID:        1,
				Indicator: export.IndicatorUnknown,
			}, nil
		}
		return export.Unload{}, pgx.ErrNoRows
	})
	repo.UpdateUnloadStatusMock.Return(nil)
	telegram.NotifyUserUnloadCompletedMock.Return(nil)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	)

	count, err := service.ProcessUnloadRequestsOnce(t.Context())

	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestProcessUnloadRequests_OldMethodCompat(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	s3Mock := mocks.NewS3Mock(mc)

	repo.ClaimNextUnloadRequestMock.Expect(minimock.AnyContext).
		Return(export.Unload{}, pgx.ErrNoRows)

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		config.Minio{},
		telegram,
		"test-secret",
	)

	err := service.ProcessUnloadRequests(t.Context())

	require.NoError(t, err)
}

func TestService_Fields(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	repo := mocks.NewRepositoryMock(mc)
	s3Mock := mocks.NewS3Mock(mc)
	telegram := mocks.NewTelegramServiceMock(mc)
	minio := config.Minio{
		Endpoint:  "localhost:9000",
		Bucket:    "test-bucket",
		AccessKey: "access",
		SecretKey: "secret",
	}
	secretKey := "file-secret"

	service := NewUnloadExcelService(
		repo,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		s3Mock,
		minio,
		telegram,
		secretKey,
	)

	assert.NotNil(t, service.repo)
	assert.NotNil(t, service.s3)
	assert.NotNil(t, service.telegram)
	assert.Equal(t, minio, service.minio)
	assert.Equal(t, secretKey, service.secretKey)
}
