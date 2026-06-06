package repository

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Begin(ctx context.Context) (pgx.Tx, error)
}

var _ querier = (*pgxpool.Pool)(nil)

type Repository struct {
	pool    querier
	queries *db.Queries
}

const UnloadCreatedNotifyChannel = "unload_requests_created"

func NewUnloadExcelRepository(pool querier) *Repository {
	return &Repository{pool: pool, queries: db.New(pool)}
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
