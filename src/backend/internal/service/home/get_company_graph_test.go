package home

import (
	"testing"

	homerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/home"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildGraphResultAggregatesNodesAndProjectsEdges(t *testing.T) {
	t.Parallel()

	result := buildGraphResult([]homerepo.CompanyGraphEdge{
		{SourceBIN: "a", TargetBIN: "b", Count: 2, RegionID: 1, CustomerPercentage: 49.9, SupplierPercentage: 50, Status: StatusPending, IndicatorID: 10},
		{SourceBIN: "a", TargetBIN: "c", Count: 3, RegionID: 2, CustomerPercentage: 80, SupplierPercentage: 10, Status: StatusResolved, IndicatorID: 11},
		{SourceBIN: "b", TargetBIN: "a", Count: 4, RegionID: 3, CustomerPercentage: 20, SupplierPercentage: 30},
	}, CompanyGraphParams{MaxEdges: 3, UserRegionIDs: []int32{1, 2}})

	require.Len(t, result.Edges, 3)
	assert.Equal(t, "medium", result.Edges[0].RiskLevel)
	assert.Equal(t, "high", result.Edges[1].RiskLevel)
	assert.Equal(t, "pending", result.Edges[0].Status)
	assert.True(t, result.Metadata.Truncated)
	assert.Equal(t, []int32{1, 2}, result.Metadata.UserRegionIDs)

	nodes := make(map[string]GraphNode, len(result.Nodes))
	for _, node := range result.Nodes {
		nodes[node.ID] = node
	}
	assert.Equal(t, GraphNode{ID: "a", Name: "a", NodeType: "both", Value: 9, RegionID: 1, CustomerContracts: 5, SupplierContracts: 4, UniquePartners: 2}, nodes["a"])
	assert.Equal(t, "both", nodes["b"].NodeType)
	assert.Equal(t, "supplier", nodes["c"].NodeType)
}

func TestBuildGraphResultEmpty(t *testing.T) {
	t.Parallel()

	result := buildGraphResult(nil, CompanyGraphParams{MaxEdges: 1})
	assert.Empty(t, result.Nodes)
	assert.Empty(t, result.Edges)
	assert.False(t, result.Metadata.Truncated)
}
