package suspiciouscontracts

import (
	"errors"
	"time"
)

var ErrUnknownStatusID = errors.New("unknown suspicious contract status ID")

var ErrContractNotFound = errors.New("contract not found")
var ErrRecalculationPending = errors.New("suspicious contract recalculation will resume from checkpoint")

type FactorBreakdown struct {
	Factor       string  `json:"factor"`
	Weight       float64 `json:"weight"`
	Value        int     `json:"value"`
	Contribution float64 `json:"contribution"`
	Available    bool    `json:"available"`
}

type IndicatorWeightInfo struct {
	IndicatorID   string    `json:"indicatorId"`
	Label         string    `json:"label"`
	BaseWeight    float64   `json:"baseWeight"`
	LearnedWeight float64   `json:"learnedWeight"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type Participant struct {
	SupplierBIN  string `json:"supplierBin"`
	SupplierName string `json:"supplierName"`
	SupplierPID  int64  `json:"supplierPid"`
}

// Reason is a reason of a score as a code and the numbers it names, without
// wording. See ScoreReason of the API for the codes and their numbers.
type Reason struct {
	Code         string             `json:"code"`
	Numbers      map[string]float64 `json:"numbers"`
	ContactTypes []string           `json:"contact_types"`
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
	Reasons         []Reason          `json:"reasons"`
	FactorBreakdown []FactorBreakdown `json:"factorBreakdown"`
	// AlgorithmVersion is the version of the formula that gave the score.
	AlgorithmVersion int `json:"algorithmVersion"`
}

type ScoreHistoryPoint struct {
	Score            int       `json:"score"`
	RiskLevel        string    `json:"riskLevel"`
	CalculatedAt     time.Time `json:"calculatedAt"`
	AlgorithmVersion int       `json:"algorithmVersion"`
}

type ExecutionDetails struct {
	ContractID          int64
	StatusID            int64
	StatusName          string
	StatusNameKk        string
	Deleted             bool
	ActualSum           float64
	CancellationBasisID int64
	CancellationBasis   string
	CancellationBasisKk string
	SignedAt            string
	ElectronicEndAt     string
	PlannedExecutionAt  string
	ActualExecutionAt   string
	EndedAt             string
	Currency            string
	ExchangeRate        float64
	Events              []ExecutionEvent
	Amendments          []Amendment
}

type ExecutionEvent struct {
	Type         string
	SourceID     int64
	ContractID   int64
	Date         string
	Amount       float64
	Currency     string
	ExchangeRate float64
	Number       string
	StatusID     int64
	StatusName   string
	StatusNameKk string
	Revoked      bool
	OverdueDays  int32
	FineSum      float64
}

type Amendment struct {
	ContractID     int64
	ParentID       int64
	ContractTypeID int64
	ContractSum    float64
	ActualSum      float64
	StatusID       int64
	StatusName     string
	StatusNameKk   string
	SignedAt       string
	UpdatedAt      string
	Deleted        bool
}

type ListFilter struct {
	ContractID       *int64
	Page             int
	PageSize         int
	RegionID         *int
	AllowedRegionIDs []int64 // from user context — restricts query scope
	FromDate         *time.Time
	ToDate           *time.Time
	MinScore         *int
	MaxScore         *int
	Years            []int32
	Months           []int32
	RegionIDs        []int32
	TradeMethods     []string
	CustomerName     string
	RiskLevel        string
	CustomerBIN      string
	SupplierName     string
	SupplierBIN      string
	TenderID         string
	FaktTradeMethod  string
	StatusIDs        []int64
	SortBy           string
	SortOrder        string
}
