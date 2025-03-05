package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) UpdateProblematicContract(ctx context.Context, updateRequest models.UpdateRequest) error {
	queryBuilder := sq.Update("problematic_contracts").
		Set("status", updateRequest.IndicatorStatus).
		Set("reason", updateRequest.Reason).
		Where(sq.Eq{"id": updateRequest.ID})

	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}
