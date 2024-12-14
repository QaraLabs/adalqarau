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
	CalculatedAt               string   `json:"calculated_at,omitempty"`
	CustomerBIN                string   `json:"customer_bin,omitempty"`
	SupplierBIN                string   `json:"supplier_bin,omitempty"`
	IsDeleted                  bool     `json:"is_deleted,omitempty"`
	FirstContractSum           *float64 `json:"first_contract_sum,omitempty"`
	LastContractSum            *float64 `json:"last_contract_sum,omitempty"`
	FirstFaktSum               *float64 `json:"first_fakt_sum,omitempty"`
	LastFaktSum                *float64 `json:"last_fakt_sum,omitempty"`
	Customer                   Customer `json:"customer"`
	Supplier                   Supplier `json:"supplier"`
	ContractCount              int      `json:"contract_count"`
}
