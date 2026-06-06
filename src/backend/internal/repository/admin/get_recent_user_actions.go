package admin

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
)

// UserAction represents a user action record from indicator_events table.
type UserAction struct {
	ID          int64
	Login       string
	FullName    string
	Indicator   int32
	IndicatorID int64
	Status      int32
	Reason      *string
	CreatedAt   time.Time
	IsLatest    bool
}

// UserActionsFilter contains filter parameters for querying user actions.
type UserActionsFilter struct {
	Login  string
	Limit  int32
	Offset int32
}

// GetRecentUserActions returns a paginated list of user actions.
func (r *Repository) GetRecentUserActions(
	ctx context.Context,
	filter UserActionsFilter,
) ([]UserAction, int64, error) {
	const op = "admin.Repository.GetRecentUserActions"

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	// Build the main query with join to users table and is_latest calculation
	query := psql.Select(
		"ie.id",
		"ie.login",
		"COALESCE(u.name, ie.login) AS full_name",
		"ie.indicator",
		"ie.indicator_id",
		"ie.status",
		"ie.reason",
		"ie.created_at",
		"ie.id = (SELECT MAX(ie2.id) FROM indicator_events ie2 WHERE ie2.indicator = ie.indicator AND ie2.indicator_id = ie.indicator_id) AS is_latest",
	).
		From("indicator_events ie").
		LeftJoin("users u ON ie.login = u.username").
		OrderBy("ie.created_at DESC")

	// Apply login filter if provided
	if filter.Login != "" {
		query = query.Where(sq.Or{
			sq.ILike{"ie.login": "%" + filter.Login + "%"},
			sq.ILike{"u.name": "%" + filter.Login + "%"},
		})
	}

	// Apply pagination
	if filter.Limit > 0 {
		query = query.Limit(uint64(filter.Limit))
	}
	if filter.Offset > 0 {
		query = query.Offset(uint64(filter.Offset))
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: execute query: %w", op, err)
	}
	defer rows.Close()

	var actions []UserAction
	for rows.Next() {
		var action UserAction
		if scanErr := rows.Scan(
			&action.ID,
			&action.Login,
			&action.FullName,
			&action.Indicator,
			&action.IndicatorID,
			&action.Status,
			&action.Reason,
			&action.CreatedAt,
			&action.IsLatest,
		); scanErr != nil {
			return nil, 0, fmt.Errorf("%s: scan row: %w", op, scanErr)
		}
		actions = append(actions, action)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, 0, fmt.Errorf("%s: iterate rows: %w", op, rowsErr)
	}

	// Get total count
	total, err := r.getRecentUserActionsCount(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: get count: %w", op, err)
	}

	return actions, total, nil
}

// getRecentUserActionsCount returns the total count of user actions matching the filter.
func (r *Repository) getRecentUserActionsCount(
	ctx context.Context,
	filter UserActionsFilter,
) (int64, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.Select("COUNT(*)").
		From("indicator_events ie").
		LeftJoin("users u ON ie.login = u.username")

	if filter.Login != "" {
		query = query.Where(sq.Or{
			sq.ILike{"ie.login": "%" + filter.Login + "%"},
			sq.ILike{"u.name": "%" + filter.Login + "%"},
		})
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return 0, err
	}

	var count int64
	err = r.pool.QueryRow(ctx, sql, args...).Scan(&count)
	return count, err
}
