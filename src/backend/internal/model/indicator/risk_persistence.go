package indicator

import (
	"errors"
	"time"
)

var ErrRiskIndicatorNotFound = errors.New("risk indicator not found")

type AccessFlag struct {
	Indicator      string
	Enabled        bool
	AllowedRoleIDs []int32
	Description    string
	UpdatedAt      *time.Time
	Accessible     bool
}

type RiskListFilter struct {
	Year           *int32
	Years          []int32
	Months         []int32
	TradeMethods   []string
	RegionIDs      []int32
	TruCode        *string
	CustomerSearch *string
	CustomerBIN    *string
	SupplierSearch *string
	SupplierBIN    *string
	IDSearch       *string
	IDSearchID     *int64
	ContractID     *string
	TenderID       *string
	SortField      *string
	SortAsc        *bool
	Offset         int32
	Limit          int32
}

type CompanyIdentity struct {
	BIN        string
	Name       string
	FullName   string
	NameKK     string
	FullNameKK string
}

type SeasonalYearEndSpikeRecord struct {
	ID            int64
	Evidence      []byte
	Customer      CompanyIdentity
	Supplier      CompanyIdentity
	Year          int32
	RegionID      int32
	TotalSum      float64
	DecemberSum   float64
	DecemberShare float64
	ContractCount int32
}

type DuplicatePlanCost struct {
	ID             int64
	Evidence       []byte
	Customer       CompanyIdentity
	Supplier       CompanyIdentity
	Year           int32
	RegionID       int32
	RefEnstruCode  string
	RefEnstruName  *string
	RefUnitsCode   string
	DuplicateSum   float64
	DuplicateCount int32
}

type UnitQuantityAnomaly struct {
	ID                   int64
	Evidence             []byte
	ContractID           int64
	ContractPlanID       int64
	Customer             CompanyIdentity
	Supplier             CompanyIdentity
	Year                 int32
	RegionID             int32
	RefEnstruCode        string
	RefEnstruName        *string
	RefUnitsCode         string
	Quantity             float64
	Amount               float64
	UnitPrice            float64
	GroupAvgUnitPrice    float64
	GroupStddevUnitPrice float64
	Zscore               float64
	GroupSize            int32
}

type UnitQuantityComparisonPosition struct {
	ContractID     int64
	ContractPlanID int64
	Customer       CompanyIdentity
	Supplier       CompanyIdentity
	RegionID       int32
	Year           int32
	RefEnstruCode  string
	RefEnstruName  string
	RefUnitsCode   string
	Quantity       float64
	Amount         float64
	UnitPrice      float64
	Suspicious     bool
}

type SeasonalProcessInput struct {
	BusinessTimezone       string
	MinPaymentDate         time.Time
	AsOfExclusive          time.Time
	MinTotalSum            float64
	MinPaymentCount        int32
	DecemberShareThreshold float64
}

type UnitQuantityProcessInput struct {
	MinGroupSize    int32
	ZscoreThreshold float64
}

type MultiSupplierFragmentationProcessInput struct {
	MonthRange int32
	MinSum     float64
	MaxSum     float64
}

type PaymentWithoutActProcessInput struct {
	MinCellContracts     int64
	ActCoverageThreshold float64
	MinimumContractSum   float64
	EarlyPaymentDays     int32
	PaidShareThreshold   float64
}

type AnomalousPrepaymentProcessInput struct {
	MinGroupSize           int64
	MinimumPrepayment      float64
	EarlyPaymentDays       int32
	MinimumRobustDeviation float64
}
