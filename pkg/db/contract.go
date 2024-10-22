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

func (r *ContractRepository) FetchContractsWithDiffs(ctx context.Context, limit, offset int, sortCriteria []models.ContractSortCriteria, sortOrder []string) ([]models.ContractDiff, error) {
	// Base query
	query := `
		SELECT
			lc.id AS lastID,
			fc.id AS firstID,
			CASE WHEN fc.contract_sum != 0 THEN ((lc.contract_sum - fc.contract_sum) / fc.contract_sum) * 100 ELSE NULL END AS contract_sum_diff_percent,
			CASE WHEN fc.contract_sum_wnds != 0 THEN ((lc.contract_sum_wnds - fc.contract_sum_wnds) / fc.contract_sum_wnds) * 100 ELSE NULL END AS contract_sum_wnds_diff_percent,
			CASE WHEN fc.fakt_sum != 0 THEN ((lc.fakt_sum - fc.fakt_sum) / fc.fakt_sum) * 100 ELSE NULL END AS fakt_sum_diff_percent,
			CASE WHEN fc.fakt_sum_wnds != 0 THEN ((lc.fakt_sum_wnds - fc.fakt_sum_wnds) / fc.fakt_sum_wnds) * 100 ELSE NULL END AS fakt_sum_wnds_diff_percent
		FROM contracts lc
		INNER JOIN contracts fc ON fc.id = lc.root_id
		WHERE lc.id NOT IN (
			SELECT ic.parent_id
			FROM contracts ic
			WHERE ic.parent_id IS NOT NULL
		)
		AND lc.parent_id != 0
		AND fc.parent_id = 0
	`

	var orderByClauses []string
	for i, criterion := range sortCriteria {
		order := "DESC"
		if i < len(sortOrder) && sortOrder[i] == "ASC" {
			order = "ASC"
		}
		orderByClauses = append(orderByClauses, fmt.Sprintf("%s %s", criterion.String(), order))
	}
	orderByClause := strings.Join(orderByClauses, ", ")

	fullQuery := fmt.Sprintf("%s ORDER BY %s LIMIT $1 OFFSET $2", query, orderByClause)

	rows, err := r.db.QueryContext(ctx, fullQuery, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contractDiffs []models.ContractDiff

	for rows.Next() {
		var contractDiff models.ContractDiff

		err := rows.Scan(
			&contractDiff.LastID,
			&contractDiff.FirstID,
			&contractDiff.ContractSumDiffPercent,
			&contractDiff.ContractSumWndsDiffPercent,
			&contractDiff.FaktSumDiffPercent,
			&contractDiff.FaktSumWndsDiffPercent,
		)
		if err != nil {
			return nil, err
		}

		contractDiffs = append(contractDiffs, contractDiff)
	}

	return contractDiffs, nil
}
