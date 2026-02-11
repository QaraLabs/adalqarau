package company_indicators

import (
	"testing"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/stretchr/testify/assert"
)

func TestNormalizeRequestedIndicators(t *testing.T) {
	t.Parallel()

	t.Run("empty request returns all indicators", func(t *testing.T) {
		t.Parallel()

		got := normalizeRequestedIndicators(nil)
		assert.Equal(t, reportIndicatorsInOrder, got)
	})

	t.Run("all indicator returns all indicators", func(t *testing.T) {
		t.Parallel()

		got := normalizeRequestedIndicators([]pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
			pbshared.SortIndicator_SORT_INDICATOR_ALL,
		})

		assert.Equal(t, reportIndicatorsInOrder, got)
	})

	t.Run("keeps only supported values with stable order and dedupe", func(t *testing.T) {
		t.Parallel()

		got := normalizeRequestedIndicators([]pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
		})

		assert.Equal(t, []pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
		}, got)
	})

	t.Run("only unsupported values fallback to all indicators", func(t *testing.T) {
		t.Parallel()

		got := normalizeRequestedIndicators([]pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
		})

		assert.Equal(t, reportIndicatorsInOrder, got)
	})
}

func TestBuildSummaryRows(t *testing.T) {
	t.Parallel()

	t.Run("selected indicators are reflected in rows and total", func(t *testing.T) {
		t.Parallel()

		summary := &pb.IndicatorSummary{
			DumpingContractsCount:     11,
			ProblematicContractsCount: 7,
			AnomalousPricesCount:      4,
		}

		rows, total := buildSummaryRows(summary, []pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
		})

		assert.Equal(t, []reportSummaryRow{
			{name: "Аномальные цены", count: 4},
			{name: "Супер демпинг", count: 11},
			{name: "Ускоренные оплаты", count: 7},
		}, rows)
		assert.Equal(t, int32(22), total)
	})

	t.Run("nil summary returns zero counts", func(t *testing.T) {
		t.Parallel()

		rows, total := buildSummaryRows(nil, []pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		})

		assert.Equal(t, []reportSummaryRow{
			{name: "Супер демпинг", count: 0},
		}, rows)
		assert.Equal(t, int32(0), total)
	})
}
