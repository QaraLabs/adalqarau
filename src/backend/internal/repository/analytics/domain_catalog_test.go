package analytics

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnalyticsDomainParams(t *testing.T) {
	t.Parallel()

	ids, labels := analyticsIndicatorCatalogParams()
	require.Len(t, ids, 17)
	require.Len(t, labels, len(ids))
	assert.Equal(t, "CONTRACT_SUM_INCREASE", ids[0])
	assert.Equal(t, "Рост суммы договора после заключения", labels[0])
	assert.Equal(t, "ANOMALOUS_PREPAYMENT", ids[len(ids)-1])

	assert.Equal(t, []string{"%прямо%", "%одного источника%"}, directProcurementPatterns())
	assert.Equal(t, []string{
		"Из одного источника по несостоявшимся закупкам",
		"Из одного источника по несостоявшимся закупкам не ГЗ",
		"Из одного источника путем прямого заключения договора",
		"Из одного источника путем прямого заключения договора (не ГЗ)",
		"Из одного источника путем прямого заключения договора по питанию обучающихся",
	}, directProcurementMethods())
}
