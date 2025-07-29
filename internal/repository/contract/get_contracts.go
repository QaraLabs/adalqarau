package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/contract"
	"github.com/DACA-Project/daca-api/internal/model/export"

	"github.com/Masterminds/squirrel"
)

func (r *Repository) GetContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]contract.Contract, int, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

	columns := []string{
		"id", "contract_number_sys", "crdate::text", "last_update_date::text",
		"contract_sum", "fakt_sum", "root_id", "parent_id",
		"fin_year", "customer_bin", "supplier_bin",
		"customer_legal_address", "supplier_legal_address",
		"region_id", "fakt_trade_name",
	}

	baseQuery := psql.Select(columns...).From("contracts")
	whereBuilder := applyFilters(baseQuery, filter)

	total, err := r.getContractsCount(ctx, psql, filter)
	if err != nil {
		return nil, 0, err
	}

	if !filter.IsFetchAll {
		whereBuilder = applyPagination(whereBuilder, filter)
	}

	contracts, err := r.executeContractsQuery(ctx, whereBuilder)
	if err != nil {
		return nil, 0, err
	}

	return contracts, total, nil
}

func applyFilters(
	baseQuery squirrel.SelectBuilder,
	filter export.GetIndicatorFilter,
) squirrel.SelectBuilder {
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

	return whereBuilder
}

func (r *Repository) getContractsCount(
	ctx context.Context,
	psql squirrel.StatementBuilderType,
	filter export.GetIndicatorFilter,
) (int, error) {
	countBuilder := psql.Select("COUNT(*)").From("contracts")
	countBuilder = applyFilters(countBuilder, filter)

	countQuery, countArgs, err := countBuilder.ToSql()
	if err != nil {
		return 0, err
	}

	var total int
	if err = r.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return 0, err
	}

	return total, nil
}

func applyPagination(
	whereBuilder squirrel.SelectBuilder,
	filter export.GetIndicatorFilter,
) squirrel.SelectBuilder {
	if filter.Limit > 0 {
		whereBuilder = whereBuilder.Limit(uint64(filter.Limit))
	}
	if filter.Offset > 0 {
		whereBuilder = whereBuilder.Offset(uint64(filter.Offset))
	}
	return whereBuilder
}

func (r *Repository) executeContractsQuery(
	ctx context.Context,
	whereBuilder squirrel.SelectBuilder,
) ([]contract.Contract, error) {
	query, args, err := whereBuilder.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []contract.Contract
	for rows.Next() {
		var contract contract.Contract
		if err = rows.Scan(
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
			return nil, err
		}
		contracts = append(contracts, contract)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return contracts, nil
}

func (r *Repository) GetContractPayments(
	ctx context.Context,
) ([]contract.ContractPayment, int, error) {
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

	var payments []contract.ContractPayment
	for rows.Next() {
		var payment contract.ContractPayment
		if err = rows.Scan(
			&payment.ContractID,
			&payment.PayDate,
			&payment.PaySum,
		); err != nil {
			return nil, 0, err
		}
		payments = append(payments, payment)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return payments, len(payments), nil
}
