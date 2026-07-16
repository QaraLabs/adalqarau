package cache

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProtectedIndicatorInvalidationPatternsIncludeLocalNamespaceAndSharedViews(t *testing.T) {
	t.Parallel()

	for _, indicator := range []string{
		"seasonal_year_end_spike",
		"duplicate_plan_costs",
		"unit_quantity_anomalies",
	} {
		assert.Equal(t, []string{
			KeyPrefix + indicator + ":*",
			KeyPrefix + "visualization:*",
			KeyPrefix + "home:*",
		}, indicatorInvalidationPatterns(indicator))
	}
}
