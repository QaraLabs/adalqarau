package unloadexcel

import (
	"testing"

	"github.com/stretchr/testify/assert"

	shared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
)

func TestUnloadSortIndicatorUsesExplicitEnumMapping(t *testing.T) {
	tests := map[pb.Indicator]shared.SortIndicator{
		pb.Indicator_INDICATOR_ALL:                     shared.SortIndicator_SORT_INDICATOR_ALL,
		pb.Indicator_INDICATOR_SUPER_DUMPING:           shared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		pb.Indicator_INDICATOR_SUSPICIOUS_CONTRACTS:    shared.SortIndicator_SORT_INDICATOR_SUSPICIOUS_CONTRACTS,
		pb.Indicator_INDICATOR_SEASONAL_YEAR_END_SPIKE: shared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		pb.Indicator_INDICATOR_DUPLICATE_PLAN_COSTS:    shared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
		pb.Indicator_INDICATOR_UNIT_QUANTITY_ANOMALIES: shared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES,
	}
	for indicator, expected := range tests {
		assert.Equal(t, expected, unloadSortIndicator(indicator))
	}
}
