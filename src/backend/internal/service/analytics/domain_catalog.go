package analytics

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

type indicatorDefinition struct {
	id    string
	label string
}

func analyticsIndicatorCatalog() []indicatorDefinition {
	return []indicatorDefinition{
		{"CONTRACT_SUM_INCREASE", "Увеличение суммы договора"},
		{"SUPER_DUMPING", "Сверх демпинговые договора"},
		{"MINIMAL_DUMPING", "Минимальные демпинговые договора"},
		{"ACCELERATED_PAYMENTS", "Ускоренное согласование оплаты"},
		{"ANOMALOUS_PRICES", "Аномальные цены"},
		{"CONTRACT_FRAGMENTATION", "Фрагментация договора"},
		{"PARTNERSHIP_INTENSITY", "Анализ интенсивности партнерства"},
		{"JOINT_BIDDERS", "Совместные участия в тендерах"},
		{"SEASONAL_YEAR_END_SPIKE", "Сезонный всплеск в конце года"},
		{"DUPLICATE_PLAN_COSTS", "Дублирование затрат в планах"},
		{"UNIT_QUANTITY_ANOMALIES", "Аномалии цены за единицу ТРУ"},
	}
}

func analyticsIndicatorCatalogParams() ([]string, []string) {
	catalog := analyticsIndicatorCatalog()
	ids := make([]string, 0, len(catalog))
	labels := make([]string, 0, len(catalog))
	for _, definition := range catalog {
		ids = append(ids, definition.id)
		labels = append(labels, definition.label)
	}
	return ids, labels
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
