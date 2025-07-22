package minimal_dumping_contracts

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
)

func (i *Implementation) GetMinimalDumpingContracts(
	ctx context.Context,
	req *pb.GetMinimalDumpingContractsRequest,
) (*pb.GetMinimalDumpingContractsResponse, error) {
	filter := models.GetIndicatorFilter{
		Page:            req.GetPage(),
		Limit:           req.GetLimit(),
		Year:            req.GetYear(),
		FaktTradeMethod: req.GetFaktTradeMethod(),
		SortCriteria:    convertSortCriteria(req.GetSortCriteria()),
	}

	// Calculate offset from page
	if req.GetPage() > 0 && req.GetLimit() > 0 {
		filter.Offset = (req.GetPage() - 1) * req.GetLimit()
	}

	contracts, totalCount, err := i.svc.GetMinimalDumpingContracts(ctx, filter)
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"failed to get minimal dumping contracts: %v",
			err,
		)
	}

	// Convert to protobuf
	pbContracts := make([]*pb.MinimalDumpingContract, len(contracts))
	for idx, contract := range contracts {
		pbContracts[idx] = contract.ToProto()
	}

	// Calculate pagination
	totalPages := int32(0)
	if req.GetLimit() > 0 {
		totalPages = int32((totalCount + int(req.GetLimit()) - 1) / int(req.GetLimit()))
	}

	return &pb.GetMinimalDumpingContractsResponse{
		Contracts: pbContracts,
		Page: &shared.PageDescriptor{
			CurrentPage:  req.GetPage(),
			CurrentLimit: req.GetLimit(),
			TotalCount:   int32(totalCount),
			TotalPages:   totalPages,
		},
	}, nil
}

func convertSortCriteria(criteria []*shared.SortCriteria) []string {
	if len(criteria) == 0 {
		return nil
	}

	result := make([]string, len(criteria))
	for i, c := range criteria {
		order := "ASC"
		if c.GetSortOrder() == shared.SortOrder_SORT_ORDER_DESC {
			order = "DESC"
		}
		result[i] = c.GetSortField() + " " + order
	}
	return result
}
