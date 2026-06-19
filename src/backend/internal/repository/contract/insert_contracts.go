package contract

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) InsertContracts(ctx context.Context, contracts []contract.Contract) error {
	const op = "contract.Repository.InsertContracts"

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
		"fakt_trade_name_kk",
		"trd_buy_id",
		"trd_buy_number_anno",
	)

	for _, c := range contracts {
		insertBuilder = insertBuilder.Values(
			c.ID,
			c.ContractSum,
			c.FaktSum,
			c.RootID,
			c.ParentID,
			c.CustomerBIN,
			c.SupplierBIN,
			c.CrDate,
			c.LastUpdateDate,
			c.FinYear,
			c.RefContractYearTypeID,
			c.RefContractStatusID,
			c.RefSubjectTypeID,
			c.RefContractTypeID,
			c.Supplier.Organizer == 1,
			c.ContractNumberSys,
			c.SupplierLegalAddress,
			c.CustomerLegalAddress,
			c.RegionID,
			c.FaktTradeMethods.NameRu,
			resolveFaktTradeNameKk(c),
			c.TrdBuyID,
			c.TrdBuyNumberAnno,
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
	            fakt_trade_name = EXCLUDED.fakt_trade_name,
	            fakt_trade_name_kk = EXCLUDED.fakt_trade_name_kk,
	            trd_buy_id = EXCLUDED.trd_buy_id,
	            trd_buy_number_anno = EXCLUDED.trd_buy_number_anno
	        WHERE (contracts.contract_sum, contracts.fakt_sum, contracts.root_id, contracts.parent_id,
	            contracts.customer_bin, contracts.supplier_bin, contracts.crdate, contracts.last_update_date,
	            contracts.fin_year, contracts.ref_contract_year_type_id, contracts.ref_contract_status_id,
	            contracts.ref_subject_type_id, contracts.ref_contract_type_id, contracts.organizer,
	            contracts.contract_number_sys, contracts.supplier_legal_address,
	            contracts.customer_legal_address, contracts.region_id, contracts.fakt_trade_name,
	            contracts.fakt_trade_name_kk, contracts.trd_buy_id, contracts.trd_buy_number_anno)
	        IS DISTINCT FROM
	            (EXCLUDED.contract_sum, EXCLUDED.fakt_sum, EXCLUDED.root_id, EXCLUDED.parent_id,
	            EXCLUDED.customer_bin, EXCLUDED.supplier_bin, EXCLUDED.crdate, EXCLUDED.last_update_date,
	            EXCLUDED.fin_year, EXCLUDED.ref_contract_year_type_id, EXCLUDED.ref_contract_status_id,
	            EXCLUDED.ref_subject_type_id, EXCLUDED.ref_contract_type_id, EXCLUDED.organizer,
	            EXCLUDED.contract_number_sys, EXCLUDED.supplier_legal_address,
	            EXCLUDED.customer_legal_address, EXCLUDED.region_id, EXCLUDED.fakt_trade_name,
	            EXCLUDED.fakt_trade_name_kk, EXCLUDED.trd_buy_id, EXCLUDED.trd_buy_number_anno)
	    `)

	query, args, err := insertBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if _, err = r.pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// InsertContractsTx inserts contracts within an existing transaction.
func (r *Repository) InsertContractsTx(
	ctx context.Context,
	tx pgx.Tx,
	contracts []contract.Contract,
) error {
	const op = "contract.Repository.InsertContractsTx"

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
		"fakt_trade_name_kk",
		"trd_buy_id",
		"trd_buy_number_anno",
	)

	for _, c := range contracts {
		insertBuilder = insertBuilder.Values(
			c.ID,
			c.ContractSum,
			c.FaktSum,
			c.RootID,
			c.ParentID,
			c.CustomerBIN,
			c.SupplierBIN,
			c.CrDate,
			c.LastUpdateDate,
			c.FinYear,
			c.RefContractYearTypeID,
			c.RefContractStatusID,
			c.RefSubjectTypeID,
			c.RefContractTypeID,
			c.Supplier.Organizer == 1,
			c.ContractNumberSys,
			c.SupplierLegalAddress,
			c.CustomerLegalAddress,
			c.RegionID,
			c.FaktTradeMethods.NameRu,
			resolveFaktTradeNameKk(c),
			c.TrdBuyID,
			c.TrdBuyNumberAnno,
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
	            fakt_trade_name = EXCLUDED.fakt_trade_name,
	            fakt_trade_name_kk = EXCLUDED.fakt_trade_name_kk,
	            trd_buy_id = EXCLUDED.trd_buy_id,
	            trd_buy_number_anno = EXCLUDED.trd_buy_number_anno
	        WHERE (contracts.contract_sum, contracts.fakt_sum, contracts.root_id, contracts.parent_id,
	            contracts.customer_bin, contracts.supplier_bin, contracts.crdate, contracts.last_update_date,
	            contracts.fin_year, contracts.ref_contract_year_type_id, contracts.ref_contract_status_id,
	            contracts.ref_subject_type_id, contracts.ref_contract_type_id, contracts.organizer,
	            contracts.contract_number_sys, contracts.supplier_legal_address,
	            contracts.customer_legal_address, contracts.region_id, contracts.fakt_trade_name,
	            contracts.fakt_trade_name_kk, contracts.trd_buy_id, contracts.trd_buy_number_anno)
	        IS DISTINCT FROM
	            (EXCLUDED.contract_sum, EXCLUDED.fakt_sum, EXCLUDED.root_id, EXCLUDED.parent_id,
	            EXCLUDED.customer_bin, EXCLUDED.supplier_bin, EXCLUDED.crdate, EXCLUDED.last_update_date,
	            EXCLUDED.fin_year, EXCLUDED.ref_contract_year_type_id, EXCLUDED.ref_contract_status_id,
	            EXCLUDED.ref_subject_type_id, EXCLUDED.ref_contract_type_id, EXCLUDED.organizer,
	            EXCLUDED.contract_number_sys, EXCLUDED.supplier_legal_address,
	            EXCLUDED.customer_legal_address, EXCLUDED.region_id, EXCLUDED.fakt_trade_name,
	            EXCLUDED.fakt_trade_name_kk, EXCLUDED.trd_buy_id, EXCLUDED.trd_buy_number_anno)
	    `)

	query, args, err := insertBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if _, err = tx.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func resolveFaktTradeNameKk(c contract.Contract) string {
	if c.FaktTradeNameKk != "" {
		return c.FaktTradeNameKk
	}
	return c.FaktTradeMethods.NameKk
}
