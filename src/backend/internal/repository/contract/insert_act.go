package contract

import (
	"context"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) InsertAct(ctx context.Context, contractID int64, act contract.Act) error {
	return r.queries.InsertAct(ctx, db.InsertActParams{
		ContractID: contractID,
		TypeAct:    strconv.Itoa(int(act.TypeAct)),
	})
}

func (r *Repository) InsertActTx(
	ctx context.Context,
	tx pgx.Tx,
	contractID int64,
	act contract.Act,
) error {
	return r.queries.WithTx(tx).InsertAct(ctx, db.InsertActParams{
		ContractID: contractID,
		TypeAct:    strconv.Itoa(int(act.TypeAct)),
	})
}
