package repository

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
	"github.com/lib/pq"
)

func (r *Repository) InsertProblematicContract(ctx context.Context, contract models.ProblematicContract) error {
	query := `
        INSERT INTO problematic_contracts (
            id,
            contract_number_sys,
            crdate,
            pay_date,
            act_types
        ) VALUES ($1, $2, $3, $4, $5)
        ON CONFLICT (id) DO NOTHING;
    `

	_, err := r.db.ExecContext(ctx, query,
		contract.ID,
		contract.ContractNumberSys,
		contract.CrDate,
		contract.PayDate,
		pq.Array(contract.ActTypes),
	)
	return err
}
