package repository

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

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
