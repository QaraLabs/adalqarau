package companyindicators

type IndicatorType string

const (
	IndicatorUnspecified                IndicatorType = "unspecified"
	IndicatorAll                        IndicatorType = "all"
	IndicatorSuperDumping               IndicatorType = "super_dumping"
	IndicatorMinimalDumping             IndicatorType = "minimal_dumping"
	IndicatorContractSumIncrease        IndicatorType = "contract_sum_increase"
	IndicatorContractFragmentation      IndicatorType = "contract_fragmentation"
	IndicatorPartnershipIntensity       IndicatorType = "partnership_intensity"
	IndicatorAcceleratedPayments        IndicatorType = "accelerated_payments"
	IndicatorJointBidders               IndicatorType = "joint_bidders"
	IndicatorAnomalousPrices            IndicatorType = "anomalous_prices"
	IndicatorSeasonalYearEndSpike       IndicatorType = "seasonal_year_end_spike"
	IndicatorDuplicatePlanCosts         IndicatorType = "duplicate_plan_costs"
	IndicatorUnitQuantityAnomalies      IndicatorType = "unit_quantity_anomalies"
	IndicatorDirectAwardConcentration   IndicatorType = "direct_award_concentration"
	IndicatorRepeatedNeed               IndicatorType = "repeated_need"
	IndicatorMultiSupplierFragmentation IndicatorType = "multi_supplier_fragmentation"
	IndicatorPaymentWithoutAct          IndicatorType = "payment_without_act"
	IndicatorSharedSupplierContacts     IndicatorType = "shared_supplier_contacts"
	IndicatorAnomalousPrepayment        IndicatorType = "anomalous_prepayment"
)

func ParseIndicatorType(value string) (IndicatorType, bool) {
	indicatorType := IndicatorType(value)
	switch indicatorType {
	case IndicatorUnspecified, IndicatorAll, IndicatorSuperDumping, IndicatorMinimalDumping,
		IndicatorContractSumIncrease, IndicatorContractFragmentation,
		IndicatorPartnershipIntensity, IndicatorAcceleratedPayments, IndicatorJointBidders,
		IndicatorAnomalousPrices, IndicatorSeasonalYearEndSpike, IndicatorDuplicatePlanCosts,
		IndicatorUnitQuantityAnomalies, IndicatorDirectAwardConcentration,
		IndicatorRepeatedNeed, IndicatorMultiSupplierFragmentation, IndicatorPaymentWithoutAct,
		IndicatorSharedSupplierContacts, IndicatorAnomalousPrepayment:
		return indicatorType, true
	default:
		return IndicatorUnspecified, false
	}
}

type CompanyRole string

const (
	CompanyRoleUnspecified       CompanyRole = "unspecified"
	CompanyRoleCustomer          CompanyRole = "customer"
	CompanyRoleSupplier          CompanyRole = "supplier"
	CompanyRoleTenderParticipant CompanyRole = "tender_participant"
)

// IndicatorAppearance represents a single appearance of a company in an indicator.
type IndicatorAppearance struct {
	ID               int64
	IndicatorType    IndicatorType
	Role             CompanyRole
	CounterpartyBIN  string
	CounterpartyName string
	Year             int32
	Details          interface{}
	CreatedAt        string
}

// DumpingContractAppearance represents dumping contract details.
type DumpingContractAppearance struct {
	ID                int64
	DumpingPercentage float64
	TotalPlannedSum   float64
	TotalContractSum  float64
	FaktTradeMethod   string
	CounterpartyBIN   string
	CounterpartyName  string
	Year              int32
	CreatedAt         string
}

// ContractDiffAppearance represents contract difference details.
type ContractDiffAppearance struct {
	ID                     int64
	ContractSumDiffPercent float64
	ContractCount          int32
	FaktTradeMethod        string
	CounterpartyBIN        string
	CounterpartyName       string
	Year                   int32
	CreatedAt              string
}

// CustomerSupplierPairAppearance represents customer-supplier pair details.
type CustomerSupplierPairAppearance struct {
	ID                 int64
	Count              int32
	CustomerPercentage float64
	SupplierPercentage float64
	CounterpartyBIN    string
	CounterpartyName   string
	Year               int32
	CreatedAt          string
}

// ProblematicContractAppearance represents problematic contract details.
type ProblematicContractAppearance struct {
	ID                int64
	ContractNumberSys string
	Crdate            string
	PayDate           string
	ActTypes          []string
	PaySum            float64
	FaktTradeMethod   string
	CounterpartyBIN   string
	CounterpartyName  string
	Year              int32
	CreatedAt         string
}

// IndicatorSummary provides count statistics by indicator type.
type IndicatorSummary struct {
	TotalCount                   int32
	SelectedYearCount            int32
	DumpingContractsCount        int32
	MinimalDumpingContractsCount int32
	ContractDiffCount            int32
	ContractFragmentationCount   int32
	CustomerSupplierPairCount    int32
	ProblematicContractsCount    int32
	FrequentCobiddersCount       int32
	AnomalousPricesCount         int32
	SeasonalYearEndSpikeCount    int32
	DuplicatePlanCostsCount      int32
	UnitQuantityAnomaliesCount   int32
	// Yearly count for partnership intensity.
	CustomerSupplierPairYearlyCount int32
	// Breakdown by group size for the requested year.
	FrequentCobiddersPairsCount   int32
	FrequentCobiddersTriplesCount int32
	// Breakdown by group size (yearly).
	FrequentCobiddersPairsYearlyCount   int32
	FrequentCobiddersTriplesYearlyCount int32
	IndicatorStats                      []IndicatorSummaryStat
}

type IndicatorSummaryStat struct {
	IndicatorType     IndicatorType
	TotalCount        int32
	SelectedYearCount int32
	YearlyCounts      []IndicatorYearCount
	Breakdown         []IndicatorSummaryBreakdown
}

type IndicatorYearCount struct {
	Year  int32
	Count int32
}

type IndicatorSummaryBreakdown struct {
	Key               string
	Label             string
	TotalCount        int32
	SelectedYearCount int32
	YearlyCounts      []IndicatorYearCount
}

type RiskSummary struct {
	RiskScore           int32
	RiskLevel           string
	SuspiciousContracts int32
	HighRiskContracts   int32
	MediumRiskContracts int32
	LowRiskContracts    int32
	Trend               []RiskTrendPoint
}

type RiskTrendPoint struct {
	Period         string
	RiskScore      int32
	RiskLevel      string
	ContractsCount int32
}

// FrequentCobiddersAppearance represents frequent co-bidders details.
type FrequentCobiddersAppearance struct {
	ID                     int64
	JointTenderCount       int32
	ParticipantTotal       int32
	ParticipantPercentage  float64
	CounterpartyPercentage float64
	MaxPercentage          float64
	CounterpartyBIN        string
	CounterpartyName       string
	Year                   int32
	CreatedAt              string
}

// AnomalousPricesAppearance represents anomalous prices details.
type AnomalousPricesAppearance struct {
	ID                   int64
	ContractID           int64
	RefEnstruCode        string
	ActualPrice          float64
	EnstruDeviationPct   *float64
	GoszakupDeviationPct *float64
	CounterpartyBIN      string
	CounterpartyName     string
	Year                 int32
	CreatedAt            string
}

// ContractFragmentationAppearance represents contract fragmentation details.
type ContractFragmentationAppearance struct {
	ID               int64
	RefEnstruCode    string
	FaktTradeMethod  string
	MonthStart       int32
	MonthEnd         int32
	TotalSum         float64
	AvgMonthSum      float64
	MonthsCount      int32
	ContractCount    int32
	CounterpartyBIN  string
	CounterpartyName string
	Year             int32
	CreatedAt        string
}

// CompanyWithIndicatorCounts represents a company with its indicator counts for search results.
type CompanyWithIndicatorCounts struct {
	BIN                        string
	NameRu                     string
	FullNameRu                 string
	NameKk                     string
	FullNameKk                 string
	PID                        int64
	RiskScore                  int32
	RiskLevel                  string
	TotalCount                 int32
	ContractSumIncrease        int32
	PartnershipIntensity       int32
	AcceleratedPayments        int32
	SuperDumping               int32
	MinimalDumping             int32
	JointBidders               int32
	AnomalousPrices            int32
	ContractFragmentation      int32
	SeasonalYearEndSpike       int32
	DuplicatePlanCosts         int32
	UnitQuantityAnomalies      int32
	DirectAwardConcentration   int32
	RepeatedNeed               int32
	MultiSupplierFragmentation int32
	PaymentWithoutAct          int32
	SharedSupplierContacts     int32
	AnomalousPrepayment        int32
}
