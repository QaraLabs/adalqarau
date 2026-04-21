package contract

import (
	"context"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) InsertAct(ctx context.Context, contractID int64, act contract.Act) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO acts (contract_id, type_act)
		VALUES ($1, $2)
		ON CONFLICT (contract_id, type_act) DO NOTHING
	`, contractID, strconv.Itoa(int(act.TypeAct)))
	return err
}

// InsertActTx inserts act within an existing transaction.
func (r *Repository) InsertActTx(
	ctx context.Context,
	tx pgx.Tx,
	contractID int64,
	act contract.Act,
) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO acts (contract_id, type_act)
		VALUES ($1, $2)
		ON CONFLICT (contract_id, type_act) DO NOTHING
	`, contractID, strconv.Itoa(int(act.TypeAct)))
	return err
}
