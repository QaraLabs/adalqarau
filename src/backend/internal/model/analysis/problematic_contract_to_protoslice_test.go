package analysis_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/accelerated_payments/v1"
	"github.com/stretchr/testify/assert"
)

func TestProblematicContract_ToProtoSlice(t *testing.T) {
	t.Parallel()

	contracts := []analysis.ProblematicContract{
		{
			ID:                1,
			ContractNumberSys: "A",
			CrDate:            "2024-01-01",
			PayDate:           "2024-02-01",
			ActTypes:          []string{"X"},
			PaySum:            10,
			RegionID:          1,
			FaktTradeName:     "FT1",
			Customer:          company.Company{PID: 1},
			Supplier:          company.Company{PID: 2},
		},
		{
			ID:                2,
			ContractNumberSys: "B",
			CrDate:            "2024-03-01",
			PayDate:           "2024-04-01",
			ActTypes:          []string{"Y"},
			PaySum:            20,
			RegionID:          2,
			FaktTradeName:     "FT2",
			Customer:          company.Company{PID: 3},
			Supplier:          company.Company{PID: 4},
		},
	}

	got := (&analysis.ProblematicContract{}).ToProtoSlice(contracts)
	if len(got) != 2 {
		t.Fatalf("expected 2, got %d", len(got))
	}
	assert.Equal(t, int64(1), got[0].GetId())
	assert.Equal(t, int64(2), got[1].GetId())
}

func TestProblematicContract_ToProtoSlice_Empty(t *testing.T) {
	t.Parallel()
	var contracts []analysis.ProblematicContract
	got := (&analysis.ProblematicContract{}).ToProtoSlice(contracts)
	var expected []*pb.AcceleratedPayment
	assert.Equal(t, expected, got)
}
