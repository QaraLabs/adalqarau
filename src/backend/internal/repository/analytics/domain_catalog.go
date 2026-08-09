package analytics

import indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"

const (
	directProcurementPatternDirect       = "%прямо%"
	directProcurementPatternSingleSource = "%одного источника%"

	directProcurementFailedMethod         = "Из одного источника по несостоявшимся закупкам"
	directProcurementFailedNonStateMethod = "Из одного источника по несостоявшимся закупкам не ГЗ"

	analyticsRegionNameFallback = "Unknown"
)

func analyticsIndicatorCatalogParams() ([]string, []string) {
	return indicatormodel.CatalogParams()
}

func directProcurementPatterns() []string {
	return []string{
		directProcurementPatternDirect,
		directProcurementPatternSingleSource,
	}
}

func directProcurementMethods() []string {
	methods := []string{
		directProcurementFailedMethod,
		directProcurementFailedNonStateMethod,
	}
	return append(methods, indicatormodel.DirectAwardTradeMethods()...)
}
