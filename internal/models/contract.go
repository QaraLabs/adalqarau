package models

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
