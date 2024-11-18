package repository

import (
	"context"
	"database/sql"

	sq "github.com/Masterminds/squirrel"
	"github.com/RomanVassilchenko/DACA/internal/models"
	"github.com/lib/pq"
)

type ProblematicContractRepository struct {
	db *sql.DB
}

func NewProblematicContractRepository(db *sql.DB) *ProblematicContractRepository {
	return &ProblematicContractRepository{db: db}
}

func (r *ProblematicContractRepository) FetchContracts(ctx context.Context) ([]models.ProblematicContract, error) {
	query := `
        SELECT
            c.id,
            c.contract_number_sys,
            c.crdate,
            cp.pay_date,
            COALESCE(array_agg(a.type_act::text) FILTER (WHERE a.type_act IS NOT NULL), ARRAY[]::text[]) AS act_types
        FROM
            contracts c
        LEFT JOIN
            contract_payments cp ON cp.contract_id = c.id
        LEFT JOIN
            acts a ON a.contract_id = c.id
        WHERE
            c.ref_contract_status_id = 390
            AND c.ref_subject_type_id IN (2, 3)
						AND c.ref_contract_year_type_id = 1
						AND c.ref_contract_type_id = 1
            AND (c.mark_national_company = FALSE OR c.organizer = FALSE)
            AND EXISTS (
                SELECT 1
                FROM contract_payments cp
                WHERE cp.contract_id = c.id
                AND cp.pay_date - c.crdate < INTERVAL '5 days'
            )
        GROUP BY
            c.id, c.contract_number_sys, c.crdate, cp.pay_date
        ORDER BY
            c.crdate DESC
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []models.ProblematicContract
	for rows.Next() {
		var contract models.ProblematicContract
		err := rows.Scan(
			&contract.ID,
			&contract.ContractNumberSys,
			&contract.CrDate,
			&contract.PayDate,
			pq.Array(&contract.ActTypes),
		)
		if err != nil {
			return nil, err
		}

		for i, actType := range contract.ActTypes {
			switch actType {
			case "1":
				contract.ActTypes[i] = "электронный"
			case "2":
				contract.ActTypes[i] = "бумажный"
			}
		}

		contracts = append(contracts, contract)
	}

	return contracts, nil
}

func (r *ProblematicContractRepository) InsertProblematicContract(ctx context.Context, contract models.ProblematicContract) error {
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

func (r *ProblematicContractRepository) DeleteProblematicContract(ctx context.Context, id int64) error {
	query := `
        UPDATE problematic_contracts
        SET is_deleted = true
				WHERE id = $1
    `
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *ProblematicContractRepository) FetchProblematicContracts(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ProblematicContract, error) {
	queryBuilder := sq.Select(
		"id",
		"contract_number_sys",
		"crdate",
		"pay_date",
		"COALESCE(act_types, ARRAY[]::text[]) AS act_types",
	).
		From("problematic_contracts").
		Where(sq.Eq{"is_deleted": false})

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

	var contracts []models.ProblematicContract
	for rows.Next() {
		var contract models.ProblematicContract
		err := rows.Scan(
			&contract.ID,
			&contract.ContractNumberSys,
			&contract.CrDate,
			&contract.PayDate,
			pq.Array(&contract.ActTypes),
		)
		if err != nil {
			return nil, err
		}
		contracts = append(contracts, contract)
	}

	return contracts, nil
}

func (r *ProblematicContractRepository) GetTotalProblematicContractsCount(ctx context.Context) (int64, error) {
	query := `
        SELECT COUNT(*)
        FROM problematic_contracts
        WHERE is_deleted = false
    `

	var count int64
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

func (r *ProblematicContractRepository) FetchProblematicContractsBySupplier(ctx context.Context, supplierBIN string) ([]models.ProblematicContract, error) {
	query := `
        SELECT pc.id, pc.contract_number_sys, pc.crdate, pc.pay_date, COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types
        FROM problematic_contracts pc
        JOIN contracts c ON c.id = pc.id
        WHERE c.supplier_bin = $1
        AND pc.is_deleted = false;
    `

	rows, err := r.db.QueryContext(ctx, query, supplierBIN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []models.ProblematicContract
	for rows.Next() {
		var contract models.ProblematicContract
		err := rows.Scan(
			&contract.ID,
			&contract.ContractNumberSys,
			&contract.CrDate,
			&contract.PayDate,
			pq.Array(&contract.ActTypes),
		)
		if err != nil {
			return nil, err
		}
		contracts = append(contracts, contract)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return contracts, nil
}

func (r *ProblematicContractRepository) FetchProblematicContractsByCustomer(ctx context.Context, customerBIN string) ([]models.ProblematicContract, error) {
	query := `
        SELECT pc.id, pc.contract_number_sys, pc.crdate, pc.pay_date, COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types
        FROM problematic_contracts pc
        JOIN contracts c ON c.id = pc.id
        WHERE c.customer_bin = $1
        AND pc.is_deleted = false;
    `

	rows, err := r.db.QueryContext(ctx, query, customerBIN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []models.ProblematicContract
	for rows.Next() {
		var contract models.ProblematicContract
		err := rows.Scan(
			&contract.ID,
			&contract.ContractNumberSys,
			&contract.CrDate,
			&contract.PayDate,
			pq.Array(&contract.ActTypes),
		)
		if err != nil {
			return nil, err
		}
		contracts = append(contracts, contract)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return contracts, nil
}
