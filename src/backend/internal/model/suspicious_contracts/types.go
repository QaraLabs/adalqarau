package suspicious_contracts

import "time"

type FactorBreakdown struct {
	Factor       string  `json:"factor"`
	Weight       float64 `json:"weight"`
	Value        int     `json:"value"`
	Contribution float64 `json:"contribution"`
}

type Contract struct {
	ContractID      int64             `json:"contractId"`
	ContractNumber  string            `json:"contractNumber"`
	TrdBuyID        int64             `json:"trdBuyId"`
	CustomerBIN     string            `json:"customerBin"`
	SupplierBIN     string            `json:"supplierBin"`
	ContractSum     float64           `json:"contractSum"`
	StatusID        int64             `json:"statusId"`
	LastUpdateDate  time.Time         `json:"lastUpdateDate"`
	Score           int               `json:"score"`
	RiskLevel       string            `json:"riskLevel"`
	TopReasons      []string          `json:"topReasons"`
	FactorBreakdown []FactorBreakdown `json:"factorBreakdown"`
}

type ScoreHistoryPoint struct {
	Score        int       `json:"score"`
	RiskLevel    string    `json:"riskLevel"`
	CalculatedAt time.Time `json:"calculatedAt"`
}

type ListFilter struct {
	Page             int
	PageSize         int
	RegionID         *int
	AllowedRegionIDs []int64 // from user context — restricts query scope
	FromDate         *time.Time
	ToDate           *time.Time
	MinScore         *int
	RiskLevel        string
	CustomerBIN      string
	SupplierBIN      string
	SortBy           string
	SortOrder        string
}
