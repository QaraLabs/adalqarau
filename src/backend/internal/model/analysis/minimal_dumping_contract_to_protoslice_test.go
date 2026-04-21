package analysis_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/minimal_dumping/v1"
	"github.com/stretchr/testify/assert"
)

func TestMinimalDumpingContract_ToProtoSlice(t *testing.T) {
	t.Parallel()

	contracts := []analysis.MinimalDumpingContract{
		{
			DumpingContractBase: analysis.DumpingContractBase{
				ID:                1,
				DumpingPercentage: 10,
				TotalPlannedSum:   100,
				TotalContractSum:  90,
				FaktTradeName:     "A",
				Customer:          company.Company{PID: 1},
				Supplier:          company.Company{PID: 2},
			},
		},
		{
			DumpingContractBase: analysis.DumpingContractBase{
				ID:                2,
				DumpingPercentage: 20,
				TotalPlannedSum:   200,
				TotalContractSum:  150,
				FaktTradeName:     "B",
				Customer:          company.Company{PID: 3},
				Supplier:          company.Company{PID: 4},
			},
		},
	}

	got := (&analysis.MinimalDumpingContract{}).ToProtoSlice(contracts)
	if len(got) != 2 {
		t.Fatalf("expected 2, got %d", len(got))
	}
	assert.Equal(t, int64(1), got[0].GetId())
	assert.Equal(t, int64(2), got[1].GetId())
}

func TestMinimalDumpingContract_ToProtoSlice_Empty(t *testing.T) {
	t.Parallel()
	var contracts []analysis.MinimalDumpingContract
	got := (&analysis.MinimalDumpingContract{}).ToProtoSlice(contracts)
	var expected []*pb.MinimalDumpingContract
	assert.Equal(t, expected, got)
}
