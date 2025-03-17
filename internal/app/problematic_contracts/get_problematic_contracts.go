package problematic_contracts

import (
	"context"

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

	sortCriteria, err := tools.ExtractSortCriteria(req.SortCriteria)
	if err != nil {
		log.WithError(err).Error("Invalid sorting parameters")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid sorting parameters: %v", err)
	}

	searchText := models.SortOption{}
	if req.SearchText != nil {
		searchText = models.SortOption{
			Customer: req.SearchText.Customer,
			Supplier: req.SearchText.Supplier,
			ID:       req.SearchText.Id,
		}
	}

	filter, err := tools.RepackGetIndicatorFilter(
		req.Page,
		req.Limit,
		sortCriteria,
		searchText,
		contextInfo.Regions,
		req.Year,
		pb_shared.SortIndicator_PROBLEMATIC_CONTRACT,
		req.FaktTradeMethod,
	)
	if err != nil {
		log.WithError(err).Error("Failed to parse request into filter")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid request parameters: %v", err)
	}

	contracts, totalCount, err := s.svc.GetProblematicContracts(ctx, filter)
	if err != nil {
		log.WithError(err).Error("Failed to fetch problematic contracts")
		return nil, status.Errorf(codes.Internal, "Failed to fetch problematic contracts")
	}

	totalPages := tools.GetTotalPages(int(totalCount), filter.Limit)

	var pbContracts []*pb.ProblematicContract
	for _, contract := range contracts {
		pbContracts = append(pbContracts, repackProblematicContract(contract))
	}

	return &pb.GetProblematicContractsResponse{
		Contracts: pbContracts,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  filter.Page,
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: filter.Limit,
		},
	}, nil
}

func repackProblematicContract(contract models.ProblematicContract) *pb.ProblematicContract {
	return &pb.ProblematicContract{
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
