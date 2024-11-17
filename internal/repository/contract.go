package repository

import (
	"context"
	"database/sql"
	"strings"

	sq "github.com/Masterminds/squirrel"
	"github.com/RomanVassilchenko/DACA/internal/models"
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

	insertBuilder := sq.Insert("contracts").Columns(
		"id",
		"contract_sum",
		"contract_sum_wnds",
		"fakt_sum",
		"fakt_sum_wnds",
		"root_id",
		"parent_id",
		"customer_bin",
		"supplier_bin",
		"crdate",
		"last_update_date",
		"fin_year",
		"ref_contract_year_type_id",
		"ref_contract_status_id",
		"ref_subject_type_id",
		"ref_contract_type_id",
		"organizer",
		"mark_national_company",
		"contract_number_sys",
	)

	for _, contract := range contracts {
		insertBuilder = insertBuilder.Values(
			contract.ID,
			contract.ContractSum,
			contract.ContractSumWnds,
			contract.FaktSum,
			contract.FaktSumWnds,
			contract.RootID,
			contract.ParentID,
			contract.CustomerBIN,
			contract.SupplierBIN,
			contract.CrDate,
			contract.LastUpdateDate,
			contract.FinYear,
			contract.RefContractYearTypeID,
			contract.RefContractStatusID,
			contract.RefSubjectTypeID,
			contract.RefContractTypeID,
			contract.Supplier.Organizer,
			contract.Supplier.MarkNationalCompany,
			contract.ContractNumberSys,
		)
	}

	insertBuilder = insertBuilder.Suffix(`
        ON CONFLICT (id) DO UPDATE SET
            contract_sum = EXCLUDED.contract_sum,
            contract_sum_wnds = EXCLUDED.contract_sum_wnds,
            fakt_sum = EXCLUDED.fakt_sum,
            fakt_sum_wnds = EXCLUDED.fakt_sum_wnds,
            root_id = EXCLUDED.root_id,
            parent_id = EXCLUDED.parent_id,
            customer_bin = EXCLUDED.customer_bin,
            supplier_bin = EXCLUDED.supplier_bin,
            crdate = EXCLUDED.crdate,
            last_update_date = EXCLUDED.last_update_date,
            fin_year = EXCLUDED.fin_year,
            ref_contract_year_type_id = EXCLUDED.ref_contract_year_type_id,
            ref_contract_status_id = EXCLUDED.ref_contract_status_id,
            ref_subject_type_id = EXCLUDED.ref_subject_type_id,
						ref_contract_type_id = EXCLUDED.ref_contract_type_id,
            organizer = EXCLUDED.organizer,
            mark_national_company = EXCLUDED.mark_national_company,
            contract_number_sys = EXCLUDED.contract_number_sys;
    `)

	query, args, err := insertBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *ContractRepository) InsertAct(ctx context.Context, contractID int64, act models.Act) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO acts (contract_id, type_act)
		VALUES ($1, $2)
		ON CONFLICT (contract_id, type_act) DO NOTHING
	`, contractID, act.TypeAct)
	return err
}

func (r *ContractRepository) InsertContractPayment(ctx context.Context, contractID int64, payment models.ContractPayment) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO contract_payments (contract_id, pay_date)
		VALUES ($1, $2)
		ON CONFLICT (contract_id, pay_date) DO NOTHING
	`, contractID, payment.PayDate)
	return err
}

func (r *ContractRepository) CalculateAndStoreContractDiffs(ctx context.Context, threshold float64) error {
	query := `
		WITH root_contracts AS (
			SELECT id AS firstID, contract_sum, contract_sum_wnds, fakt_sum, fakt_sum_wnds
			FROM contracts
			WHERE parent_id = 0 and ref_contract_year_type_id = 1
		),
		leaf_contracts AS (
			SELECT lc.id AS lastID, lc.root_id, lc.contract_sum, lc.contract_sum_wnds, lc.fakt_sum, lc.fakt_sum_wnds
			FROM contracts lc
			WHERE lc.parent_id IS NOT NULL and ref_contract_year_type_id = 1
			  AND NOT EXISTS (SELECT 1 FROM contracts ic WHERE ic.parent_id = lc.id)
		)
		INSERT INTO contract_diffs (
			last_id, first_id, contract_sum_diff_percent,
			contract_sum_wnds_diff_percent, fakt_sum_diff_percent,
			fakt_sum_wnds_diff_percent, calculated_at
		)
		SELECT
			leaf.lastID,
			root.firstID,
			CASE WHEN root.contract_sum != 0 THEN ((leaf.contract_sum - root.contract_sum) / root.contract_sum) * 100 ELSE NULL END AS contract_sum_diff_percent,
			CASE WHEN root.contract_sum_wnds != 0 THEN ((leaf.contract_sum_wnds - root.contract_sum_wnds) / root.contract_sum_wnds) * 100 ELSE NULL END AS contract_sum_wnds_diff_percent,
			CASE WHEN root.fakt_sum != 0 THEN ((leaf.fakt_sum - root.fakt_sum) / root.fakt_sum) * 100 ELSE NULL END AS fakt_sum_diff_percent,
			CASE WHEN root.fakt_sum_wnds != 0 THEN ((leaf.fakt_sum_wnds - root.fakt_sum_wnds) / root.fakt_sum_wnds) * 100 ELSE NULL END AS fakt_sum_wnds_diff_percent,
			NOW()
		FROM leaf_contracts leaf
		JOIN root_contracts root ON leaf.root_id = root.firstID
		WHERE
			-- Ensure at least one difference exceeds treshhold ($1)%
			CASE WHEN root.contract_sum != 0 THEN ((leaf.contract_sum - root.contract_sum) / root.contract_sum) * 100 ELSE 0 END > $1 OR
			CASE WHEN root.contract_sum_wnds != 0 THEN ((leaf.contract_sum_wnds - root.contract_sum_wnds) / root.contract_sum_wnds) * 100 ELSE 0 END > $1 OR
			CASE WHEN root.fakt_sum != 0 THEN ((leaf.fakt_sum - root.fakt_sum) / root.fakt_sum) * 100 ELSE 0 END > $1 OR
			CASE WHEN root.fakt_sum_wnds != 0 THEN ((leaf.fakt_sum_wnds - root.fakt_sum_wnds) / root.fakt_sum_wnds) * 100 ELSE 0 END > $1
		ON CONFLICT (last_id, first_id) DO UPDATE SET
			contract_sum_diff_percent = EXCLUDED.contract_sum_diff_percent,
			contract_sum_wnds_diff_percent = EXCLUDED.contract_sum_wnds_diff_percent,
			fakt_sum_diff_percent = EXCLUDED.fakt_sum_diff_percent,
			fakt_sum_wnds_diff_percent = EXCLUDED.fakt_sum_wnds_diff_percent,
			calculated_at = EXCLUDED.calculated_at
		WHERE
			(contract_diffs.contract_sum_diff_percent IS DISTINCT FROM EXCLUDED.contract_sum_diff_percent OR
			 contract_diffs.contract_sum_wnds_diff_percent IS DISTINCT FROM EXCLUDED.contract_sum_wnds_diff_percent OR
			 contract_diffs.fakt_sum_diff_percent IS DISTINCT FROM EXCLUDED.fakt_sum_diff_percent OR
			 contract_diffs.fakt_sum_wnds_diff_percent IS DISTINCT FROM EXCLUDED.fakt_sum_wnds_diff_percent)
			AND
			-- Ensure at least one of the updated values exceeds treshhold ($1)%
			(EXCLUDED.contract_sum_diff_percent > $1 OR
			 EXCLUDED.contract_sum_wnds_diff_percent > $1 OR
			 EXCLUDED.fakt_sum_diff_percent > $1 OR
			 EXCLUDED.fakt_sum_wnds_diff_percent > $1);
	`

	_, err := r.db.ExecContext(ctx, query, threshold)
	return err
}

func (r *ContractRepository) FetchStoredContractDiffs(ctx context.Context, limit, offset int, sortCriteria []models.ContractSortCriteria, sortOrder []string) ([]models.ContractDiff, error) {
	queryBuilder := sq.Select(
		"id",
		"last_id",
		"first_id",
		"contract_sum_diff_percent",
		"contract_sum_wnds_diff_percent",
		"fakt_sum_diff_percent",
		"fakt_sum_wnds_diff_percent",
		"calculated_at",
	).From("contract_diffs").Where("is_deleted = false")

	for i, criterion := range sortCriteria {
		order := "DESC"
		if i < len(sortOrder) && strings.ToUpper(sortOrder[i]) == "ASC" {
			order = "ASC"
		}
		queryBuilder = queryBuilder.OrderBy(criterion.String() + " " + order)
	}

	queryBuilder = queryBuilder.Limit(uint64(limit)).Offset(uint64(offset))

	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contractDiffs []models.ContractDiff
	for rows.Next() {
		var contractDiff models.ContractDiff
		err := rows.Scan(
			&contractDiff.ID,
			&contractDiff.LastID,
			&contractDiff.FirstID,
			&contractDiff.ContractSumDiffPercent,
			&contractDiff.ContractSumWndsDiffPercent,
			&contractDiff.FaktSumDiffPercent,
			&contractDiff.FaktSumWndsDiffPercent,
			&contractDiff.CalculatedAt,
		)
		if err != nil {
			return nil, err
		}
		contractDiffs = append(contractDiffs, contractDiff)
	}
	return contractDiffs, nil
}

func (r *ContractRepository) GetTotalContractDiffsCount(ctx context.Context) (int64, error) {
	query := `
        SELECT COUNT(*) FROM contract_diffs WHERE is_deleted = false
    `
	var count int64
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

func (r *ContractRepository) DeleteContractDiff(ctx context.Context, id int64) error {
	query := `
        UPDATE contract_diffs
				SET is_deleted = true
        WHERE id = $1
    `
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *ContractRepository) GetLastProcessedID(ctx context.Context, entityType string) (int64, error) {
	var lastID int64
	query := `SELECT last_processed_id FROM cron_info WHERE entity_type = $1`
	err := r.db.QueryRowContext(ctx, query, entityType).Scan(&lastID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}
	return lastID, nil
}

func (r *ContractRepository) UpdateLastProcessedID(ctx context.Context, entityType string, lastID int64) error {
	query := `
        INSERT INTO cron_info (entity_type, last_processed_id)
        VALUES ($1, $2)
        ON CONFLICT (entity_type) DO UPDATE
        SET last_processed_id = $2
    `
	_, err := r.db.ExecContext(ctx, query, entityType, lastID)
	return err
}

func (r *ContractRepository) FetchContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error) {
	query := `
        SELECT cd.id, cd.last_id, cd.first_id, cd.contract_sum_diff_percent, cd.contract_sum_wnds_diff_percent,
               cd.fakt_sum_diff_percent, cd.fakt_sum_wnds_diff_percent, cd.calculated_at
        FROM contract_diffs cd
        JOIN contracts c_last ON c_last.id = cd.last_id
        WHERE c_last.supplier_bin = $1
        AND cd.is_deleted = false;
    `
	rows, err := r.db.QueryContext(ctx, query, supplierBIN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contractDiffs []models.ContractDiff
	for rows.Next() {
		var diff models.ContractDiff
		err := rows.Scan(
			&diff.ID,
			&diff.LastID,
			&diff.FirstID,
			&diff.ContractSumDiffPercent,
			&diff.ContractSumWndsDiffPercent,
			&diff.FaktSumDiffPercent,
			&diff.FaktSumWndsDiffPercent,
			&diff.CalculatedAt,
		)
		if err != nil {
			return nil, err
		}
		contractDiffs = append(contractDiffs, diff)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return contractDiffs, nil
}

func (r *ContractRepository) FetchContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error) {
	query := `
        SELECT cd.id, cd.last_id, cd.first_id, cd.contract_sum_diff_percent, cd.contract_sum_wnds_diff_percent,
               cd.fakt_sum_diff_percent, cd.fakt_sum_wnds_diff_percent, cd.calculated_at
        FROM contract_diffs cd
        JOIN contracts c_last ON c_last.id = cd.last_id
        WHERE c_last.customer_bin = $1
        AND cd.is_deleted = false;
    `
	rows, err := r.db.QueryContext(ctx, query, customerBIN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contractDiffs []models.ContractDiff
	for rows.Next() {
		var diff models.ContractDiff
		err := rows.Scan(
			&diff.ID,
			&diff.LastID,
			&diff.FirstID,
			&diff.ContractSumDiffPercent,
			&diff.ContractSumWndsDiffPercent,
			&diff.FaktSumDiffPercent,
			&diff.FaktSumWndsDiffPercent,
			&diff.CalculatedAt,
		)
		if err != nil {
			return nil, err
		}
		contractDiffs = append(contractDiffs, diff)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return contractDiffs, nil
}
