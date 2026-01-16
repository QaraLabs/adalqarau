package joint_bidders

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	pb "github.com/DACA-Project/daca-api/internal/pb/joint_bidders/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetJointBidders(
	ctx context.Context,
	req *pb.GetJointBiddersRequest,
) (*pb.GetJointBiddersResponse, error) {
	const op = "GetFrequentCobidders"

	result, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			Pagination:       req.GetPagination(),
			SortCriteria:     req.GetSortCriteria(),
			SearchText:       req.GetSearchText(),
			Year:             req.GetYear(),
			Status:           int32(req.GetStatus()),
			FilterBINs:       req.GetFilterBins(),
			ParticipantCount: req.GetParticipantCount(),
		},
		pbshared.SortIndicator_SORT_INDICATOR_FREQUENT_COBIDDERS,
		i.svc.GetFrequentCobidders,
		new(analysis.FrequentCobidder).ToProtoSlice,
		func(pbCobidders []*pb.JointBidder, page *pbshared.PageDescriptor) interface{} {
			return &pb.GetJointBiddersResponse{
				JointBidders: pbCobidders,
				Page:         page,
			}
		},
		"Нет доступных 'Частых совместных участников'",
	)
	if err != nil {
		return nil, err
	}

	response, ok := result.(*pb.GetJointBiddersResponse)
	if !ok {
		return nil, human_error.Internal(nil, "Unexpected response type")
	}
	return response, nil
}
