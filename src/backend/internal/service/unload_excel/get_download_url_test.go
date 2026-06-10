package unloadexcel_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	unload_excel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_GetDownloadURL(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx      context.Context
		unloadID int64
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) *mocks.RepositoryMock
		wantURL string
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful URL retrieval",
			args: args{
				ctx:      t.Context(),
				unloadID: 123,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetDownloadURLMock.Expect(minimock.AnyContext, int64(123)).
					Return("https://s3.example.com/bucket/file123.xlsx", nil)
				return repo
			},
			wantURL: "https://s3.example.com/bucket/file123.xlsx",
			wantErr: assert.NoError,
		},
		{
			name: "repository error - database connection failure",
			args: args{
				ctx:      t.Context(),
				unloadID: 456,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetDownloadURLMock.Expect(minimock.AnyContext, int64(456)).
					Return("", errors.New("database connection failed"))
				return repo
			},
			wantURL: "",
			wantErr: assert.Error,
		},
		{
			name: "invalid unload ID - not found",
			args: args{
				ctx:      t.Context(),
				unloadID: 999,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetDownloadURLMock.Expect(minimock.AnyContext, int64(999)).
					Return("", errors.New("unload not found"))
				return repo
			},
			wantURL: "",
			wantErr: assert.Error,
		},
		{
			name: "invalid unload ID - negative value",
			args: args{
				ctx:      t.Context(),
				unloadID: -1,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetDownloadURLMock.Expect(minimock.AnyContext, int64(-1)).
					Return("", errors.New("invalid unload ID"))
				return repo
			},
			wantURL: "",
			wantErr: assert.Error,
		},
		{
			name: "unload ID zero - edge case",
			args: args{
				ctx:      t.Context(),
				unloadID: 0,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetDownloadURLMock.Expect(minimock.AnyContext, int64(0)).
					Return("", errors.New("invalid unload ID"))
				return repo
			},
			wantURL: "",
			wantErr: assert.Error,
		},
		{
			name: "successful URL retrieval with special characters in URL",
			args: args{
				ctx:      t.Context(),
				unloadID: 789,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetDownloadURLMock.Expect(minimock.AnyContext, int64(789)).
					Return("https://s3.example.com/bucket/file%20with%20spaces.xlsx?token=abc123", nil)
				return repo
			},
			wantURL: "https://s3.example.com/bucket/file%20with%20spaces.xlsx?token=abc123",
			wantErr: assert.NoError,
		},
		{
			name: "repository returns empty URL without error",
			args: args{
				ctx:      t.Context(),
				unloadID: 111,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetDownloadURLMock.Expect(minimock.AnyContext, int64(111)).
					Return("", nil)
				return repo
			},
			wantURL: "",
			wantErr: assert.NoError,
		},
		{
			name: "large unload ID",
			args: args{
				ctx:      t.Context(),
				unloadID: 9223372036854775807, // max int64
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetDownloadURLMock.Expect(minimock.AnyContext, int64(9223372036854775807)).
					Return("https://s3.example.com/bucket/file-max.xlsx", nil)
				return repo
			},
			wantURL: "https://s3.example.com/bucket/file-max.xlsx",
			wantErr: assert.NoError,
		},
		{
			name: "repository timeout error",
			args: args{
				ctx:      t.Context(),
				unloadID: 555,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetDownloadURLMock.Expect(minimock.AnyContext, int64(555)).
					Return("", errors.New("context deadline exceeded"))
				return repo
			},
			wantURL: "",
			wantErr: assert.Error,
		},
		{
			name: "repository constraint violation error",
			args: args{
				ctx:      t.Context(),
				unloadID: 666,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetDownloadURLMock.Expect(minimock.AnyContext, int64(666)).
					Return("", errors.New("constraint violation"))
				return repo
			},
			wantURL: "",
			wantErr: assert.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)

			// Create service with minimal dependencies
			// Since we're only testing GetDownloadURL, we can pass nil for unused dependencies
			service := unload_excel.NewUnloadExcelService(
				repo,
				nil,            // contractDiff
				nil,            // customerSupplierPair
				nil,            // problematicContracts
				nil,            // dumpingContracts
				nil,            // minimalDumpingContracts
				nil,            // frequentCobidders
				nil,            // anomalousPrices
				nil,            // contractFragmentation
				nil,            // suspiciousContracts
				nil,            // contract
				nil,            // s3
				config.Minio{}, // minio config
				nil,            // telegram
				"",             // secretKey
			)

			gotURL, err := service.GetDownloadURL(tt.args.ctx, tt.args.unloadID)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantURL, gotURL)
		})
	}
}

func TestService_GetDownloadURL_ContextCancellation(t *testing.T) {
	t.Parallel()

	t.Run("respects context cancellation", func(t *testing.T) {
		t.Parallel()

		mc := minimock.NewController(t)
		repo := mocks.NewRepositoryMock(mc)

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		// When context is cancelled, repository might return context.Canceled error
		repo.GetDownloadURLMock.Expect(ctx, int64(123)).
			Return("", context.Canceled)

		service := unload_excel.NewUnloadExcelService(
			repo,
			nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, config.Minio{}, nil, "",
		)

		gotURL, err := service.GetDownloadURL(ctx, 123)

		require.Error(t, err)
		assert.Empty(t, gotURL)
		assert.ErrorIs(t, err, context.Canceled)
	})
}

func TestService_GetDownloadURL_MultipleCalls(t *testing.T) {
	t.Parallel()

	t.Run("multiple successful calls with different IDs", func(t *testing.T) {
		t.Parallel()

		mc := minimock.NewController(t)
		repo := mocks.NewRepositoryMock(mc)

		// Setup expectations for multiple calls
		repo.GetDownloadURLMock.Set(func(_ context.Context, unloadID int64) (string, error) {
			switch unloadID {
			case 1:
				return "https://s3.example.com/file1.xlsx", nil
			case 2:
				return "https://s3.example.com/file2.xlsx", nil
			case 3:
				return "https://s3.example.com/file3.xlsx", nil
			default:
				return "", errors.New("unexpected unload ID")
			}
		})

		service := unload_excel.NewUnloadExcelService(
			repo,
			nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, config.Minio{}, nil, "",
		)

		// Call multiple times
		url1, err1 := service.GetDownloadURL(t.Context(), 1)
		require.NoError(t, err1)
		assert.Equal(t, "https://s3.example.com/file1.xlsx", url1)

		url2, err2 := service.GetDownloadURL(t.Context(), 2)
		require.NoError(t, err2)
		assert.Equal(t, "https://s3.example.com/file2.xlsx", url2)

		url3, err3 := service.GetDownloadURL(t.Context(), 3)
		require.NoError(t, err3)
		assert.Equal(t, "https://s3.example.com/file3.xlsx", url3)
	})
}
