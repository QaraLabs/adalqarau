package contract_fragmentation

import (
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/stretchr/testify/require"
)

func TestBuildContractFragmentationsDefaultSortQuery(t *testing.T) {
	t.Parallel()

	filter := export.GetIndicatorFilter{
		Status:          1,
		Year:            2026,
		Regions:         region.Regions{region.Unspecified, region.Karaganda},
		FaktTradeMethod: "trade",
		TruCode:         "123",
		SearchText: export.SortOption{
			Customer: "c",
			Supplier: "s",
			ID:       "abc",
		},
		Limit:  25,
		Offset: 50,
	}

	query, args := buildContractFragmentationsDefaultSortQuery(filter)

	require.NotContains(t, query, "%!")
	require.NotContains(t, query, "$%d")
	require.True(t, strings.Contains(query, "cf.ref_enstru_code ILIKE $5 || '%'"))
	require.True(t, strings.Contains(query, "cf.customer_bin ILIKE $6 || '%'"))
	require.True(t, strings.Contains(query, "cf.supplier_bin ILIKE $7 || '%'"))
	require.True(t, strings.Contains(query, "CAST(cf.id AS TEXT) ILIKE $8 || '%'"))
	require.True(t, strings.Contains(query, "LIMIT $9 OFFSET $10"))
	require.Len(t, args, 10)
}

func TestBuildContractFragmentationsDefaultSortQueryNumericID(t *testing.T) {
	t.Parallel()

	filter := export.GetIndicatorFilter{
		SearchText: export.SortOption{
			ID: "42",
		},
		Limit:  10,
		Offset: 0,
	}

	query, args := buildContractFragmentationsDefaultSortQuery(filter)

	require.Contains(t, query, "cf.id = $1")
	require.NotContains(t, query, "CAST(cf.id AS TEXT) ILIKE")
	require.Len(t, args, 3)
	require.EqualValues(t, int64(42), args[0])
	require.EqualValues(t, 10, args[1])
	require.EqualValues(t, 0, args[2])
}
