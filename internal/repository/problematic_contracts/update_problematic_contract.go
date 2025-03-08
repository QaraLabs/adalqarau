package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/Masterminds/squirrel"
)

func (r *Repository) UpdateProblematicContract(ctx context.Context, updateRequest models.UpdateRequest) error {
	queryBuilder := squirrel.Update("problematic_contracts").
		Set("status", updateRequest.IndicatorStatus).
		Set("reason", updateRequest.Reason).
		Where(squirrel.Eq{"id": updateRequest.ID})

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx, query, args...)
	return err
}
