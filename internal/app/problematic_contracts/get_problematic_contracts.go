package problematic_contracts

import (
	"context"
	"fmt"
	"math"

	pb "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetProblematicContracts(ctx context.Context, req *pb.GetProblematicContractsRequest) (*pb.GetProblematicContractsResponse, error) {
	page := int(req.Page)
	if page < 1 {
		page = 1
	}

	limit := int(req.Limit)
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	sortFields := req.SortField
	sortOrders := req.SortOrder
	if len(sortFields) != len(sortOrders) {
		log.Error("Mismatch between sort fields and sort orders count")
		return nil, status.Errorf(codes.InvalidArgument, "Sort fields and orders must have the same length")
	}

	var sortCriteria []string
	for i, field := range sortFields {
		order := "ASC"
		if sortOrders[i] == pb_shared.SortOrder_DESCENDING {
			order = "DESC"
		}
		sortCriteria = append(sortCriteria, fmt.Sprintf("%s %s", field.String(), order))
	}

	contracts, totalCount, err := s.svc.FetchProblematicContracts(ctx, limit, offset, sortCriteria)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch problematic contracts")
	}

	var pbContracts []*pb.ProblematicContract
	for _, contract := range contracts {
		pbContract := &pb.ProblematicContract{
			Id:                contract.ID,
			ContractNumberSys: contract.ContractNumberSys,
			Crdate:            contract.CrDate,
			PayDate:           contract.PayDate,
			ActTypes:          contract.ActTypes,
			PaySum:            contract.PaySum,
		}
		pbContracts = append(pbContracts, pbContract)
	}

	return &pb.GetProblematicContractsResponse{
		Contracts: pbContracts,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  req.Page,
			TotalPages:   int32(math.Ceil(float64(totalCount) / float64(limit))),
			TotalCount:   int32(totalCount),
			CurrentLimit: int32(limit),
		},
	}, nil
}
