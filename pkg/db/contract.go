package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/RomanVassilchenko/DACA/models"
)

type ContractRepository struct {
	db *sql.DB
}

func NewContractRepository(db *sql.DB) *ContractRepository {
	return &ContractRepository{db: db}
}

func (r *ContractRepository) InsertContracts(ctx context.Context, contracts []models.Contract) error {
	if len(contracts) == 0 {
		return nil
	}

	// Construct the SQL query
	query := `
        INSERT INTO contracts (id, contract_sum, contract_sum_wnds, fakt_sum, fakt_sum_wnds, root_id, parent_id)
        VALUES %s
        ON CONFLICT (id) DO UPDATE SET
            contract_sum = EXCLUDED.contract_sum,
            contract_sum_wnds = EXCLUDED.contract_sum_wnds,
            fakt_sum = EXCLUDED.fakt_sum,
            fakt_sum_wnds = EXCLUDED.fakt_sum_wnds,
            root_id = EXCLUDED.root_id,
            parent_id = EXCLUDED.parent_id;
    `

	// Build the VALUES part of the query
	valueStrings := make([]string, 0, len(contracts))
	valueArgs := make([]interface{}, 0, len(contracts)*7)

	for i, contract := range contracts {
		valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d)",
			i*7+1, i*7+2, i*7+3, i*7+4, i*7+5, i*7+6, i*7+7))

		valueArgs = append(valueArgs,
			contract.ID,
			contract.ContractSum,
			contract.ContractSumWnds,
			contract.FaktSum,
			contract.FaktSumWnds,
			contract.RootID,
			contract.ParentID,
		)
	}

	// Final query with placeholders
	fullQuery := fmt.Sprintf(query, strings.Join(valueStrings, ", "))

	// Execute the query
	_, err := r.db.ExecContext(ctx, fullQuery, valueArgs...)
	return err
}

// FetchContractsWithDiffs retrieves contract data and calculates percentage differences for contract sums
func (r *ContractRepository) FetchContractsWithDiffs(ctx context.Context, limit, offset int) ([]models.ContractDiff, error) {
	query := `
						SELECT
								lc.id AS lastID,
								fc.id AS firstID,
								CASE
										WHEN fc.contract_sum != 0
										THEN ((lc.contract_sum - fc.contract_sum) / fc.contract_sum) * 100
										ELSE NULL
								END AS contract_sum_diff_percent,
								CASE
										WHEN fc.contract_sum_wnds != 0
										THEN ((lc.contract_sum_wnds - fc.contract_sum_wnds) / fc.contract_sum_wnds) * 100
										ELSE NULL
								END AS contract_sum_wnds_diff_percent,
								CASE
										WHEN fc.fakt_sum != 0
										THEN ((lc.fakt_sum - fc.fakt_sum) / fc.fakt_sum) * 100
										ELSE NULL
								END AS fakt_sum_diff_percent,
								CASE
										WHEN fc.fakt_sum_wnds != 0
										THEN ((lc.fakt_sum_wnds - fc.fakt_sum_wnds) / fc.fakt_sum_wnds) * 100
										ELSE NULL
								END AS fakt_sum_wnds_diff_percent,
								GREATEST(
										CASE WHEN fc.contract_sum != 0 THEN ((lc.contract_sum - fc.contract_sum) / fc.contract_sum) * 100 ELSE NULL END,
										CASE WHEN fc.contract_sum_wnds != 0 THEN ((lc.contract_sum_wnds - fc.contract_sum_wnds) / fc.contract_sum_wnds) * 100 ELSE NULL END,
										CASE WHEN fc.fakt_sum != 0 THEN ((lc.fakt_sum - fc.fakt_sum) / fc.fakt_sum) * 100 ELSE NULL END,
										CASE WHEN fc.fakt_sum_wnds != 0 THEN ((lc.fakt_sum_wnds - fc.fakt_sum_wnds) / fc.fakt_sum_wnds) * 100 ELSE NULL END
								) AS max_diff_percent
						FROM contracts lc
						INNER JOIN contracts fc ON fc.id = lc.root_id
						WHERE lc.id NOT IN (
								SELECT ic.parent_id
								FROM contracts ic
								WHERE ic.parent_id IS NOT NULL
						)
						AND lc.parent_id != 0
						AND fc.parent_id = 0
						GROUP BY lc.id, fc.id, lc.contract_sum, lc.contract_sum_wnds, lc.fakt_sum, lc.fakt_sum_wnds, fc.contract_sum, fc.contract_sum_wnds, fc.fakt_sum, fc.fakt_sum_wnds
						HAVING GREATEST(
								CASE WHEN fc.contract_sum != 0 THEN ((lc.contract_sum - fc.contract_sum) / fc.contract_sum) * 100 ELSE NULL END,
								CASE WHEN fc.contract_sum_wnds != 0 THEN ((lc.contract_sum_wnds - fc.contract_sum_wnds) / fc.contract_sum_wnds) * 100 ELSE NULL END,
								CASE WHEN fc.fakt_sum != 0 THEN ((lc.fakt_sum - fc.fakt_sum) / fc.fakt_sum) * 100 ELSE NULL END,
								CASE WHEN fc.fakt_sum_wnds != 0 THEN ((lc.fakt_sum_wnds - fc.fakt_sum_wnds) / fc.fakt_sum_wnds) * 100 ELSE NULL END
						) >= 15
						ORDER BY max_diff_percent DESC
						LIMIT $1 OFFSET $2;
    `

	// Execute the query with limit and offset
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Prepare the result slice
	var contractDiffs []models.ContractDiff

	// Process each row
	for rows.Next() {
		var contractDiff models.ContractDiff

		err := rows.Scan(
			&contractDiff.LastID,
			&contractDiff.FirstID,
			&contractDiff.ContractSumDiffPercent,
			&contractDiff.ContractSumWndsDiffPercent,
			&contractDiff.FaktSumDiffPercent,
			&contractDiff.FaktSumWndsDiffPercent,
			&contractDiff.MaxDiffPercent,
		)
		if err != nil {
			return nil, err
		}

		// Add the contract diff to the result slice
		contractDiffs = append(contractDiffs, contractDiff)
	}

	// Return the result slice
	return contractDiffs, nil
}
