package jointbidders

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
)

func toProtoFrequentCobidder(cobidder analysis.FrequentCobidder) *pb.JointBidder {
	result := &pb.JointBidder{
		Id:                      cobidder.ID,
		ParticipantBin_1:        cobidder.ParticipantBIN1,
		ParticipantBin_2:        cobidder.ParticipantBIN2,
		JointTenderCount:        int32(cobidder.JointTenderCount),
		Participant_1Total:      int32(cobidder.Participant1Total),
		Participant_2Total:      int32(cobidder.Participant2Total),
		Participant_1Percentage: cobidder.Participant1Percentage,
		Participant_2Percentage: cobidder.Participant2Percentage,
		MaxPercentage:           cobidder.MaxPercentage,
		RegionId:                cobidder.RegionID,
		Year:                    cobidder.Year,
		Month:                   &cobidder.Month,
		Participant_1:           protomapping.ToProtoSupplier(cobidder.Participant1),
		Participant_2:           protomapping.ToProtoSupplier(cobidder.Participant2),
		ParticipantBin_3:        cobidder.ParticipantBIN3,
		ParticipantBin_4:        cobidder.ParticipantBIN4,
	}
	if cobidder.Participant3 != nil {
		result.Participant_3 = protomapping.ToProtoSupplier(*cobidder.Participant3)
	}
	if cobidder.Participant4 != nil {
		result.Participant_4 = protomapping.ToProtoSupplier(*cobidder.Participant4)
	}
	if cobidder.Participant3Total != nil {
		value := int32(*cobidder.Participant3Total)
		result.Participant_3Total = &value
	}
	if cobidder.Participant4Total != nil {
		value := int32(*cobidder.Participant4Total)
		result.Participant_4Total = &value
	}
	result.Participant_3Percentage = cobidder.Participant3Percentage
	result.Participant_4Percentage = cobidder.Participant4Percentage
	result.CollusionDistinctWinnerCount = cobidder.CollusionDistinctWinnerCount
	result.CollusionWinnerSwitchCount = cobidder.CollusionWinnerSwitchCount
	result.CollusionDistinctCustomerCount = cobidder.CollusionDistinctCustomerCount
	result.CollusionSingleCustomer = cobidder.CollusionSingleCustomer
	result.CollusionMarketEnstruFamily = cobidder.CollusionMarketENSTRUFamily
	result.CollusionMarketTenderCount = cobidder.CollusionMarketTenderCount
	result.CollusionMarketSupplierCount = cobidder.CollusionMarketSupplierCount
	return result
}

func toProtoFrequentCobidders(cobidders []analysis.FrequentCobidder) []*pb.JointBidder {
	if len(cobidders) == 0 {
		return nil
	}

	result := make([]*pb.JointBidder, 0, len(cobidders))
	for _, cobidder := range cobidders {
		result = append(result, toProtoFrequentCobidder(cobidder))
	}
	return result
}
