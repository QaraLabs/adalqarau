package home

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

func TestIndicatorsSummaryCacheKeyVersionsAndCanonicalizesAllRegionScopes(t *testing.T) {
	t.Parallel()

	empty := indicatorsSummaryCacheKey(nil, 2025)
	unspecified := indicatorsSummaryCacheKey(region.Regions{region.Unspecified}, 2025)
	astana := indicatorsSummaryCacheKey(region.Regions{region.Astana}, 2025)

	assert.Equal(t, empty, unspecified)
	assert.NotEqual(t, empty, astana)
	assert.True(t, strings.HasPrefix(empty, "daca:home:indicators_summary:v2:"))
}
