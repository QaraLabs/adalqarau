package models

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
	CustomerBIN                string   `json:"customer_bin,omitempty"`
	SupplierBIN                string   `json:"supplier_bin,omitempty"`
	IsDeleted                  bool     `json:"is_deleted,omitempty"`
}
