package frequent_cobidders

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	pb "github.com/DACA-Project/daca-api/internal/pb/frequent_cobidders/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetFrequentCobidders(
	ctx context.Context,
	req *pb.GetFrequentCobiddersRequest,
) (*pb.GetFrequentCobiddersResponse, error) {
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
		func(pbCobidders []*pb.FrequentCobidder, page *pbshared.PageDescriptor) interface{} {
			return &pb.GetFrequentCobiddersResponse{
				Cobidders: pbCobidders,
				Page:      page,
			}
		},
		"Нет доступных 'Частых совместных участников'",
	)
	if err != nil {
		return nil, err
	}

	response, ok := result.(*pb.GetFrequentCobiddersResponse)
	if !ok {
		return nil, human_error.Internal(nil, "Unexpected response type")
	}
	return response, nil
}
