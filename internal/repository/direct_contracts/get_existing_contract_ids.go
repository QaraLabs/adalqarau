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
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		existing[id] = struct{}{}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return existing, nil
}
