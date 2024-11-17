package repository

import (
	"context"
	"database/sql"
	"strings"

	"github.com/Masterminds/squirrel"
	"github.com/RomanVassilchenko/DACA/internal/models"
)

type CustomerSupplierPairRepository struct {
	db *sql.DB
	sb squirrel.StatementBuilderType
}

func NewCustomerSupplierPairRepository(db *sql.DB) *CustomerSupplierPairRepository {
	return &CustomerSupplierPairRepository{
		db: db,
		sb: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar).RunWith(db),
	}
}

func (r *CustomerSupplierPairRepository) ProcessContractsForPairs(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	query := `
		WITH supplier_totals AS (
			SELECT supplier_bin, COUNT(*) AS total_supplier_count
			FROM contracts
			WHERE id = root_id
				AND parent_id = 0
				AND ref_contract_year_type_id = 1
				AND ref_contract_type_id = 1
				AND supplier_bin IS NOT NULL
				AND customer_bin IS NOT NULL
			GROUP BY supplier_bin
		),
		customer_totals AS (
			SELECT customer_bin, COUNT(*) AS total_customer_count
			FROM contracts
			WHERE id = root_id
				AND parent_id = 0
				AND ref_contract_year_type_id = 1
				AND ref_contract_type_id = 1
				AND customer_bin IS NOT NULL
				AND supplier_bin IS NOT NULL
			GROUP BY customer_bin
		)
		INSERT INTO customer_supplier_pairs (
			customer_bin, supplier_bin, count, supplier_percentage, customer_percentage, is_deleted, hidden
		)
		SELECT
			c.customer_bin,
			c.supplier_bin,
			COUNT(*) AS count,
			COALESCE(COUNT(*) * 1.0 / NULLIF(st.total_supplier_count, 0), 0) AS supplier_percentage,
			COALESCE(COUNT(*) * 1.0 / NULLIF(ct.total_customer_count, 0), 0) AS customer_percentage,
			false AS is_deleted,
			(COUNT(*) < 5 OR (COALESCE(COUNT(*) * 1.0 / NULLIF(st.total_supplier_count, 0), 0) < 0.7 AND
			COALESCE(COUNT(*) * 1.0 / NULLIF(ct.total_customer_count, 0), 0) < 0.7)) AS hidden
		FROM contracts AS c
		LEFT JOIN supplier_totals AS st ON c.supplier_bin = st.supplier_bin
		LEFT JOIN customer_totals AS ct ON c.customer_bin = ct.customer_bin
		WHERE c.customer_bin IS NOT NULL
			AND c.supplier_bin IS NOT NULL
			AND c.ref_contract_year_type_id = 1
			AND c.ref_contract_type_id = 1
			AND c.root_id = c.id
			AND c.parent_id = 0
		GROUP BY c.customer_bin, c.supplier_bin, st.total_supplier_count, ct.total_customer_count
		ON CONFLICT (customer_bin, supplier_bin) DO UPDATE
		SET count = EXCLUDED.count,
			supplier_percentage = EXCLUDED.supplier_percentage,
			customer_percentage = EXCLUDED.customer_percentage,
			is_deleted = EXCLUDED.is_deleted,
			hidden = EXCLUDED.hidden
	`

	_, err = tx.ExecContext(ctx, query)
	if err != nil {
		return err
	}

	return nil
}

func (r *CustomerSupplierPairRepository) SaveContractsCustomerSupplierRaw(ctx context.Context, contracts models.ContractsCustomerSupplierRaw) error {
	if len(contracts.Contract) == 0 {
		return nil
	}

	insert := r.sb.Insert("contracts_customer_supplier_raw").
		Columns("contract_id", "customer_bin", "supplier_bin", "crdate", "last_update_date", "fin_year", "ref_contract_type_id", "root_id").
		Suffix("ON CONFLICT (contract_id, customer_bin, supplier_bin, ref_contract_type_id, root_id) DO NOTHING")

	for _, contract := range contracts.Contract {
		insert = insert.Values(
			contract.ContractID,
			contract.CustomerBIN,
			contract.SupplierBIN,
			contract.CrDate,
			contract.LastUpdateDate,
			contract.FinYear,
			contract.RefContractTypeId,
			contract.RootID,
		)
	}

	_, err := insert.ExecContext(ctx)
	return err
}

func (r *CustomerSupplierPairRepository) GetCommonPairs(ctx context.Context, limit, offset int, sortCriteria []models.CustomerSupplierPairSortCriteria, sortOrder []string) ([]models.CustomerSupplierPair, error) {
	queryBuilder := r.sb.Select("id", "customer_bin", "supplier_bin", "count", "customer_percentage", "supplier_percentage").
		From("customer_supplier_pairs").
		Where(squirrel.Eq{"is_deleted": false, "hidden": false})

	for i, criterion := range sortCriteria {
		order := "DESC"
		if i < len(sortOrder) && strings.ToUpper(sortOrder[i]) == "ASC" {
			order = "ASC"
		}

		queryBuilder = queryBuilder.OrderBy(criterion.String() + " " + order)
	}

	queryBuilder = queryBuilder.Limit(uint64(limit)).Offset(uint64(offset))

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pairs []models.CustomerSupplierPair
	for rows.Next() {
		var pair models.CustomerSupplierPair
		err := rows.Scan(&pair.ID, &pair.CustomerBIN, &pair.SupplierBIN, &pair.Count, &pair.CustomerPercentage, &pair.SupplierPercentage)
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, pair)
	}
	return pairs, nil
}

func (r *CustomerSupplierPairRepository) GetTotalCommonPairsCount(ctx context.Context) (int64, error) {
	query := `
        SELECT COUNT(*) FROM customer_supplier_pairs WHERE is_deleted = false AND hidden = false
    `
	var count int64
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

func (r *CustomerSupplierPairRepository) DeleteCustomerSupplierPair(ctx context.Context, id int64) error {
	query := `
        UPDATE customer_supplier_pairs
				SET is_deleted = true
        WHERE id = $1
    `
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *CustomerSupplierPairRepository) GetPairsBySupplier(ctx context.Context, supplierBIN string) ([]models.CustomerSupplierPair, error) {
	query := `
        SELECT id, customer_bin, supplier_bin, count, customer_percentage, supplier_percentage
        FROM customer_supplier_pairs
        WHERE supplier_bin = $1
        AND is_deleted = false
        AND hidden = false;
    `
	rows, err := r.db.QueryContext(ctx, query, supplierBIN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pairs []models.CustomerSupplierPair
	for rows.Next() {
		var pair models.CustomerSupplierPair
		err := rows.Scan(
			&pair.ID,
			&pair.CustomerBIN,
			&pair.SupplierBIN,
			&pair.Count,
			&pair.CustomerPercentage,
			&pair.SupplierPercentage,
		)
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, pair)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return pairs, nil
}

func (r *CustomerSupplierPairRepository) GetPairsByCustomer(ctx context.Context, customerBIN string) ([]models.CustomerSupplierPair, error) {
	query := `
        SELECT id, customer_bin, supplier_bin, count, customer_percentage, supplier_percentage
        FROM customer_supplier_pairs
        WHERE customer_bin = $1
        AND is_deleted = false
        AND hidden = false;
    `
	rows, err := r.db.QueryContext(ctx, query, customerBIN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pairs []models.CustomerSupplierPair
	for rows.Next() {
		var pair models.CustomerSupplierPair
		err := rows.Scan(
			&pair.ID,
			&pair.CustomerBIN,
			&pair.SupplierBIN,
			&pair.Count,
			&pair.CustomerPercentage,
			&pair.SupplierPercentage,
		)
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, pair)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return pairs, nil
}
