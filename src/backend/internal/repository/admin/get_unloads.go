package admin

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
)

type UnloadsFilter struct {
	Author string
	Limit  int32
	Offset int32
}

func (r *Repository) GetUnloads(
	ctx context.Context,
	filter UnloadsFilter,
) ([]Unload, error) {
	const op = "admin.Repository.GetUnloads"

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.
		Select("id", "author", "status", "indicator", "url", "created_at", "updated_at").
		From("unload_requests").
		OrderBy("created_at DESC")

	if filter.Author != "" {
		query = query.Where(sq.ILike{"author": "%" + filter.Author + "%"})
	}

	if filter.Limit > 0 {
		query = query.Limit(uint64(filter.Limit))
	}
	if filter.Offset > 0 {
		query = query.Offset(uint64(filter.Offset))
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: execute query: %w", op, err)
	}
	defer rows.Close()

	unloads := make([]Unload, 0)
	for rows.Next() {
		var unload Unload
		if scanErr := rows.Scan(
			&unload.ID,
			&unload.Author,
			&unload.Status,
			&unload.Indicator,
			&unload.URL,
			&unload.CreatedAt,
			&unload.UpdatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("%s: scan row: %w", op, scanErr)
		}
		unloads = append(unloads, unload)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("%s: iterate rows: %w", op, rowsErr)
	}

	return unloads, nil
}

func (r *Repository) CountUnloads(ctx context.Context, filter UnloadsFilter) (int64, error) {
	const op = "admin.Repository.CountUnloads"

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.Select("COUNT(*)").From("unload_requests")
	if filter.Author != "" {
		query = query.Where(sq.ILike{"author": "%" + filter.Author + "%"})
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: build query: %w", op, err)
	}

	var count int64
	if err = r.pool.QueryRow(ctx, sql, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("%s: execute query: %w", op, err)
	}

	return count, nil
}
