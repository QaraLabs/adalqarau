package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/Masterminds/squirrel"
)

func (r *Repository) GetContracts(ctx context.Context, filter models.GetIndicatorFilter) ([]models.Contract, int, error) {

	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

	columns := []string{
		"id", "contract_number_sys", "crdate::text", "last_update_date::text",
		"contract_sum", "fakt_sum", "root_id", "parent_id",
		"fin_year", "customer_bin", "supplier_bin",
		"customer_legal_address", "supplier_legal_address",
		"region_id", "fakt_trade_name",
	}

	baseQuery := psql.Select(columns...).From("contracts")

	whereBuilder := baseQuery

	if len(filter.Regions) > 0 {
		whereBuilder = whereBuilder.Where(squirrel.Eq{"region_id": filter.Regions})
	}

	if filter.Year > 0 {
		whereBuilder = whereBuilder.Where(squirrel.Eq{"fin_year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		whereBuilder = whereBuilder.Where(squirrel.Eq{"fakt_trade_name": filter.FaktTradeMethod})
	}

	// Create a separate count query with the same conditions
	countBuilder := psql.Select("COUNT(*)").From("contracts")

	if len(filter.Regions) > 0 {
		countBuilder = countBuilder.Where(squirrel.Eq{"region_id": filter.Regions})
	}

	if filter.Year > 0 {
		countBuilder = countBuilder.Where(squirrel.Eq{"fin_year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		countBuilder = countBuilder.Where(squirrel.Eq{"fakt_trade_name": filter.FaktTradeMethod})
	}

	countQuery, countArgs, err := countBuilder.ToSql()
	if err != nil {
		return nil, 0, err
	}

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if !filter.IsFetchAll {
		if filter.Limit > 0 {
			whereBuilder = whereBuilder.Limit(uint64(filter.Limit))
		}
		if filter.Offset > 0 {
			whereBuilder = whereBuilder.Offset(uint64(filter.Offset))
		}
	}

	query, args, err := whereBuilder.ToSql()
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var contracts []models.Contract
	for rows.Next() {
		var contract models.Contract
		if err := rows.Scan(
			&contract.ID,
			&contract.ContractNumberSys,
			&contract.CrDate,
			&contract.LastUpdateDate,
			&contract.ContractSum,
			&contract.FaktSum,
			&contract.RootID,
			&contract.ParentID,
			&contract.FinYear,
			&contract.CustomerBIN,
			&contract.SupplierBIN,
			&contract.CustomerLegalAddress,
			&contract.SupplierLegalAddress,
			&contract.RegionID,
			&contract.FaktTradeName,
		); err != nil {
			return nil, 0, err
		}
		contracts = append(contracts, contract)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return contracts, total, nil
}

func (r *Repository) GetContractPayments(ctx context.Context) ([]models.ContractPayment, int, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

	columns := []string{
		"contract_id", "pay_date::text", "pay_sum",
	}

	query, args, err := psql.Select(columns...).From("contract_payments").ToSql()
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var payments []models.ContractPayment
	for rows.Next() {
		var payment models.ContractPayment
		if err := rows.Scan(
			&payment.ContractID,
			&payment.PayDate,
			&payment.PaySum,
		); err != nil {
			return nil, 0, err
		}
		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return payments, len(payments), nil
}
