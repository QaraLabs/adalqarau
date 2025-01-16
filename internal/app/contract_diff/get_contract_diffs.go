package contract_diff

import (
	"context"
	"math"

	pb "github.com/DACA-Project/daca-api/internal/api/contract_diff"
	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	"github.com/DACA-Project/daca-api/internal/tools"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetContractDiffs(ctx context.Context, req *pb.GetContractDiffsRequest) (*pb.GetContractDiffsResponse, error) {
	sortField := make([]int32, len(req.SortField))
	for i, field := range req.SortField {
		sortField[i] = int32(field)
	}

	contextInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		log.WithError(err).Error("Failed to get context info")
		return nil, status.Errorf(codes.Internal, "Failed to get context info")
	}

	filter, err := tools.RepackGetIndicatorFilter(
		req.Page,
		req.Limit,
		sortField,
		req.SortOrder,
		pb.SortField_name,
		req.SearchText,
		contextInfo.Regions,
		req.Year,
	)
	if err != nil {
		log.WithError(err).Error("Failed to parse request into filter")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid request parameters: %v", err)
	}

	contractDiffs, totalCount, err := s.svc.GetContractDiffs(ctx, filter)
	if err != nil {
		log.WithError(err).Error("Failed to fetch contract diffs")
		return nil, status.Errorf(codes.Internal, "Failed to fetch contract diffs")
	}

	if len(contractDiffs) == 0 {
		return nil, status.Errorf(codes.NotFound, "No contracts found")
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(filter.Limit)))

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
