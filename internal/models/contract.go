package models

import (
	"encoding/json"
	"strconv"
)

type Contract struct {
	ID                    int64             `json:"id" db:"id"`
	ContractSum           float64           `json:"contractSum" db:"contract_sum"`
	FaktSum               float64           `json:"faktSum" db:"fakt_sum"`
	RootID                int64             `json:"rootId" db:"root_id"`
	ParentID              int64             `json:"parentId" db:"parent_id"`
	RefContractYearTypeID int64             `json:"refContractYearTypeId" db:"ref_contract_year_type_id"`
	CustomerBIN           string            `json:"customerBin" db:"customer_bin"`
	SupplierBIN           string            `json:"supplierBiin" db:"supplier_bin"`
	CrDate                string            `json:"crdate" db:"crdate"`
	LastUpdateDate        string            `json:"lastUpdateDate" db:"last_update_date"`
	FinYear               int               `json:"finYear" db:"fin_year"`
	RefContractStatusID   int64             `json:"refContractStatusId" db:"ref_contract_status_id"`
	RefSubjectTypeID      int64             `json:"refSubjectTypeId" db:"ref_subject_type_id"`
	RefContractTypeID     int64             `json:"refContractTypeId" db:"ref_contract_type_id"`
	CustomerLegalAddress  string            `json:"customerLegalAddress" db:"customer_legal_address"`
	SupplierLegalAddress  string            `json:"supplierLegalAddress" db:"supplier_legal_address"`
	Supplier              Company           `json:"Supplier" db:"-"`
	Customer              Company           `json:"Customer" db:"-"`
	Acts                  []Act             `json:"Acts" db:"-"`
	ContractNumberSys     string            `json:"contractNumberSys" db:"contract_number_sys"`
	ContractPayments      []ContractPayment `json:"ContractPayment" db:"-"`
	RegionID              int32             `json:"regionId" db:"region_id"`
	FaktTradeMethods      FaktTradeMethods  `json:"FaktTradeMethods" db:"-"`
	FaktTradeName         string            `json:"faktTradeName" db:"fakt_trade_name"`
	ContractUnits         []ContractUnit    `json:"ContractUnits" db:"-"`
	PlanSum               float64           `json:"PlanSum" db:"plan_sum"`
	TrdBuy                TrdBuy            `json:"TrdBuy" db:"-"`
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

type ContractUnit struct {
	Plans *Plan `json:"Plans" db:"-"`
}

func (c *Contract) UnmarshalJSON(data []byte) error {
	type Alias Contract
	aux := &struct {
		ContractSum interface{} `json:"contractSum"`
		FaktSum     interface{} `json:"faktSum"`
		TrdBuy      struct {
			TotalSum interface{} `json:"totalSum"`
		} `json:"TrdBuy"`
		*Alias
	}{
		Alias: (*Alias)(c),
	}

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

	c.ContractSum = parseFloat(aux.ContractSum)
	c.FaktSum = parseFloat(aux.FaktSum)
	c.PlanSum = parseFloat(aux.TrdBuy.TotalSum)

	return nil
}
