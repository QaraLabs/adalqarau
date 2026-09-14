package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testQueriesForTx(tx pgx.Tx) TransactionQueries {
	return db.New(tx)
}

func TestIsRetryableError_NilError(t *testing.T) {
	assert.False(t, IsRetryableError(nil))
}

func TestIsRetryableError_SerializationFailure(t *testing.T) {
	pgErr := &pgconn.PgError{
		Code: SerializationFailure,
	}
	assert.True(t, IsRetryableError(pgErr))
}

func TestIsRetryableError_DeadlockDetected(t *testing.T) {
	pgErr := &pgconn.PgError{
		Code: DeadlockDetected,
	}
	assert.True(t, IsRetryableError(pgErr))
}

func TestIsRetryableError_ConnectionException(t *testing.T) {
	pgErr := &pgconn.PgError{
		Code: ConnectionException,
	}
	assert.True(t, IsRetryableError(pgErr))
}

func TestIsRetryableError_ConnectionFailure(t *testing.T) {
	pgErr := &pgconn.PgError{
		Code: ConnectionFailure,
	}
	assert.True(t, IsRetryableError(pgErr))
}

func TestIsRetryableError_ConnectionDoesNotExist(t *testing.T) {
	pgErr := &pgconn.PgError{
		Code: ConnectionDoesNotExist,
	}
	assert.True(t, IsRetryableError(pgErr))
}

func TestIsRetryableError_SQLServerRejectedConnection(t *testing.T) {
	pgErr := &pgconn.PgError{
		Code: SQLServerRejectedConnection,
	}
	assert.True(t, IsRetryableError(pgErr))
}

func TestIsRetryableError_NonRetryablePgError(t *testing.T) {
	pgErr := &pgconn.PgError{
		Code: "23505", // Unique violation - not retryable
	}
	assert.False(t, IsRetryableError(pgErr))
}

func TestIsRetryableError_ContextDeadlineExceeded(t *testing.T) {
	assert.False(t, IsRetryableError(context.DeadlineExceeded))
}

func TestIsRetryableError_ContextCanceled(t *testing.T) {
	assert.False(t, IsRetryableError(context.Canceled))
}

func TestIsRetryableError_ConnectionErrorString(t *testing.T) {
	err := errors.New("connection refused")
	assert.True(t, IsRetryableError(err))
}

func TestIsRetryableError_NetworkErrorString(t *testing.T) {
	err := errors.New("network timeout occurred")
	assert.True(t, IsRetryableError(err))
}

func TestIsRetryableError_TimeoutErrorString(t *testing.T) {
	err := errors.New("operation timeout")
	assert.True(t, IsRetryableError(err))
}

func TestIsRetryableError_NonRetryableErrorString(t *testing.T) {
	err := errors.New("invalid input syntax")
	assert.False(t, IsRetryableError(err))
}

func TestIsRetryableError_CaseInsensitive(t *testing.T) {
	err := errors.New("CONNECTION lost")
	assert.True(t, IsRetryableError(err))
}

func TestIsRetryablePgError_AllRetryableCodes(t *testing.T) {
	retryableCodes := []string{
		SerializationFailure,
		DeadlockDetected,
		ConnectionException,
		ConnectionFailure,
		ConnectionDoesNotExist,
		SQLServerRejectedConnection,
	}

	for _, code := range retryableCodes {
		t.Run("Code_"+code, func(t *testing.T) {
			pgErr := &pgconn.PgError{Code: code}
			assert.True(t, isRetryablePgError(pgErr), "Code %s should be retryable", code)
		})
	}
}

func TestIsRetryablePgError_NonRetryableCodes(t *testing.T) {
	nonRetryableCodes := []string{
		"23505", // Unique violation
		"23503", // Foreign key violation
		"22P02", // Invalid text representation
		"42P01", // Undefined table
		"42703", // Undefined column
	}

	for _, code := range nonRetryableCodes {
		t.Run("Code_"+code, func(t *testing.T) {
			pgErr := &pgconn.PgError{Code: code}
			assert.False(t, isRetryablePgError(pgErr), "Code %s should not be retryable", code)
		})
	}
}

// Mock types for testing RetryTransaction

type mockPool struct {
	beginFunc func(context.Context) (pgx.Tx, error)
}

func (m *mockPool) Begin(ctx context.Context) (pgx.Tx, error) {
	return m.beginFunc(ctx)
}

type mockTx struct {
	execFunc     func(context.Context, string, ...any) (pgconn.CommandTag, error)
	commitFunc   func(context.Context) error
	rollbackFunc func(context.Context) error
}

func (m *mockTx) Begin(_ context.Context) (pgx.Tx, error) {
	return nil, errors.New("not implemented")
}

func (m *mockTx) Commit(ctx context.Context) error {
	if m.commitFunc != nil {
		return m.commitFunc(ctx)
	}
	return nil
}

func (m *mockTx) Rollback(ctx context.Context) error {
	if m.rollbackFunc != nil {
		return m.rollbackFunc(ctx)
	}
	return nil
}

func (m *mockTx) Exec(
	ctx context.Context,
	sql string,
	args ...any,
) (pgconn.CommandTag, error) {
	if m.execFunc != nil {
		return m.execFunc(ctx, sql, args...)
	}
	return pgconn.CommandTag{}, nil
}

func (m *mockTx) Query(_ context.Context, _ string, _ ...any) (pgx.Rows, error) {
	return nil, errors.New("not implemented")
}

func (m *mockTx) QueryRow(_ context.Context, _ string, _ ...any) pgx.Row {
	return nil
}

func (m *mockTx) CopyFrom(
	_ context.Context,
	_ pgx.Identifier,
	_ []string,
	_ pgx.CopyFromSource,
) (int64, error) {
	return 0, errors.New("not implemented")
}

func (m *mockTx) SendBatch(_ context.Context, _ *pgx.Batch) pgx.BatchResults {
	return nil
}

func (m *mockTx) LargeObjects() pgx.LargeObjects {
	return pgx.LargeObjects{}
}

func (m *mockTx) Prepare(_ context.Context, _, _ string) (*pgconn.StatementDescription, error) {
	return nil, errors.New("not implemented")
}

func (m *mockTx) Conn() *pgx.Conn {
	return nil
}

func TestRetryTransaction_Success(t *testing.T) {
	ctx := t.Context()

	tx := &mockTx{
		execFunc: func(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
			return pgconn.CommandTag{}, nil
		},
		commitFunc: func(_ context.Context) error {
			return nil
		},
	}

	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			return tx, nil
		},
	}

	operationCalled := false
	operation := func(_ pgx.Tx) error {
		operationCalled = true
		return nil
	}

	err := RetryTransaction(ctx, pool, testQueriesForTx, operation)

	require.NoError(t, err)
	assert.True(t, operationCalled)
}

func TestRetryTransaction_BeginError(t *testing.T) {
	ctx := t.Context()

	expectedErr := errors.New("begin failed")
	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			return nil, expectedErr
		},
	}

	operation := func(_ pgx.Tx) error {
		return nil
	}

	err := RetryTransaction(ctx, pool, testQueriesForTx, operation)

	require.Error(t, err)
}

func TestRetryTransaction_OperationError(t *testing.T) {
	ctx := t.Context()

	tx := &mockTx{
		execFunc: func(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
			return pgconn.CommandTag{}, nil
		},
		rollbackFunc: func(_ context.Context) error {
			return nil
		},
	}

	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			return tx, nil
		},
	}

	expectedErr := errors.New("operation failed")
	operation := func(_ pgx.Tx) error {
		return expectedErr
	}

	err := RetryTransaction(ctx, pool, testQueriesForTx, operation)

	require.Error(t, err)
}

func TestRetryTransaction_CommitError(t *testing.T) {
	ctx := t.Context()

	expectedErr := errors.New("commit failed")
	tx := &mockTx{
		execFunc: func(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
			return pgconn.CommandTag{}, nil
		},
		commitFunc: func(_ context.Context) error {
			return expectedErr
		},
		rollbackFunc: func(_ context.Context) error {
			return nil
		},
	}

	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			return tx, nil
		},
	}

	operation := func(_ pgx.Tx) error {
		return nil
	}

	err := RetryTransaction(ctx, pool, testQueriesForTx, operation)

	require.Error(t, err)
}

func TestRetryTransaction_RetryOnSerializationFailure(t *testing.T) {
	ctx := t.Context()

	attemptCount := 0
	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			attemptCount++
			tx := &mockTx{
				execFunc: func(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
					return pgconn.CommandTag{}, nil
				},
				commitFunc: func(_ context.Context) error {
					if attemptCount < 3 {
						return &pgconn.PgError{Code: SerializationFailure}
					}
					return nil
				},
				rollbackFunc: func(_ context.Context) error {
					return nil
				},
			}
			return tx, nil
		},
	}

	operation := func(_ pgx.Tx) error {
		return nil
	}

	err := RetryTransaction(ctx, pool, testQueriesForTx, operation)

	require.NoError(t, err)
	assert.Equal(t, 3, attemptCount)
}

func TestRetryTransaction_ExecError(t *testing.T) {
	ctx := t.Context()

	expectedErr := errors.New("exec failed")
	tx := &mockTx{
		execFunc: func(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
			return pgconn.CommandTag{}, expectedErr
		},
		rollbackFunc: func(_ context.Context) error {
			return nil
		},
	}

	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			return tx, nil
		},
	}

	operation := func(_ pgx.Tx) error {
		return nil
	}

	err := RetryTransaction(ctx, pool, testQueriesForTx, operation)

	require.Error(t, err)
}

func TestRetryTransaction_RollbackOnOperationError(t *testing.T) {
	ctx := t.Context()

	rollbackCalled := false
	tx := &mockTx{
		execFunc: func(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
			return pgconn.CommandTag{}, nil
		},
		rollbackFunc: func(_ context.Context) error {
			rollbackCalled = true
			return nil
		},
	}

	pool := &mockPool{
		beginFunc: func(_ context.Context) (pgx.Tx, error) {
			return tx, nil
		},
	}

	operation := func(_ pgx.Tx) error {
		return errors.New("operation error")
	}

	err := RetryTransaction(ctx, pool, testQueriesForTx, operation)

	require.Error(t, err)
	assert.True(t, rollbackCalled)
}

func TestRetryTransaction_RollbackOnPanic(t *testing.T) {
	rolledBack := false
	tx := &mockTx{
		rollbackFunc: func(context.Context) error {
			rolledBack = true
			return nil
		},
		commitFunc: func(context.Context) error {
			t.Fatal("must not commit a panicking operation")
			return nil
		},
	}
	pool := &mockPool{beginFunc: func(context.Context) (pgx.Tx, error) { return tx, nil }}

	require.PanicsWithValue(t, "operation panic", func() {
		_ = RetryTransaction(t.Context(), pool, testQueriesForTx, func(pgx.Tx) error {
			panic("operation panic")
		})
	})
	assert.True(t, rolledBack)
}
