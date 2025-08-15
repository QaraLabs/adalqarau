package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/contract"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) InsertContracts(ctx context.Context, contracts []contract.Contract) error {
	if len(contracts) == 0 {
		return nil
	}

	insertBuilder := squirrel.Insert("contracts").Columns(
		"id",
		"contract_sum",
		"fakt_sum",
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
		"contract_number_sys",
		"supplier_legal_address",
		"customer_legal_address",
		"region_id",
		"fakt_trade_name",
	)

	for _, contract := range contracts {
		insertBuilder = insertBuilder.Values(
			contract.ID,
			contract.ContractSum,
			contract.FaktSum,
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
			contract.Supplier.Organizer == 1,
			contract.ContractNumberSys,
			contract.SupplierLegalAddress,
			contract.CustomerLegalAddress,
			contract.RegionID,
			contract.FaktTradeMethods.NameRu,
		)
	}

	insertBuilder = insertBuilder.Suffix(`
        ON CONFLICT (id) DO UPDATE SET
            contract_sum = EXCLUDED.contract_sum,
            fakt_sum = EXCLUDED.fakt_sum,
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
            contract_number_sys = EXCLUDED.contract_number_sys,
            supplier_legal_address = EXCLUDED.supplier_legal_address,
            customer_legal_address = EXCLUDED.customer_legal_address,
            region_id = EXCLUDED.region_id,
            fakt_trade_name = EXCLUDED.fakt_trade_name
    `)

	query, args, err := insertBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx, query, args...)
	return err
}

// InsertContractsTx inserts contracts within an existing transaction.
func (r *Repository) InsertContractsTx(
	ctx context.Context,
	tx pgx.Tx,
	contracts []contract.Contract,
) error {
	if len(contracts) == 0 {
		return nil
	}

	insertBuilder := squirrel.Insert("contracts").Columns(
		"id",
		"contract_sum",
		"fakt_sum",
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
		"contract_number_sys",
		"supplier_legal_address",
		"customer_legal_address",
		"region_id",
		"fakt_trade_name",
	)

	for _, contract := range contracts {
		insertBuilder = insertBuilder.Values(
			contract.ID,
			contract.ContractSum,
			contract.FaktSum,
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
			contract.Supplier.Organizer == 1,
			contract.ContractNumberSys,
			contract.SupplierLegalAddress,
			contract.CustomerLegalAddress,
			contract.RegionID,
			contract.FaktTradeMethods.NameRu,
		)
	}

	insertBuilder = insertBuilder.Suffix(`
        ON CONFLICT (id) DO UPDATE SET
            contract_sum = EXCLUDED.contract_sum,
            fakt_sum = EXCLUDED.fakt_sum,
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
            contract_number_sys = EXCLUDED.contract_number_sys,
            supplier_legal_address = EXCLUDED.supplier_legal_address,
            customer_legal_address = EXCLUDED.customer_legal_address,
            region_id = EXCLUDED.region_id,
            fakt_trade_name = EXCLUDED.fakt_trade_name
    `)

	query, args, err := insertBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, query, args...)
	return err
}
