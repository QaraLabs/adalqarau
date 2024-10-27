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

	query := `
		WITH new_contracts (id, contract_sum, contract_sum_wnds, fakt_sum, fakt_sum_wnds, root_id, parent_id) AS (
			VALUES %s
		)
		INSERT INTO contracts (id, contract_sum, contract_sum_wnds, fakt_sum, fakt_sum_wnds, root_id, parent_id)
		SELECT id, contract_sum, contract_sum_wnds, fakt_sum, fakt_sum_wnds, root_id, parent_id
		FROM new_contracts
		ON CONFLICT (id) DO UPDATE SET
			contract_sum = EXCLUDED.contract_sum,
			contract_sum_wnds = EXCLUDED.contract_sum_wnds,
			fakt_sum = EXCLUDED.fakt_sum,
			fakt_sum_wnds = EXCLUDED.fakt_sum_wnds,
			root_id = EXCLUDED.root_id,
			parent_id = EXCLUDED.parent_id;
	`

	valueStrings := make([]string, 0, len(contracts))
	valueArgs := make([]interface{}, 0, len(contracts)*7)
	for i, contract := range contracts {
		valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d)", i*7+1, i*7+2, i*7+3, i*7+4, i*7+5, i*7+6, i*7+7))
		valueArgs = append(valueArgs, contract.ID, contract.ContractSum, contract.ContractSumWnds, contract.FaktSum, contract.FaktSumWnds, contract.RootID, contract.ParentID)
	}

	fullQuery := fmt.Sprintf(query, strings.Join(valueStrings, ", "))
	_, err := r.db.ExecContext(ctx, fullQuery, valueArgs...)
	return err
}

func (r *ContractRepository) FetchContractsWithDiffs(ctx context.Context, limit, offset int, sortCriteria []models.ContractSortCriteria, sortOrder []string) ([]models.ContractDiff, error) {
	query := `
		WITH root_contracts AS (
			SELECT id AS firstID, contract_sum, contract_sum_wnds, fakt_sum, fakt_sum_wnds
			FROM contracts
			WHERE parent_id = 0
		),
		leaf_contracts AS (
			SELECT lc.id AS lastID, lc.root_id, lc.contract_sum, lc.contract_sum_wnds, lc.fakt_sum, lc.fakt_sum_wnds
			FROM contracts lc
			WHERE lc.parent_id IS NOT NULL
			  AND NOT EXISTS (SELECT 1 FROM contracts ic WHERE ic.parent_id = lc.id)
		)
		SELECT
			leaf.lastID,
			root.firstID,
			CASE WHEN root.contract_sum != 0 THEN ((leaf.contract_sum - root.contract_sum) / root.contract_sum) * 100 ELSE NULL END AS contract_sum_diff_percent,
			CASE WHEN root.contract_sum_wnds != 0 THEN ((leaf.contract_sum_wnds - root.contract_sum_wnds) / root.contract_sum_wnds) * 100 ELSE NULL END AS contract_sum_wnds_diff_percent,
			CASE WHEN root.fakt_sum != 0 THEN ((leaf.fakt_sum - root.fakt_sum) / root.fakt_sum) * 100 ELSE NULL END AS fakt_sum_diff_percent,
			CASE WHEN root.fakt_sum_wnds != 0 THEN ((leaf.fakt_sum_wnds - root.fakt_sum_wnds) / root.fakt_sum_wnds) * 100 ELSE NULL END AS fakt_sum_wnds_diff_percent
		FROM leaf_contracts leaf
		JOIN root_contracts root ON leaf.root_id = root.firstID
	`

	// Build ORDER BY clause dynamically based on provided criteria and order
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
