package indicator

const (
	DirectAwardConcentration   = "DIRECT_AWARD_CONCENTRATION"
	RepeatedNeed               = "REPEATED_NEED"
	MultiSupplierFragmentation = "MULTI_SUPPLIER_FRAGMENTATION"
	PaymentWithoutAct          = "PAYMENT_WITHOUT_ACT"
	SharedSupplierContacts     = "SHARED_SUPPLIER_CONTACTS"
	AnomalousPrepayment        = "ANOMALOUS_PREPAYMENT"
)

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
