package analytics

import indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"

const (
	directProcurementPatternDirect       = "%прямо%"
	directProcurementPatternSingleSource = "%одного источника%"

	directProcurementFailedMethod         = "Из одного источника по несостоявшимся закупкам"
	directProcurementFailedNonStateMethod = "Из одного источника по несостоявшимся закупкам не ГЗ"
	directProcurementDirectMethod         = "Из одного источника путем прямого заключения договора"
	directProcurementDirectNonStateMethod = "Из одного источника путем прямого заключения договора (не ГЗ)"
	directProcurementStudentMealsMethod   = "Из одного источника путем прямого заключения договора по питанию обучающихся"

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
	return []string{
		directProcurementFailedMethod,
		directProcurementFailedNonStateMethod,
		directProcurementDirectMethod,
		directProcurementDirectNonStateMethod,
		directProcurementStudentMealsMethod,
	}
}
