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
