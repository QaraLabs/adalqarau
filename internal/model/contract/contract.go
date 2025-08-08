package contract

import (
	"encoding/json"
	"strconv"

	"github.com/DACA-Project/daca-api/internal/model/company"

	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
)

type Contract struct {
	ID                    int64            `json:"id"                    db:"id"                        yaml:"id"`
	ContractSum           float64          `json:"contractSum"           db:"contract_sum"              yaml:"contract_sum"`
	FaktSum               float64          `json:"faktSum"               db:"fakt_sum"                  yaml:"fakt_sum"`
	RootID                int64            `json:"rootId"                db:"root_id"                   yaml:"root_id"`
	ParentID              int64            `json:"parentId"              db:"parent_id"                 yaml:"parent_id"`
	RefContractYearTypeID int64            `json:"refContractYearTypeId" db:"ref_contract_year_type_id" yaml:"ref_contract_year_type_id"`
	CustomerBIN           string           `json:"customerBin"           db:"customer_bin"              yaml:"customer_bin"`
	SupplierBIN           string           `json:"supplierBiin"          db:"supplier_bin"              yaml:"supplier_bin"`
	CrDate                string           `json:"crdate"                db:"crdate"                    yaml:"crdate"`
	LastUpdateDate        string           `json:"lastUpdateDate"        db:"last_update_date"          yaml:"last_update_date"`
	FinYear               int              `json:"finYear"               db:"fin_year"                  yaml:"fin_year"`
	RefContractStatusID   int64            `json:"refContractStatusId"   db:"ref_contract_status_id"    yaml:"ref_contract_status_id"`
	RefSubjectTypeID      int64            `json:"refSubjectTypeId"      db:"ref_subject_type_id"       yaml:"ref_subject_type_id"`
	RefContractTypeID     int64            `json:"refContractTypeId"     db:"ref_contract_type_id"      yaml:"ref_contract_type_id"`
	CustomerLegalAddress  string           `json:"customerLegalAddress"  db:"customer_legal_address"    yaml:"customer_legal_address"`
	SupplierLegalAddress  string           `json:"supplierLegalAddress"  db:"supplier_legal_address"    yaml:"supplier_legal_address"`
	Supplier              company.Company  `json:"Supplier"              db:"-"                         yaml:"supplier"`
	Customer              company.Company  `json:"Customer"              db:"-"                         yaml:"customer"`
	Acts                  []Act            `json:"Acts"                  db:"-"                         yaml:"acts"`
	ContractNumberSys     string           `json:"contractNumberSys"     db:"contract_number_sys"       yaml:"contract_number_sys"`
	ContractPayments      []Payment        `json:"ContractPayment"       db:"-"                         yaml:"contract_payments"`
	RegionID              int32            `json:"regionId"              db:"region_id"                 yaml:"region_id"`
	FaktTradeMethods      FaktTradeMethods `json:"FaktTradeMethods"      db:"-"                         yaml:"fakt_trade_methods"`
	FaktTradeName         string           `json:"faktTradeName"         db:"fakt_trade_name"           yaml:"fakt_trade_name"`
	ContractUnits         []Unit           `json:"ContractUnits"         db:"-"                         yaml:"contract_units"`
	TrdBuy                TrdBuy           `json:"TrdBuy"                db:"-"                         yaml:"trd_buy"`
}

type TrdBuy struct {
	TotalSum float64 `json:"totalSum" db:"plan_sum"`
}

type FaktTradeMethods struct {
	NameRu string `json:"nameRu" db:"fakt_trade_name"`
}

type Act struct {
	TypeAct int64 `json:"typeAct" db:"type_act"`
}

type Unit struct {
	Plans *Plan `json:"Plans" db:"-"`
}

func (c *Contract) UnmarshalJSON(data []byte) error {
	type ContractJSON struct {
		ID                    int64            `json:"id"`
		ContractSum           interface{}      `json:"contractSum"`
		FaktSum               interface{}      `json:"faktSum"`
		RootID                int64            `json:"rootId"`
		ParentID              int64            `json:"parentId"`
		RefContractYearTypeID int64            `json:"refContractYearTypeId"`
		CustomerBIN           string           `json:"customerBin"`
		SupplierBIN           string           `json:"supplierBiin"`
		CrDate                string           `json:"crdate"`
		LastUpdateDate        string           `json:"lastUpdateDate"`
		FinYear               int              `json:"finYear"`
		RefContractStatusID   int64            `json:"refContractStatusId"`
		RefSubjectTypeID      int64            `json:"refSubjectTypeId"`
		RefContractTypeID     int64            `json:"refContractTypeId"`
		CustomerLegalAddress  string           `json:"customerLegalAddress"`
		SupplierLegalAddress  string           `json:"supplierLegalAddress"`
		Supplier              company.Company  `json:"Supplier"`
		Customer              company.Company  `json:"Customer"`
		Acts                  []Act            `json:"Acts"`
		ContractNumberSys     string           `json:"contractNumberSys"`
		ContractPayments      []Payment        `json:"ContractPayment"`
		RegionID              int32            `json:"regionId"`
		FaktTradeMethods      FaktTradeMethods `json:"FaktTradeMethods"`
		FaktTradeName         string           `json:"faktTradeName"`
		ContractUnits         []Unit           `json:"ContractUnits"`
		TrdBuy                TrdBuy           `json:"TrdBuy"`
	}

	var aux ContractJSON
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	parseFloat := func(val interface{}) float64 {
		switch v := val.(type) {
		case float64:
			return v
		case string:
			f, _ := strconv.ParseFloat(v, 64)
			return f
		case int:
			return float64(v)
		default:
			return 0
		}
	}

	*c = Contract{
		ID:                    aux.ID,
		ContractSum:           parseFloat(aux.ContractSum),
		FaktSum:               parseFloat(aux.FaktSum),
		RootID:                aux.RootID,
		ParentID:              aux.ParentID,
		RefContractYearTypeID: aux.RefContractYearTypeID,
		CustomerBIN:           aux.CustomerBIN,
		SupplierBIN:           aux.SupplierBIN,
		CrDate:                aux.CrDate,
		LastUpdateDate:        aux.LastUpdateDate,
		FinYear:               aux.FinYear,
		RefContractStatusID:   aux.RefContractStatusID,
		RefSubjectTypeID:      aux.RefSubjectTypeID,
		RefContractTypeID:     aux.RefContractTypeID,
		CustomerLegalAddress:  aux.CustomerLegalAddress,
		SupplierLegalAddress:  aux.SupplierLegalAddress,
		Supplier:              aux.Supplier,
		Customer:              aux.Customer,
		Acts:                  aux.Acts,
		ContractNumberSys:     aux.ContractNumberSys,
		ContractPayments:      aux.ContractPayments,
		RegionID:              aux.RegionID,
		FaktTradeMethods:      aux.FaktTradeMethods,
		FaktTradeName:         aux.FaktTradeName,
		ContractUnits:         aux.ContractUnits,
		TrdBuy:                aux.TrdBuy,
	}

	return nil
}

func (c *Contract) ToContractsProto(
	contracts []Contract,
) []*pb_shared.Contract {
	pbContracts := make([]*pb_shared.Contract, len(contracts))
	for i, contract := range contracts {
		pbContracts[i] = &pb_shared.Contract{
			Id:             contract.ID,
			ContractSum:    contract.ContractSum,
			FaktSum:        contract.FaktSum,
			RootId:         contract.RootID,
			ParentId:       contract.ParentID,
			CustomerBin:    contract.CustomerBIN,
			SupplierBin:    contract.SupplierBIN,
			Crdate:         contract.CrDate,
			LastUpdateDate: contract.LastUpdateDate,
			FinYear:        int32(contract.FinYear),
		}
	}
	return pbContracts
}
