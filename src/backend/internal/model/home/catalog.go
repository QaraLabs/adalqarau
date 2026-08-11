package home

import indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"

const (
	IndicatorContractSumIncrease        = indicatormodel.ContractSumIncrease
	IndicatorSuperDumping               = indicatormodel.SuperDumping
	IndicatorMinimalDumping             = indicatormodel.MinimalDumping
	IndicatorAcceleratedPayments        = indicatormodel.AcceleratedPayments
	IndicatorAnomalousPrices            = indicatormodel.AnomalousPrices
	IndicatorContractFragmentation      = indicatormodel.ContractFragmentation
	IndicatorPartnershipIntensity       = indicatormodel.PartnershipIntensity
	IndicatorJointBidders               = indicatormodel.JointBidders
	IndicatorSeasonalYearEndSpike       = indicatormodel.SeasonalYearEndSpike
	IndicatorDuplicatePlanCosts         = indicatormodel.DuplicatePlanCosts
	IndicatorUnitQuantityAnomalies      = indicatormodel.UnitQuantityAnomalies
	IndicatorDirectAwardConcentration   = indicatormodel.DirectAwardConcentration
	IndicatorRepeatedNeed               = indicatormodel.RepeatedNeed
	IndicatorMultiSupplierFragmentation = indicatormodel.MultiSupplierFragmentation
	IndicatorPaymentWithoutAct          = indicatormodel.PaymentWithoutAct
	IndicatorSharedSupplierContacts     = indicatormodel.SharedSupplierContacts
	IndicatorAnomalousPrepayment        = indicatormodel.AnomalousPrepayment
)

type IndicatorDefinition = indicatormodel.Definition

func IndicatorCatalog() []IndicatorDefinition {
	return indicatormodel.Catalog()
}

func IndicatorCatalogParams() ([]string, []string) {
	return indicatormodel.CatalogParams()
}

func DashboardIndicators() []IndicatorDefinition {
	return indicatormodel.DashboardCatalog()
}
