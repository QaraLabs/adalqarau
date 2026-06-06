package contract

import (
	"context"
	"fmt"
	"strconv"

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
