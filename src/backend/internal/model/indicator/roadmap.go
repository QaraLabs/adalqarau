package indicator

const (
	DirectAwardConcentration   = "DIRECT_AWARD_CONCENTRATION"
	RepeatedNeed               = "REPEATED_NEED"
	MultiSupplierFragmentation = "MULTI_SUPPLIER_FRAGMENTATION"
	PaymentWithoutAct          = "PAYMENT_WITHOUT_ACT"
	SharedSupplierContacts     = "SHARED_SUPPLIER_CONTACTS"
	AnomalousPrepayment        = "ANOMALOUS_PREPAYMENT"
)

type RoadmapSignal struct {
	Indicator       string             `json:"indicator"`
	ID              int64              `json:"id"`
	Customer        *CompanyIdentity   `json:"customer"`
	Suppliers       []CompanyIdentity  `json:"suppliers"`
	Year            int32              `json:"year"`
	RegionID        int32              `json:"region_id"`
	ContractIDs     []int64            `json:"contract_ids"`
	ContractPlanIDs []int64            `json:"contract_plan_ids"`
	RefEnstruCode   string             `json:"ref_enstru_code"`
	RefEnstruName   string             `json:"ref_enstru_name"`
	RefUnitsCode    string             `json:"ref_units_code"`
	AmountMetrics   map[string]float64 `json:"amount_metrics"`
	ShareMetrics    map[string]float64 `json:"share_metrics"`
	CountMetrics    map[string]int64   `json:"count_metrics"`
}

const (
	KeyDirectAwardConcentration   = "direct_award_concentration"
	KeyRepeatedNeed               = "repeated_need"
	KeyMultiSupplierFragmentation = "multi_supplier_fragmentation"
	KeyPaymentWithoutAct          = "payment_without_act"
	KeySharedSupplierContacts     = "shared_supplier_contacts"
	KeyAnomalousPrepayment        = "anomalous_prepayment"
)

const (
	PaymentWithoutActMinCellContracts     = 30
	PaymentWithoutActCoverageThreshold    = 0.80
	PaymentWithoutActMinimumContractSum   = 10_000_000
	PaymentWithoutActEarlyPaymentDays     = 30
	PaymentWithoutActPaidShareThreshold   = 0.80
	AnomalousPrepaymentMinGroupSize       = 30
	AnomalousPrepaymentMinimumPercentage  = 50
	AnomalousPrepaymentEarlyPaymentDays   = 15
	AnomalousPrepaymentMinimumRobustScore = 3
)
