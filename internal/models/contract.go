package models

import (
	"encoding/json"
	"strconv"
)

type ContractSortCriteria int

const (
	ContractSumDiffPercent ContractSortCriteria = iota
	ContractSumWndsDiffPercent
	FaktSumDiffPercent
	FaktSumWndsDiffPercent
)

func (c ContractSortCriteria) String() string {
	return [...]string{
		"contract_sum_diff_percent",
		"contract_sum_wnds_diff_percent",
		"fakt_sum_diff_percent",
		"fakt_sum_wnds_diff_percent",
	}[c]
}

type Contract struct {
	ID                    int64   `json:"id" db:"id"`
	ContractSum           float64 `json:"contractSum" db:"contract_sum"`
	ContractSumWnds       float64 `json:"contractSumWnds" db:"contract_sum_wnds"`
	FaktSum               float64 `json:"faktSum" db:"fakt_sum"`
	FaktSumWnds           float64 `json:"faktSumWnds" db:"fakt_sum_wnds"`
	RootID                int64   `json:"rootId" db:"root_id"`
	ParentID              int64   `json:"parentId" db:"parent_id"`
	RefContractYearTypeID int64   `json:"refContractYearTypeId" db:"ref_contract_year_type_id"`
	CustomerBIN           string  `json:"customerBin" db:"customer_bin"`
	SupplierBIN           string  `json:"supplierBiin" db:"supplier_biin"`
	CrDate                string  `json:"crdate" db:"crdate"`
	LastUpdateDate        string  `json:"lastUpdateDate" db:"last_update_date"`
	FinYear               int     `json:"finYear" db:"fin_year"`
}

func (c *Contract) UnmarshalJSON(data []byte) error {
	type Alias Contract
	aux := &struct {
		ContractSum     string `json:"contractSum"`
		ContractSumWnds string `json:"contractSumWnds"`
		FaktSum         string `json:"faktSum"`
		FaktSumWnds     string `json:"faktSumWnds"`
		*Alias
	}{
		Alias: (*Alias)(c),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	var err error
	if c.ContractSum, err = strconv.ParseFloat(aux.ContractSum, 64); err != nil {
		return err
	}
	if c.ContractSumWnds, err = strconv.ParseFloat(aux.ContractSumWnds, 64); err != nil {
		return err
	}
	if c.FaktSum, err = strconv.ParseFloat(aux.FaktSum, 64); err != nil {
		return err
	}
	if c.FaktSumWnds, err = strconv.ParseFloat(aux.FaktSumWnds, 64); err != nil {
		return err
	}

	return nil
}
