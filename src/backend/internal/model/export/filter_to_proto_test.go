package export_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pbunload "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	"github.com/stretchr/testify/assert"
)

func TestGetIndicatorFilter_ToProto(t *testing.T) {
	t.Parallel()

	minDeviation, maxDeviation := 15.0, 200.0
	f := export.GetIndicatorFilter{
		Page: 3, Limit: 25, IsFetchAll: true,
		SearchText:    export.SortOption{Customer: "c", Supplier: "s", ID: "id-1"},
		DeviationType: 1, MinDeviation: &minDeviation, MaxDeviation: &maxDeviation,
		MinimumJointTenderCount: 4,
	}

	p := f.ToProto()
	assert.IsType(t, &pbunload.Request{}, p)
	assert.Equal(t, int32(3), p.GetPagination().GetPage())
	assert.Equal(t, int32(25), p.GetPagination().GetLimit())
	assert.True(t, p.GetIsFetchAll())
	so := p.GetCommonFilters().GetSearch()
	assert.IsType(t, &pbshared.SearchFilter{}, so)
	assert.Equal(t, "c", so.GetCustomer())
	assert.Equal(t, "s", so.GetSupplier())
	assert.Equal(t, "id-1", so.GetId())
	assert.Equal(t, int32(1), int32(p.GetDeviationType()))
	assert.Equal(t, minDeviation, p.GetMinDeviation())
	assert.Equal(t, maxDeviation, p.GetMaxDeviation())
	assert.Equal(t, int32(4), p.GetMinimumJointTenderCount())
}
