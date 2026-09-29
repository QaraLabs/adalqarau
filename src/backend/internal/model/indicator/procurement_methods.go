package indicator

// DirectAwardTradeMethods returns the exact procurement methods treated as
// direct awards by materialized indicators.
func DirectAwardTradeMethods() []string {
	return []string{
		"Из одного источника путем прямого заключения договора",
		"Из одного источника путем прямого заключения договора (не ГЗ)",
		"Из одного источника путем прямого заключения договора по питанию обучающихся",
	}
}

// CompetitiveTradeMethods returns methods for which bidder counts are meaningful.
func CompetitiveTradeMethods() []string {
	return []string{
		"Запрос ценовых предложений",
		"Запрос ценовых предложений (не ГЗ new)",
		"Открытый конкурс",
		"Конкурс по приобретению товаров, связанных с обеспечением питания воспитанников и обучающихся",
		"Конкурс с использованием рейтингово-балльной системы",
		"Тендер",
		"Аукцион",
		"Аукцион (не ГЗ)",
		"Конкурс по приобретению услуг по организации питания воспитанников и обучающихся",
	}
}
