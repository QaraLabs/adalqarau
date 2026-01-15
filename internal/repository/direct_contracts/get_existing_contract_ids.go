package direct_contracts

import (
	"context"

	"github.com/Masterminds/squirrel"
)

func (r *Repository) GetExistingContractIDs(
	ctx context.Context,
	ids []int64,
) (map[int64]struct{}, error) {
	existing := make(map[int64]struct{})
	if len(ids) == 0 {
		return existing, nil
	}

	queryBuilder := squirrel.
		Select("id").
		From("contracts").
		Where(squirrel.Eq{"id": ids})

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		if scanErr := rows.Scan(&id); scanErr != nil {
			return nil, scanErr
		}
		existing[id] = struct{}{}
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, rowsErr
	}

	return existing, nil
}
