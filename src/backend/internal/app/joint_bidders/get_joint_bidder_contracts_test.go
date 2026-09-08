package jointbidders

import (
	"testing"

	"connectrpc.com/connect"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	"github.com/stretchr/testify/require"
)

func TestJointBidderContractsRejectsInvalidMonth(t *testing.T) {
	for _, month := range []int32{-1, 13} {
		impl := &Implementation{}
		_, err := impl.GetJointBidderContracts(t.Context(), connect.NewRequest(&pb.GetJointBidderContractsRequest{
			ParticipantBins: []string{"123456789012", "234567890123"}, Month: &month,
		}))
		require.Error(t, err)
		require.Contains(t, err.Error(), "Месяц должен быть от 0 до 12")
	}
}
