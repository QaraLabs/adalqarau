package repository

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type txSource interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Repository struct {
	txSource     txSource
	queries      Queries
	queriesForTx func(pgx.Tx) Queries
}

const (
	UnloadCreatedNotifyChannel = "unload_requests_created"
	maxUnloadDiagnosticLength  = 4096
)

func accessE2ERunID(scope export.AccessScope) *string {
	if scope.E2ERunID == "" {
		return nil
	}
	return &scope.E2ERunID
}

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

func noPendingWork(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", op, export.ErrNoPendingWork)
	}
	return fmt.Errorf("%s: %w", op, err)
}

func NewUnloadExcelRepository(
	txSource txSource,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
) *Repository {
	return &Repository{txSource: txSource, queries: queries, queriesForTx: queriesForTx}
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
	createdByUserID *int32,
	e2eRunID pgtype.UUID,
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
	if createdByUserID != nil {
		unload.CreatedByUserID = *createdByUserID
	}
	if e2eRunID.Valid {
		if createdByUserID == nil {
			return export.Unload{}, fmt.Errorf("e2e unload provenance has no principal")
		}
		unload.E2ERunID = uuid.UUID(e2eRunID.Bytes).String()
	}

	if err := unload.FromRequestJSONB(requestJSON); err != nil {
		return export.Unload{}, fmt.Errorf("parse unload request JSONB: %w", err)
	}

	return unload, nil
}
