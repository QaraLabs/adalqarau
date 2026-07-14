package repository

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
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

const UnloadCreatedNotifyChannel = "unload_requests_created"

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

	if err := unload.FromRequestJSONB(requestJSON); err != nil {
		return export.Unload{}, fmt.Errorf("parse unload request JSONB: %w", err)
	}

	return unload, nil
}
