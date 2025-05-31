package contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) GetContractDiffs(
	ctx context.Context,
	req *pb.GetContractDiffsRequest,
) (*pb.GetContractDiffsResponse, error) {
	contextInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get context info")
		return nil, status.Errorf(codes.Internal, "Failed to get context info")
	}

	sortCriteria, err := tools.ExtractSortCriteria(req.GetSortCriteria())
	if err != nil {
		log.Error().Err(err).Msg("Invalid sorting parameters")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid sorting parameters: %v", err)
	}

	searchText := models.SortOption{}
	if req.GetSearchText() != nil {
		searchText = models.SortOption{
			Customer: req.GetSearchText().GetCustomer(),
			Supplier: req.GetSearchText().GetSupplier(),
			ID:       req.GetSearchText().GetId(),
		}
	}

	filter, err := tools.RepackGetIndicatorFilter(
		req.GetPage(),
		req.GetLimit(),
		sortCriteria,
		searchText,
		contextInfo.Regions,
		req.GetYear(),
		pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
		req.GetFaktTradeMethod(),
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to parse request into filter")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid request parameters: %v", err)
	}

	contractDiffs, totalCount, err := i.svc.GetContractDiffs(ctx, filter)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch contract diffs")
		return nil, status.Errorf(codes.Internal, "Failed to fetch contract diffs")
	}

	if len(contractDiffs) == 0 {
		return nil, status.Errorf(codes.NotFound, "No contract diffs found")
	}

	totalPages := tools.GetTotalPages(totalCount, filter.Limit)

	var pbContractDiffs []*pb.ContractDiff
	for _, diff := range contractDiffs {
		pbDiff := repack(diff)
		pbContractDiffs = append(pbContractDiffs, pbDiff)
	}

	return &pb.GetContractDiffsResponse{
		ContractDiffs: pbContractDiffs,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  filter.Page,
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: filter.Limit,
		},
	}, nil
}
