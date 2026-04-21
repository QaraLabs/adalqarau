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

	f := export.GetIndicatorFilter{
		Page:       3,
		Limit:      25,
		IsFetchAll: true,
		SearchText: export.SortOption{Customer: "c", Supplier: "s", ID: "id-1"},
	}

	p := f.ToProto()
	assert.IsType(t, &pbunload.Request{}, p)
	assert.Equal(t, int32(3), p.GetPage())
	assert.Equal(t, int32(25), p.GetLimit())
	assert.True(t, p.GetIsFetchAll())
	so := p.GetSearchText()
	assert.IsType(t, &pbshared.SortOptions{}, so)
	assert.Equal(t, "c", so.GetCustomer())
	assert.Equal(t, "s", so.GetSupplier())
	assert.Equal(t, "id-1", so.GetId())
}
