package export_test

import (
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	"github.com/stretchr/testify/assert"
)

func TestUnload_ToProto(t *testing.T) {
	t.Parallel()
	now := time.Now()
	u := export.Unload{
		ID:        7,
		Priority:  2,
		Status:    export.UnloadStatusInProgress,
		Author:    "alice",
		CreatedAt: now,
		UpdatedAt: now,
		Request: export.GetIndicatorFilter{
			Page:       1,
			Limit:      2,
			SearchText: export.SortOption{Customer: "x"},
		},
		Indicator: export.IndicatorProblematicContracts,
	}

	p := u.ToProto()
	assert.Equal(t, int64(7), p.GetUnloadId())
	assert.Equal(t, "alice", p.GetAuthor())
	assert.Equal(t, pb.Priority(2), p.GetPriority())
	assert.Equal(t, pb.UnloadStatus(export.UnloadStatusInProgress), p.GetStatus())
	assert.Equal(t, pb.Indicator(export.IndicatorProblematicContracts), p.GetIndicator())
	// timestamps present
	assert.NotNil(t, p.GetCreatedAt())
	assert.NotNil(t, p.GetUpdatedAt())
	// request present
	assert.NotNil(t, p.GetRequest())
}

func TestUnload_FromProto(t *testing.T) {
	t.Parallel()
	req := &pb.CreateUnloadRequest{
		Author:    "bob",
		Priority:  pb.Priority_PRIORITY_LOW,
		Indicator: pb.Indicator_INDICATOR_MINIMAL_DUMPING,
	}
	var u export.Unload
	filter := export.GetIndicatorFilter{Page: 9}

	u.FromProto(req, filter)

	assert.Equal(t, int32(pb.Priority_PRIORITY_LOW), u.Priority)
	assert.Equal(t, export.UnloadStatusCreated, u.Status)
	assert.Equal(t, "bob", u.Author)
	assert.Equal(t, export.IndicatorMinimalDumpingContracts, u.Indicator)
	assert.Equal(t, filter, u.Request)
}
