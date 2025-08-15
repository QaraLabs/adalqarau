package analysis_test

import (
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/company"
	pb "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomerSupplierPair_ToProtoSlice_Empty(t *testing.T) {
	t.Parallel()

	var pairs []analysis.CustomerSupplierPair
	got := (&analysis.CustomerSupplierPair{}).ToProtoSlice(pairs)

	assert.Empty(t, got)
	var expected []*pb.CustomerSupplierPair
	assert.Equal(t, expected, got)
}

func TestCustomerSupplierPair_ToProtoSlice_Multiple(t *testing.T) {
	t.Parallel()

	pairs := []analysis.CustomerSupplierPair{
		{
			ID:          1,
			CustomerBIN: "C1",
			SupplierBIN: "S1",
			Count:       2,
			Customer:    company.Company{PID: 11, BIN: "C1", NameRu: "C1N", FullNameRu: "C1FN"},
			Supplier:    company.Company{PID: 21, BIN: "S1", NameRu: "S1N", FullNameRu: "S1FN"},
		},
		{
			ID:          2,
			CustomerBIN: "C2",
			SupplierBIN: "S2",
			Count:       3,
			Customer:    company.Company{PID: 12, BIN: "C2", NameRu: "C2N", FullNameRu: "C2FN"},
			Supplier:    company.Company{PID: 22, BIN: "S2", NameRu: "S2N", FullNameRu: "S2FN"},
		},
	}

	got := (&analysis.CustomerSupplierPair{}).ToProtoSlice(pairs)
	require.Len(t, got, 2)

	assert.Equal(t, int64(1), got[0].GetId())
	assert.Equal(t, "C1", got[0].GetCustomerBin())
	assert.Equal(t, "S1", got[0].GetSupplierBin())
	assert.Equal(t, int32(2), got[0].GetCount())

	assert.Equal(t, int64(2), got[1].GetId())
	assert.Equal(t, "C2", got[1].GetCustomerBin())
	assert.Equal(t, "S2", got[1].GetSupplierBin())
	assert.Equal(t, int32(3), got[1].GetCount())
}
