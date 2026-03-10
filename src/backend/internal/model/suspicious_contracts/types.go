package suspicious_contracts

import "time"

type FactorBreakdown struct {
	Factor       string  `json:"factor"`
	Weight       float64 `json:"weight"`
	Value        int     `json:"value"`
	Contribution float64 `json:"contribution"`
}

type Participant struct {
	SupplierBIN  string `json:"supplierBin"`
	SupplierName string `json:"supplierName"`
	SupplierPID  int64  `json:"supplierPid"`
}

type Contract struct {
	ContractID      int64             `json:"contractId"`
	ContractNumber  string            `json:"contractNumber"`
	TrdBuyID        int64             `json:"trdBuyId"`
	CustomerBIN     string            `json:"customerBin"`
	CustomerName    string            `json:"customerName"`
	CustomerPID     int64             `json:"customerPid"`
	SupplierBIN     string            `json:"supplierBin"`
	SupplierName    string            `json:"supplierName"`
	SupplierPID     int64             `json:"supplierPid"`
	Participants    []Participant     `json:"participants"`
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
	FaktTradeMethod  string
	StatusIDs        []int64
	SortBy           string
	SortOrder        string
}
