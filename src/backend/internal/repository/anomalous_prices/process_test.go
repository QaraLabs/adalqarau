package anomalousprices

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepositoryProcessRetriesWholeTransaction(t *testing.T) {
	t.Parallel()

	var transactions []*processTx
	source := processTxSource{begin: func(context.Context) (pgx.Tx, error) {
		tx := &processTx{failProcess: len(transactions) < 2}
		transactions = append(transactions, tx)
		return tx, nil
	}}
	repository := NewRepository(nil, source, func(tx pgx.Tx) Queries { return db.New(tx) })
	year := 2024

	err := repository.Process(t.Context(), 40, 100_000, &year)
	require.NoError(t, err)
	require.Len(t, transactions, 3)

	for i, tx := range transactions {
		assert.Equal(t, 1, tx.timeoutCalls)
		assert.Equal(t, 1, tx.processCalls)
		assert.True(t, tx.rollbackCalled)
		assert.Equal(t, i == 2, tx.commitCalled)
	}
}

type processTxSource struct {
	begin func(context.Context) (pgx.Tx, error)
}

func (s processTxSource) Begin(ctx context.Context) (pgx.Tx, error) {
	return s.begin(ctx)
}

type processTx struct {
	failProcess    bool
	timeoutCalls   int
	processCalls   int
	commitCalled   bool
	rollbackCalled bool
}

func (tx *processTx) Begin(context.Context) (pgx.Tx, error) {
	return nil, errors.New("not implemented")
}

func (tx *processTx) Commit(context.Context) error {
	tx.commitCalled = true
	return nil
}

func (tx *processTx) Rollback(context.Context) error {
	tx.rollbackCalled = true
	return nil
}

func (tx *processTx) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	switch {
	case strings.Contains(sql, "set_config('statement_timeout'"):
		tx.timeoutCalls++
	case strings.Contains(sql, "indicators.process_anomalous_prices"):
		tx.processCalls++
		if tx.failProcess {
			return pgconn.CommandTag{}, errors.New("retryable processing failure")
		}
	}
	return pgconn.CommandTag{}, nil
}

func (*processTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("not implemented")
}

func (*processTx) QueryRow(context.Context, string, ...any) pgx.Row { return nil }

func (*processTx) CopyFrom(context.Context, pgx.Identifier, []string, pgx.CopyFromSource) (int64, error) {
	return 0, errors.New("not implemented")
}

func (*processTx) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults { return nil }
func (*processTx) LargeObjects() pgx.LargeObjects                         { return pgx.LargeObjects{} }

func (*processTx) Prepare(context.Context, string, string) (*pgconn.StatementDescription, error) {
	return nil, errors.New("not implemented")
}

func (*processTx) Conn() *pgx.Conn { return nil }
