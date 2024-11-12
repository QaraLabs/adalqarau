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
