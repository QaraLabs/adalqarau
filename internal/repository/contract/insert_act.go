package contract

import (
	"context"
	"strconv"

	"github.com/DACA-Project/daca-api/internal/model/contract"
)

func (r *Repository) InsertAct(ctx context.Context, contractID int64, act contract.Act) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO acts (contract_id, type_act)
		VALUES ($1, $2)
		ON CONFLICT (contract_id, type_act) DO NOTHING
	`, contractID, strconv.Itoa(int(act.TypeAct)))
	return err
}
