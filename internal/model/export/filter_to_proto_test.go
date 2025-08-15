package export_test

import (
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/export"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	pb_unload "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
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
	assert.IsType(t, &pb_unload.Request{}, p)
	assert.Equal(t, int32(3), p.GetPage())
	assert.Equal(t, int32(25), p.GetLimit())
	assert.True(t, p.GetIsFetchAll())
	so := p.GetSearchText()
	assert.IsType(t, &pb_shared.SortOptions{}, so)
	assert.Equal(t, "c", so.GetCustomer())
	assert.Equal(t, "s", so.GetSupplier())
	assert.Equal(t, "id-1", so.GetId())
}
