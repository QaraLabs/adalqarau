package exports

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type txSource interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Store struct {
	txSource     txSource
	queries      Queries
	queriesForTx func(pgx.Tx) Queries
}

const maxUnloadDiagnosticLength = 4096

func boundUnloadDiagnostic(diagnostic string) string {
	if len(diagnostic) <= maxUnloadDiagnosticLength {
		return diagnostic
	}

	length := maxUnloadDiagnosticLength
	for length > 0 && !utf8.ValidString(diagnostic[:length]) {
		length--
	}
	return diagnostic[:length]
}

func noPendingWork(action string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", action, export.ErrNoPendingWork)
	}
	return fmt.Errorf("%s: %w", action, err)
}

// Scheduler adds work to the transaction that records why it is due, so the two
// commit together. It is a Queue method bound to the work it schedules.
type Scheduler func(ctx context.Context, tx pgx.Tx, unloadID int64) error

// inTx runs work in one transaction and commits it.
func (r *Store) inTx(ctx context.Context, work func(Queries, pgx.Tx) error) error {
	tx, err := r.txSource.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	if err = work(r.queriesForTx(tx), tx); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// matched reports whether a fenced update found its row. No row means the
// fence held: the row is not, or no longer, in the state the caller expected.
func matched(action string, err error) (bool, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("%s: %w", action, err)
	}
	return true, nil
}

func NewStore(
	txSource txSource,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
) *Store {
	return &Store{txSource: txSource, queries: queries, queriesForTx: queriesForTx}
}

func unloadFromDB(
	id int64,
	requestJSON []byte,
	status int32,
	url string,
	author string,
	createdAt pgtype.Timestamp,
	updatedAt pgtype.Timestamp,
	indicator int32,
	outputBucket, outputKey *string,
	outputExpiresAt pgtype.Timestamptz,
) (export.Unload, error) {
	unload := export.Unload{
		ID:        id,
		Status:    export.Status(status),
		URL:       url,
		Author:    author,
		CreatedAt: createdAt.Time,
		UpdatedAt: updatedAt.Time,
		Indicator: export.Indicator(indicator),
	}
	if outputBucket != nil {
		unload.OutputBucket = *outputBucket
	}
	if outputKey != nil {
		unload.OutputKey = *outputKey
	}
	if outputExpiresAt.Valid {
		unload.OutputExpiresAt = &outputExpiresAt.Time
	}

	if err := unload.FromRequestJSONB(requestJSON); err != nil {
		return export.Unload{}, fmt.Errorf("parse unload request JSONB: %w", err)
	}

	return unload, nil
}
