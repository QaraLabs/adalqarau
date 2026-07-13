package unloadexcel

import (
	"testing"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	"github.com/stretchr/testify/assert"
)

func TestUnsupportedRiskIndicatorExportsAreRejectedBeforeQueueing(t *testing.T) {
	t.Parallel()

	for _, indicator := range []pb.Indicator{
		pb.Indicator_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		pb.Indicator_INDICATOR_DUPLICATE_PLAN_COSTS,
		pb.Indicator_INDICATOR_UNIT_QUANTITY_ANOMALIES,
		pb.Indicator(14),
	} {
		assert.True(t, isUnsupportedRiskIndicatorExport(indicator))
	}
	assert.False(t, isUnsupportedRiskIndicatorExport(pb.Indicator_INDICATOR_UNSPECIFIED))
}
