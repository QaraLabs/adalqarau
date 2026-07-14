package home

const (
	IndicatorContractSumIncrease   = "CONTRACT_SUM_INCREASE"
	IndicatorSuperDumping          = "SUPER_DUMPING"
	IndicatorMinimalDumping        = "MINIMAL_DUMPING"
	IndicatorAcceleratedPayments   = "ACCELERATED_PAYMENTS"
	IndicatorAnomalousPrices       = "ANOMALOUS_PRICES"
	IndicatorContractFragmentation = "CONTRACT_FRAGMENTATION"
	IndicatorPartnershipIntensity  = "PARTNERSHIP_INTENSITY"
	IndicatorJointBidders          = "JOINT_BIDDERS"
	IndicatorSeasonalYearEndSpike  = "SEASONAL_YEAR_END_SPIKE"
	IndicatorDuplicatePlanCosts    = "DUPLICATE_PLAN_COSTS"
	IndicatorUnitQuantityAnomalies = "UNIT_QUANTITY_ANOMALIES"
)

type IndicatorDefinition struct {
	Indicator string
	Label     string
	Route     string
	JobName   string
}

func IndicatorCatalog() []IndicatorDefinition {
	return []IndicatorDefinition{
		{IndicatorContractSumIncrease, "Увеличение суммы договора", "/indicators/CONTRACT_SUM_INCREASE", "contract_sum_increase"},
		{IndicatorSuperDumping, "Сверх демпинговые договора", "/indicators/SUPER_DUMPING", "super_dumping"},
		{IndicatorMinimalDumping, "Минимальные демпинговые договора", "/indicators/MINIMAL_DUMPING", "minimal_dumping"},
		{IndicatorAcceleratedPayments, "Ускоренное согласование оплаты", "/indicators/ACCELERATED_PAYMENTS", "accelerated_payments"},
		{IndicatorAnomalousPrices, "Аномальные цены", "/indicators/ANOMALOUS_PRICES", "anomalous_prices"},
		{IndicatorContractFragmentation, "Фрагментация договора", "/indicators/CONTRACT_FRAGMENTATION", "contract_fragmentation"},
		{IndicatorPartnershipIntensity, "Анализ интенсивности партнерства", "", ""},
		{IndicatorJointBidders, "Совместные участия в тендерах", "", ""},
		{IndicatorSeasonalYearEndSpike, "Сезонный всплеск в конце года", "", ""},
		{IndicatorDuplicatePlanCosts, "Дублирование затрат в планах", "", ""},
		{IndicatorUnitQuantityAnomalies, "Аномалии цены за единицу ТРУ", "", ""},
	}
}

func IndicatorCatalogParams() ([]string, []string) {
	catalog := IndicatorCatalog()
	ids := make([]string, 0, len(catalog))
	labels := make([]string, 0, len(catalog))
	for _, definition := range catalog {
		ids = append(ids, definition.Indicator)
		labels = append(labels, definition.Label)
	}
	return ids, labels
}

func DashboardIndicators() []IndicatorDefinition {
	return IndicatorCatalog()[:6]
}
