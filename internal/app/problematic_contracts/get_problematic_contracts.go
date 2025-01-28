package problematic_contracts

import (
	"context"
	"math"

	pb "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetProblematicContracts(ctx context.Context, req *pb.GetProblematicContractsRequest) (*pb.GetProblematicContractsResponse, error) {

	contextInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		log.WithError(err).Error("Failed to get context info")
		return nil, status.Errorf(codes.Internal, "Failed to get context info")
	}

	sortFieldInt32 := make([]int32, len(req.SortField))
	for i, field := range req.SortField {
		sortFieldInt32[i] = int32(field)
	}

	filter, err := tools.RepackGetIndicatorFilter(
		req.Page,
		req.Limit,
		sortFieldInt32,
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

	contracts, totalCount, err := s.svc.GetProblematicContracts(ctx, filter)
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
			Supplier:          repackSupplier(contract.Supplier),
			Customer:          repackCustomer(contract.Customer),
			RegionId:          contract.RegionID,
			FaktTradeMethod:   contract.FaktTradeName,
		}
		pbContracts = append(pbContracts, pbContract)
	}

	return &pb.GetProblematicContractsResponse{
		Contracts: pbContracts,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  req.Page,
			TotalPages:   int32(math.Ceil(float64(totalCount) / float64(filter.Limit))),
			TotalCount:   int32(totalCount),
			CurrentLimit: int32(filter.Limit),
		},
	}, nil
}

func repackSupplier(s models.Company) *pb_shared.Supplier {
	return &pb_shared.Supplier{
		Pid:      s.PID,
		Bin:      s.BIN,
		Name:     s.NameRu,
		FullName: s.FullNameRu,
	}
}

func repackCustomer(c models.Company) *pb_shared.Customer {
	return &pb_shared.Customer{
		Pid:      c.PID,
		Bin:      c.BIN,
		Name:     c.NameRu,
		FullName: c.FullNameRu,
	}
}
