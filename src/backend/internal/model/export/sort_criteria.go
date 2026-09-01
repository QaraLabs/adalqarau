package export

type SortOrder int32

const (
	SortOrderUnspecified SortOrder = iota
	SortOrderAscending
	SortOrderDescending
)

type SortIndicator int32

const (
	SortIndicatorUnspecified SortIndicator = iota
	SortIndicatorContractSumIncrease
	SortIndicatorPartnershipIntensity
	SortIndicatorAcceleratedPayments
	SortIndicatorSuperDumping
	SortIndicatorMinimalDumping
	SortIndicatorJointBidders
	SortIndicatorAnomalousPrices
	SortIndicatorContractFragmentation
	SortIndicatorSeasonalYearEndSpike
	SortIndicatorDuplicatePlanCosts
	SortIndicatorUnitQuantityAnomalies
	SortIndicatorDeprecatedPrepaymentMultiplier
	SortIndicatorPaymentContractDelta
	SortIndicatorSuspiciousContracts
	SortIndicatorDirectAwardConcentration
	SortIndicatorRepeatedNeed
	SortIndicatorMultiSupplierFragmentation
	SortIndicatorPaymentWithoutAct
	SortIndicatorSharedSupplierContacts
	SortIndicatorAnomalousPrepayment
)

const SortIndicatorAll SortIndicator = 99

type SortCriteria struct {
	// Snake-case keys preserve the JSON shape historically written by protobuf SortCriteria.
	SortField string        `json:"sort_field"`
	SortOrder SortOrder     `json:"sort_order"`
	Indicator SortIndicator `json:"indicator"`
}
