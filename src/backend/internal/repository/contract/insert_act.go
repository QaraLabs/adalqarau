package contract

import (
	"context"
	"fmt"
	"strconv"

	"github.com/Masterminds/squirrel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) InsertAct(ctx context.Context, contractID int64, act contract.Act) error {
	const op = "contract.Repository.InsertAct"

	err := r.queries.InsertAct(ctx, db.InsertActParams{
		ContractID: contractID,
		TypeAct:    strconv.Itoa(int(act.TypeAct)),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) InsertActTx(
	ctx context.Context,
	tx pgx.Tx,
	contractID int64,
	act contract.Act,
) error {
	const op = "contract.Repository.InsertActTx"

	err := r.queries.WithTx(tx).InsertAct(ctx, db.InsertActParams{
		ContractID: contractID,
		TypeAct:    strconv.Itoa(int(act.TypeAct)),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) InsertActsTx(
	ctx context.Context,
	tx pgx.Tx,
	contracts []contract.Contract,
) error {
	const op = "contract.Repository.InsertActsTx"

	insertBuilder := squirrel.Insert("acts").Columns("contract_id", "type_act")
	hasValues := false
	for _, contractEl := range contracts {
		for _, act := range contractEl.Acts {
			insertBuilder = insertBuilder.Values(contractEl.ID, strconv.Itoa(int(act.TypeAct)))
			hasValues = true
		}
	}
	if !hasValues {
		return nil
	}

	insertBuilder = insertBuilder.Suffix("ON CONFLICT (contract_id, type_act) DO NOTHING")
	query, args, err := insertBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if _, err = tx.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
