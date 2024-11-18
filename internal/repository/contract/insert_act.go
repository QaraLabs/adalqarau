package contract

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (r *ContractRepository) InsertAct(ctx context.Context, contractID int64, act models.Act) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO acts (contract_id, type_act)
		VALUES ($1, $2)
		ON CONFLICT (contract_id, type_act) DO NOTHING
	`, contractID, act.TypeAct)
	return err
}
