package jointbidders

import (
	"log/slog"
	"testing"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	"github.com/stretchr/testify/require"
)

func TestJointBidderContractsRejectsInvalidMonth(t *testing.T) {
	for _, month := range []int32{-1, 13} {
		impl := &Implementation{logger: slog.New(slog.DiscardHandler)}
		_, err := impl.GetJointBidderContracts(t.Context(), connect.NewRequest(&pb.GetJointBidderContractsRequest{
			ParticipantBins: []string{"123456789012", "234567890123"}, Month: &month,
		}))
		var appErr *apperror.Error
		require.ErrorAs(t, err, &appErr)
		require.Equal(t, apperror.CategoryInvalidArgument, appErr.Category())
		require.Equal(t, apperror.ReasonInvalidMonth, appErr.Reason())
	}
}
