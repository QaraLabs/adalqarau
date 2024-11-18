package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	sq "github.com/Masterminds/squirrel"
	"github.com/RomanVassilchenko/DACA/internal/models"
	"github.com/lib/pq"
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
			SELECT id AS firstID, contract_sum, contract_sum_wnds, fakt_sum, fakt_sum_wnds, customer_bin, supplier_bin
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
			fakt_sum_wnds_diff_percent, calculated_at, customer_bin, supplier_bin
		)
		SELECT
			leaf.lastID,
			root.firstID,
			CASE WHEN root.contract_sum != 0 THEN ((leaf.contract_sum - root.contract_sum) / root.contract_sum) * 100 ELSE NULL END AS contract_sum_diff_percent,
			CASE WHEN root.contract_sum_wnds != 0 THEN ((leaf.contract_sum_wnds - root.contract_sum_wnds) / root.contract_sum_wnds) * 100 ELSE NULL END AS contract_sum_wnds_diff_percent,
			CASE WHEN root.fakt_sum != 0 THEN ((leaf.fakt_sum - root.fakt_sum) / root.fakt_sum) * 100 ELSE NULL END AS fakt_sum_diff_percent,
			CASE WHEN root.fakt_sum_wnds != 0 THEN ((leaf.fakt_sum_wnds - root.fakt_sum_wnds) / root.fakt_sum_wnds) * 100 ELSE NULL END AS fakt_sum_wnds_diff_percent,
			NOW(),
			root.customer_bin,
			root.supplier_bin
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

func (r *ContractRepository) FetchStoredContractDiffs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ContractDiff, error) {
	queryBuilder := sq.Select(
		"id",
		"last_id",
		"first_id",
		"contract_sum_diff_percent",
		"contract_sum_wnds_diff_percent",
		"fakt_sum_diff_percent",
		"fakt_sum_wnds_diff_percent",
		"calculated_at",
		"customer_bin",
		"supplier_bin",
	).From("contract_diffs").Where("is_deleted = false")

	for _, criterion := range sortCriteria {
		queryBuilder = queryBuilder.OrderBy(criterion)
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
			&contractDiff.CustomerBIN,
			&contractDiff.SupplierBIN,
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

func (r *ContractRepository) ListSuppliersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.SupplierSummary, int64, error) {
	baseQuery := `
        SELECT
            c.supplier_bin,
            COALESCE(cd.id, NULL) AS contract_diff_id,
            COALESCE(cd.last_id, NULL) AS contract_diff_last_id,
            COALESCE(cd.first_id, NULL) AS contract_diff_first_id,
            COALESCE(cd.contract_sum_diff_percent, NULL) AS contract_sum_diff_percent,
            COALESCE(cd.contract_sum_wnds_diff_percent, NULL) AS contract_sum_wnds_diff_percent,
            COALESCE(cd.fakt_sum_diff_percent, NULL) AS fakt_sum_diff_percent,
            COALESCE(cd.fakt_sum_wnds_diff_percent, NULL) AS fakt_sum_wnds_diff_percent,
            COALESCE(cd.calculated_at, NULL) AS calculated_at,
            COALESCE(csp.id, NULL) AS customer_supplier_pair_id,
            COALESCE(csp.customer_bin, NULL) AS customer_supplier_pair_customer_bin,
            COALESCE(csp.supplier_bin, NULL) AS customer_supplier_pair_supplier_bin,
            COALESCE(csp.count, NULL) AS customer_supplier_pair_count,
            COALESCE(csp.supplier_percentage, NULL) AS customer_supplier_pair_supplier_percentage,
            COALESCE(csp.customer_percentage, NULL) AS customer_supplier_pair_customer_percentage,
            COALESCE(pc.id, NULL) AS problematic_contract_id,
            COALESCE(pc.contract_number_sys, NULL) AS problematic_contract_contract_number_sys,
            COALESCE(pc.crdate, NULL) AS problematic_contract_crdate,
            COALESCE(pc.pay_date, NULL) AS problematic_contract_pay_date,
            COALESCE(pc.act_types, NULL) AS problematic_contract_act_types
        FROM contracts c
        LEFT JOIN contract_diffs cd ON cd.last_id = c.id
        LEFT JOIN customer_supplier_pairs csp ON csp.supplier_bin = c.supplier_bin
        LEFT JOIN problematic_contracts pc ON pc.id = c.id
        WHERE c.supplier_bin IS NOT NULL
    `

	if len(sortCriteria) > 0 {
		baseQuery += " ORDER BY " + strings.Join(sortCriteria, ", ")
	}

	baseQuery += fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)

	fmt.Println(baseQuery)

	rows, err := r.db.QueryContext(ctx, baseQuery)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var suppliers []models.SupplierSummary
	for rows.Next() {
		var s models.SupplierSummary
		var contractDiffID, contractDiffLastID, contractDiffFirstID, customerSupplierPairID, problematicContractID sql.NullInt64
		var contractDiffSum, contractDiffWndsSum, faktDiffSum, faktWndsDiffSum sql.NullFloat64
		var calculatedAt, crDate, payDate sql.NullTime
		var customerBin, supplierBin, contractNumSys sql.NullString
		var count sql.NullInt64
		var supplierPercentage, customerPercentage sql.NullFloat64
		var actTypes pq.StringArray

		err := rows.Scan(
			&s.SupplierBIN,
			&contractDiffID, &contractDiffLastID, &contractDiffFirstID,
			&contractDiffSum, &contractDiffWndsSum, &faktDiffSum, &faktWndsDiffSum,
			&calculatedAt,
			&customerSupplierPairID, &customerBin, &supplierBin, &count,
			&supplierPercentage, &customerPercentage,
			&problematicContractID, &contractNumSys, &crDate, &payDate, pq.Array(&actTypes),
		)
		if err != nil {
			return nil, 0, err
		}

		s.ContractDiff.ID = getInt64FromNull(contractDiffID)
		s.ContractDiff.LastID = getInt64FromNull(contractDiffLastID)
		s.ContractDiff.FirstID = getInt64FromNull(contractDiffFirstID)
		s.ContractDiff.ContractSumDiffPercent = getFloat64FromNull(contractDiffSum)
		s.ContractDiff.ContractSumWndsDiffPercent = getFloat64FromNull(contractDiffWndsSum)
		s.ContractDiff.FaktSumDiffPercent = getFloat64FromNull(faktDiffSum)
		s.ContractDiff.FaktSumWndsDiffPercent = getFloat64FromNull(faktWndsDiffSum)
		s.ContractDiff.CalculatedAt = getTimeFromNull(calculatedAt)

		s.CustomerSupplierPair.ID = getInt64FromNull(customerSupplierPairID)
		s.CustomerSupplierPair.CustomerBIN = getStringFromNull(customerBin)
		s.CustomerSupplierPair.SupplierBIN = getStringFromNull(supplierBin)
		s.CustomerSupplierPair.Count = getIntFromNull(count)
		s.CustomerSupplierPair.SupplierPercentage = getFloat64FromNullFloat(supplierPercentage)
		s.CustomerSupplierPair.CustomerPercentage = getFloat64FromNullFloat(customerPercentage)

		s.ProblematicContract.ID = getInt64FromNull(problematicContractID)
		s.ProblematicContract.ContractNumberSys = getStringFromNull(contractNumSys)
		s.ProblematicContract.CrDate = getTimeFromNull(crDate)
		s.ProblematicContract.PayDate = getTimeFromNull(payDate)
		s.ProblematicContract.ActTypes = actTypes

		suppliers = append(suppliers, s)
	}

	countQuery := `SELECT COUNT(DISTINCT supplier_bin) FROM contracts WHERE supplier_bin IS NOT NULL`
	var totalCount int64
	err = r.db.QueryRowContext(ctx, countQuery).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	return suppliers, totalCount, nil
}

func (r *ContractRepository) ListCustomersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSummary, int64, error) {
	baseQuery := `
        SELECT
            c.customer_bin,
            COALESCE(cd.id, NULL) AS contract_diff_id,
            COALESCE(cd.last_id, NULL) AS contract_diff_last_id,
            COALESCE(cd.first_id, NULL) AS contract_diff_first_id,
            COALESCE(cd.contract_sum_diff_percent, NULL) AS contract_sum_diff_percent,
            COALESCE(cd.contract_sum_wnds_diff_percent, NULL) AS contract_sum_wnds_diff_percent,
            COALESCE(cd.fakt_sum_diff_percent, NULL) AS fakt_sum_diff_percent,
            COALESCE(cd.fakt_sum_wnds_diff_percent, NULL) AS fakt_sum_wnds_diff_percent,
            COALESCE(cd.calculated_at, NULL) AS calculated_at,
            COALESCE(csp.id, NULL) AS customer_supplier_pair_id,
            COALESCE(csp.customer_bin, NULL) AS customer_supplier_pair_customer_bin,
            COALESCE(csp.supplier_bin, NULL) AS customer_supplier_pair_supplier_bin,
            COALESCE(csp.count, NULL) AS customer_supplier_pair_count,
            COALESCE(csp.supplier_percentage, NULL) AS customer_supplier_pair_supplier_percentage,
            COALESCE(csp.customer_percentage, NULL) AS customer_supplier_pair_customer_percentage,
            COALESCE(pc.id, NULL) AS problematic_contract_id,
            COALESCE(pc.contract_number_sys, NULL) AS problematic_contract_contract_number_sys,
            COALESCE(pc.crdate, NULL) AS problematic_contract_crdate,
            COALESCE(pc.pay_date, NULL) AS problematic_contract_pay_date,
            COALESCE(pc.act_types, NULL) AS problematic_contract_act_types
        FROM contracts c
        LEFT JOIN contract_diffs cd ON cd.last_id = c.id
        LEFT JOIN customer_supplier_pairs csp ON csp.customer_bin = c.customer_bin
        LEFT JOIN problematic_contracts pc ON pc.id = c.id
        WHERE c.customer_bin IS NOT NULL
    `

	if len(sortCriteria) > 0 {
		baseQuery += " ORDER BY " + strings.Join(sortCriteria, ", ")
	}

	baseQuery += fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)

	fmt.Println(baseQuery)

	rows, err := r.db.QueryContext(ctx, baseQuery)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var customers []models.CustomerSummary
	for rows.Next() {
		var c models.CustomerSummary
		var contractDiffID, contractDiffLastID, contractDiffFirstID, customerSupplierPairID, problematicContractID sql.NullInt64
		var contractDiffSum, contractDiffWndsSum, faktDiffSum, faktWndsDiffSum sql.NullFloat64
		var calculatedAt, crDate, payDate sql.NullTime
		var customerBin, supplierBin, contractNumSys sql.NullString
		var count sql.NullInt64
		var supplierPercentage, customerPercentage sql.NullFloat64
		var actTypes pq.StringArray

		err := rows.Scan(
			&c.CustomerBIN,
			&contractDiffID, &contractDiffLastID, &contractDiffFirstID,
			&contractDiffSum, &contractDiffWndsSum, &faktDiffSum, &faktWndsDiffSum,
			&calculatedAt,
			&customerSupplierPairID, &customerBin, &supplierBin, &count,
			&supplierPercentage, &customerPercentage,
			&problematicContractID, &contractNumSys, &crDate, &payDate, pq.Array(&actTypes),
		)
		if err != nil {
			return nil, 0, err
		}

		c.ContractDiff.ID = getInt64FromNull(contractDiffID)
		c.ContractDiff.LastID = getInt64FromNull(contractDiffLastID)
		c.ContractDiff.FirstID = getInt64FromNull(contractDiffFirstID)
		c.ContractDiff.ContractSumDiffPercent = getFloat64FromNull(contractDiffSum)
		c.ContractDiff.ContractSumWndsDiffPercent = getFloat64FromNull(contractDiffWndsSum)
		c.ContractDiff.FaktSumDiffPercent = getFloat64FromNull(faktDiffSum)
		c.ContractDiff.FaktSumWndsDiffPercent = getFloat64FromNull(faktWndsDiffSum)
		c.ContractDiff.CalculatedAt = getTimeFromNull(calculatedAt)

		c.CustomerSupplierPair.ID = getInt64FromNull(customerSupplierPairID)
		c.CustomerSupplierPair.CustomerBIN = getStringFromNull(customerBin)
		c.CustomerSupplierPair.SupplierBIN = getStringFromNull(supplierBin)
		c.CustomerSupplierPair.Count = getIntFromNull(count)
		c.CustomerSupplierPair.SupplierPercentage = getFloat64FromNullFloat(supplierPercentage)
		c.CustomerSupplierPair.CustomerPercentage = getFloat64FromNullFloat(customerPercentage)

		c.ProblematicContract.ID = getInt64FromNull(problematicContractID)
		c.ProblematicContract.ContractNumberSys = getStringFromNull(contractNumSys)
		c.ProblematicContract.CrDate = getTimeFromNull(crDate)
		c.ProblematicContract.PayDate = getTimeFromNull(payDate)
		c.ProblematicContract.ActTypes = actTypes

		customers = append(customers, c)
	}

	countQuery := `SELECT COUNT(DISTINCT customer_bin) FROM contracts WHERE customer_bin IS NOT NULL`
	var totalCount int64
	err = r.db.QueryRowContext(ctx, countQuery).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	return customers, totalCount, nil
}
func (r *ContractRepository) GetContractDiffByID(ctx context.Context, id int64) (models.ContractDiff, error) {
	query := `
        SELECT
            id,
            last_id,
            first_id,
            contract_sum_diff_percent,
            contract_sum_wnds_diff_percent,
            fakt_sum_diff_percent,
            fakt_sum_wnds_diff_percent,
            calculated_at,
            customer_bin,
            supplier_bin
        FROM contract_diffs
        WHERE id = $1
    `

	var diff models.ContractDiff
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&diff.ID,
		&diff.LastID,
		&diff.FirstID,
		&diff.ContractSumDiffPercent,
		&diff.ContractSumWndsDiffPercent,
		&diff.FaktSumDiffPercent,
		&diff.FaktSumWndsDiffPercent,
		&diff.CalculatedAt,
		&diff.CustomerBIN,
		&diff.SupplierBIN,
	)
	if err != nil {
		return diff, err
	}

	return diff, nil
}

func (r *ContractRepository) GetContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error) {
	query := `
        SELECT
            id,
            last_id,
            first_id,
            contract_sum_diff_percent,
            contract_sum_wnds_diff_percent,
            fakt_sum_diff_percent,
            fakt_sum_wnds_diff_percent,
            calculated_at,
            customer_bin,
            supplier_bin
        FROM contract_diffs
        WHERE supplier_bin = $1 AND is_deleted = false
        ORDER BY calculated_at DESC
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
			&diff.CustomerBIN,
			&diff.SupplierBIN,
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

func (r *ContractRepository) GetContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error) {
	query := `
        SELECT
            id,
            last_id,
            first_id,
            contract_sum_diff_percent,
            contract_sum_wnds_diff_percent,
            fakt_sum_diff_percent,
            fakt_sum_wnds_diff_percent,
            calculated_at,
            customer_bin,
            supplier_bin
        FROM contract_diffs
        WHERE customer_bin = $1 AND is_deleted = false
        ORDER BY calculated_at DESC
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
			&diff.CustomerBIN,
			&diff.SupplierBIN,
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
