package suspiciouscontracts

import (
	"errors"
	"time"
)

var ErrUnknownStatusID = errors.New("unknown suspicious contract status ID")

type FactorBreakdown struct {
	Factor       string  `json:"factor"`
	Weight       float64 `json:"weight"`
	Value        int     `json:"value"`
	Contribution float64 `json:"contribution"`
	Precision    float64 `json:"precision"`
}

type ContractVerdict string

const (
	ContractVerdictInReview   ContractVerdict = "IN_REVIEW"
	ContractVerdictInProgress ContractVerdict = "IN_PROGRESS"
	ContractVerdictDone       ContractVerdict = "DONE"
	ContractVerdictCancelled  ContractVerdict = "CANCELLED"
	ContractVerdictResolved   ContractVerdict = "RESOLVED"
	ContractVerdictDismissed  ContractVerdict = "DISMISSED"
)

type IndicatorVerdict string

const (
	IndicatorVerdictConfirmed  IndicatorVerdict = "CONFIRMED"
	IndicatorVerdictIrrelevant IndicatorVerdict = "IRRELEVANT"
)

type IndicatorLearningPhase string

const (
	IndicatorLearningPhasePrecision IndicatorLearningPhase = "PRECISION"
	IndicatorLearningPhaseLogistic  IndicatorLearningPhase = "LOGISTIC"
)

type IndicatorWeightTrend string

const (
	IndicatorWeightTrendStable IndicatorWeightTrend = "STABLE"
	IndicatorWeightTrendUp     IndicatorWeightTrend = "UP"
	IndicatorWeightTrendDown   IndicatorWeightTrend = "DOWN"
)

type ContractIndicatorFeedback struct {
	IndicatorID string           `json:"indicatorId"`
	Verdict     IndicatorVerdict `json:"verdict"`
	Precision   float64          `json:"precision"`
}

type ContractVerdictHistoryItem struct {
	Verdict       ContractVerdict `json:"verdict"`
	Comment       string          `json:"comment"`
	CreatedAt     time.Time       `json:"createdAt"`
	CreatedBy     int64           `json:"createdBy"`
	CreatedByName string          `json:"createdByName"`
}

type IndicatorWeightInfo struct {
	IndicatorID   string                 `json:"indicatorId"`
	Label         string                 `json:"label"`
	BaseWeight    float64                `json:"baseWeight"`
	LearnedWeight float64                `json:"learnedWeight"`
	FeedbackCount int                    `json:"feedbackCount"`
	Precision     float64                `json:"precision"`
	Phase         IndicatorLearningPhase `json:"phase"`
	Trend         IndicatorWeightTrend   `json:"trend"`
	UpdatedAt     time.Time              `json:"updatedAt"`
}

type ContractVerdictUpdate struct {
	ContractID        int64
	Verdict           ContractVerdict
	Comment           string
	IndicatorVerdicts []ContractIndicatorFeedback
	CreatedBy         int64
	CreatedByName     string
}

type Participant struct {
	SupplierBIN  string `json:"supplierBin"`
	SupplierName string `json:"supplierName"`
	SupplierPID  int64  `json:"supplierPid"`
}

type Contract struct {
	ContractID           int64                        `json:"contractId"`
	ContractNumber       string                       `json:"contractNumber"`
	TrdBuyID             int64                        `json:"trdBuyId"`
	CustomerBIN          string                       `json:"customerBin"`
	CustomerName         string                       `json:"customerName"`
	CustomerPID          int64                        `json:"customerPid"`
	SupplierBIN          string                       `json:"supplierBin"`
	SupplierName         string                       `json:"supplierName"`
	SupplierPID          int64                        `json:"supplierPid"`
	Participants         []Participant                `json:"participants"`
	ContractSum          float64                      `json:"contractSum"`
	StatusID             int64                        `json:"statusId"`
	LastUpdateDate       time.Time                    `json:"lastUpdateDate"`
	Score                int                          `json:"score"`
	RiskLevel            string                       `json:"riskLevel"`
	TopReasons           []string                     `json:"topReasons"`
	FactorBreakdown      []FactorBreakdown            `json:"factorBreakdown"`
	ContractVerdict      ContractVerdict              `json:"contractVerdict"`
	VerdictComment       string                       `json:"verdictComment"`
	VerdictUpdatedAt     *time.Time                   `json:"verdictUpdatedAt"`
	VerdictUpdatedBy     int64                        `json:"verdictUpdatedBy"`
	VerdictUpdatedByName string                       `json:"verdictUpdatedByName"`
	IndicatorFeedback    []ContractIndicatorFeedback  `json:"indicatorFeedback"`
	VerdictHistory       []ContractVerdictHistoryItem `json:"verdictHistory"`
}

type ScoreHistoryPoint struct {
	Score        int       `json:"score"`
	RiskLevel    string    `json:"riskLevel"`
	CalculatedAt time.Time `json:"calculatedAt"`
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
	RiskLevel        string
	CustomerBIN      string
	SupplierBIN      string
	FaktTradeMethod  string
	StatusIDs        []int64
	SortBy           string
	SortOrder        string
}
