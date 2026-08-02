package jointbidders

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func TestJointBiddersTenderSearchIsSeparateFromRowID(t *testing.T) {
	filter := export.GetIndicatorFilter{SearchText: export.SortOption{ID: "42", TenderID: "tender-7"}}

	pairs := buildJointBiddersPairsParams(filter)
	require.NotNil(t, pairs.IDSearchID)
	assert.Equal(t, int64(42), *pairs.IDSearchID)
	require.NotNil(t, pairs.TenderIDSearch)
	assert.Equal(t, "tender-7", *pairs.TenderIDSearch)

	triples := buildJointBiddersTriplesParams(filter)
	require.NotNil(t, triples.TenderIDSearch)
	assert.Equal(t, "tender-7", *triples.TenderIDSearch)
}
