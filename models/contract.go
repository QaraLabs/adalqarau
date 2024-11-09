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
	ContractSum           float64 `json:"contract_sum" db:"contract_sum"`
	ContractSumWnds       float64 `json:"contract_sum_wnds" db:"contract_sum_wnds"`
	FaktSum               float64 `json:"fakt_sum" db:"fakt_sum"`
	FaktSumWnds           float64 `json:"fakt_sum_wnds" db:"fakt_sum_wnds"`
	RootID                int64   `json:"rootId" db:"root_id"`
	ParentID              int64   `json:"parentId" db:"parent_id"`
	RefContractYearTypeID int64   `json:"refContractYearTypeId"`
	CustomerBIN           string  `json:"customerBin"`
	SupplierBIN           string  `json:"supplierBiin"`
	CrDate                string  `json:"crdate"`
	LastUpdateDate        string  `json:"lastUpdateDate"`
	FinYear               int     `json:"finYear"`
}
type ContractDiff struct {
	ID                         int64    `json:"id"`
	LastID                     int64    `json:"last_id"`
	FirstID                    int64    `json:"first_id"`
	ContractSumDiffPercent     *float64 `json:"contract_sum_diff_percent,omitempty"`
	ContractSumWndsDiffPercent *float64 `json:"contract_sum_wnds_diff_percent,omitempty"`
	FaktSumDiffPercent         *float64 `json:"fakt_sum_diff_percent,omitempty"`
	FaktSumWndsDiffPercent     *float64 `json:"fakt_sum_wnds_diff_percent,omitempty"`
	MaxDiffPercent             *float64 `json:"max_diff_percent,omitempty"`
	LastContractURL            string   `json:"last_contract_url,omitempty"`
	FirstContractURL           string   `json:"first_contract_url,omitempty"`
	CalculatedAt               string   `json:"calculated_at,omitempty"`
	IsDeleted                  bool     `json:"is_deleted,omitempty"`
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

	c.ID = aux.ID
	c.RootID = aux.RootID
	c.ParentID = aux.ParentID

	return nil
}
