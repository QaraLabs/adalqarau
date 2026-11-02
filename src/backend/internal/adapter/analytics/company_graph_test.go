package analytics

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

func companyGraphPair(id int64, customer, supplier string, year, count int64, customerShare, supplierShare float64) map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"id": integerCell(id), "customer_bin": textCell(customer), "supplier_bin": textCell(supplier),
		"year": integerCell(year), "count": integerCell(count), "region_id": integerCell(7),
		"customer_percentage": numberCell(customerShare), "supplier_percentage": numberCell(supplierShare),
	}
}

func companyGraphCobidders(id int64, first, second string, year, count int64, share float64) map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"id": integerCell(id), "participant_bin_1": textCell(first), "participant_bin_2": textCell(second),
		"year": integerCell(year), "joint_tender_count": integerCell(count), "region_id": integerCell(7),
		"max_percentage": numberCell(share),
	}
}

func TestCompanyGraphEdges(t *testing.T) {
	t.Parallel()
	year := int32(2025)
	fake := filteringFake(map[string]tableRows{
		partnershipIntensityTable: {
			companyGraphPair(1, "A", "B", 2025, 20, 0.8, 0.1),
			companyGraphPair(2, "A", "C", 2025, 20, 0.1, 0.75),
			// Too few contracts, too small a share, another year, another
			// company.
			companyGraphPair(3, "A", "D", 2025, 14, 0.9, 0.9),
			companyGraphPair(4, "A", "E", 2025, 30, 0.5, 0.5),
			companyGraphPair(5, "A", "F", 2024, 30, 0.9, 0.9),
			companyGraphPair(6, "G", "H", 2025, 30, 0.9, 0.9),
		},
		jointBiddersPairsTable: {
			companyGraphCobidders(8, "B", "A", 2025, 15, 70),
			companyGraphCobidders(9, "A", "C", 2025, 15, 69.9),
			companyGraphCobidders(10, "G", "H", 2025, 30, 90),
		},
	})
	reads := newTablesClient(t, fake).HomeReads()
	filter := homemodel.CompanyGraphFilter{
		Year: &year, Regions: region.FromInt32s([]int32{7}), MinEdgeWeight: 15, MinPercentage: 70,
		MaxEdges: 1000, FocusBIN: "A",
	}

	partnership, err := reads.GetPartnershipGraphEdges(t.Context(), filter)
	require.NoError(t, err)
	assert.Equal(t, []homemodel.CompanyGraphEdge{
		{SourceBIN: "A", TargetBIN: "B", Count: 20, CustomerPercentage: 80, SupplierPercentage: 10, RegionID: 7, IndicatorID: 1},
		{SourceBIN: "A", TargetBIN: "C", Count: 20, CustomerPercentage: 10, SupplierPercentage: 75, RegionID: 7, IndicatorID: 2},
	}, partnership)
	request := fake.queries[0]
	assert.Equal(t, partnershipIntensityTable, request.GetTable())
	assert.Equal(t, []int32{7}, request.GetScope().GetAllowed().GetRegionIds())
	assert.Equal(t, []string{"count DESC"}, companyAppearancesOrder(request.GetOrderBy()))
	assert.Equal(t, uint32(1000), request.GetPage().GetLimit())

	cobidders, err := reads.GetJointBiddersGraphEdges(t.Context(), filter)
	require.NoError(t, err)
	assert.Equal(t, []homemodel.CompanyGraphEdge{
		{SourceBIN: "B", TargetBIN: "A", Count: 15, CustomerPercentage: 70, SupplierPercentage: 70, RegionID: 7, IndicatorID: 8},
	}, cobidders)
	assert.Equal(t, jointBiddersPairsTable, fake.queries[1].GetTable())
	assert.Equal(t, []string{"joint_tender_count DESC"}, companyAppearancesOrder(fake.queries[1].GetOrderBy()))
	// Only what an edge shows is read, never the lists of joint tenders.
	assert.Equal(t, []string{
		"id", "customer_bin", "supplier_bin", "count", "customer_percentage", "supplier_percentage", "region_id",
	}, request.GetColumns())
	assert.Equal(t, []string{
		"id", "participant_bin_1", "participant_bin_2", "joint_tender_count", "max_percentage", "region_id",
	}, fake.queries[1].GetColumns())

	// Without a share threshold or a company, every pair heavy enough counts.
	filter.MinPercentage, filter.FocusBIN = 0, ""
	cobidders, err = reads.GetJointBiddersGraphEdges(t.Context(), filter)
	require.NoError(t, err)
	assert.Len(t, cobidders, 3)

	filter.Year = nil
	_, err = reads.GetPartnershipGraphEdges(t.Context(), filter)
	require.ErrorIs(t, err, errCompanyGraphYearRequired)
	_, err = reads.GetJointBiddersGraphEdges(t.Context(), filter)
	require.ErrorIs(t, err, errCompanyGraphYearRequired)
}
