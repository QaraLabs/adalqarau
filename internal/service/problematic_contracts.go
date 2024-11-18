package service

import (
	"context"
	"fmt"
	"math"

	pb "github.com/RomanVassilchenko/DACA/internal/api/problematic_contract"
	pb_shared "github.com/RomanVassilchenko/DACA/internal/api/shared"
	"github.com/RomanVassilchenko/DACA/internal/models"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ProblematicContractRepository interface {
	FetchContracts(ctx context.Context) ([]models.ProblematicContract, error)
	InsertProblematicContract(ctx context.Context, contract models.ProblematicContract) error
	FetchProblematicContracts(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ProblematicContract, error)
	GetTotalProblematicContractsCount(ctx context.Context) (int64, error)
	DeleteProblematicContract(ctx context.Context, id int64) error
	FetchProblematicContractsBySupplier(ctx context.Context, supplierBIN string) ([]models.ProblematicContract, error)
	FetchProblematicContractsByCustomer(ctx context.Context, customerBIN string) ([]models.ProblematicContract, error)
}

type ProblematicContractService struct {
	repo ProblematicContractRepository
}

func NewProblematicContractService(repo ProblematicContractRepository) *ProblematicContractService {
	return &ProblematicContractService{repo: repo}
}

type ProblematicContractServiceServer struct {
	pb.UnimplementedProblematicContractServiceServer
	repo ProblematicContractRepository
}

func NewProblematicContractServiceServer(repo ProblematicContractRepository) *ProblematicContractServiceServer {
	return &ProblematicContractServiceServer{repo: repo}
}

func (s *ProblematicContractServiceServer) GetProblematicContracts(ctx context.Context, req *pb.GetProblematicContractsRequest) (*pb.GetProblematicContractsResponse, error) {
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

	contracts, err := s.repo.FetchProblematicContracts(ctx, limit, offset, sortCriteria)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch problematic contracts")
	}

	totalCount, err := s.repo.GetTotalProblematicContractsCount(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get total problematic contracts count")
	}

	var pbContracts []*pb.ProblematicContract
	for _, contract := range contracts {
		pbContract := &pb.ProblematicContract{
			Id:                contract.ID,
			ContractNumberSys: contract.ContractNumberSys,
			Crdate:            contract.CrDate,
			PayDate:           contract.PayDate,
			ActTypes:          contract.ActTypes,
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

// func (s *ProblematicContractServiceServer) GetProblematicContractByID(ctx context.Context, req *pb.GetProblematicContractByIDRequest) (*pb.GetProblematicContractResponse, error) {
// 	contract, err := s.repo.GetProblematicContractByID(ctx, req.Id)
// 	if err != nil {
// 		return nil, status.Errorf(codes.Internal, "Failed to get problematic contract")
// 	}

// 	return &pb.GetProblematicContractResponse{
// 		Contract: contract,
// 	}, nil
// }

// func (s *ProblematicContractServiceServer) GetProblematicContractsBySupplier(ctx context.Context, req *pb.GetProblematicContractsBySupplierRequest) (*pb.GetProblematicContractsResponse, error) {
// 	contracts, err := s.repo.GetProblematicContractsBySupplier(ctx, req.SupplierBin)
// 	if err != nil {
// 		return nil, status.Errorf(codes.Internal, "Failed to get problematic contracts")
// 	}

// 	return &pb.GetProblematicContractsResponse{
// 		Contracts: contracts,
// 	}, nil
// }

// func (s *ProblematicContractServiceServer) GetProblematicContractsByCustomer(ctx context.Context, req *pb.GetProblematicContractsByCustomerRequest) (*pb.GetProblematicContractsResponse, error) {
// 	contracts, err := s.repo.GetProblematicContractsByCustomer(ctx, req.CustomerBin)
// 	if err != nil {
// 		return nil, status.Errorf(codes.Internal, "Failed to get problematic contracts")
// 	}

// 	return &pb.GetProblematicContractsResponse{
// 		Contracts: contracts,
// 	}, nil
// }

func (s *ProblematicContractServiceServer) DeleteProblematicContract(ctx context.Context, req *pb.DeleteProblematicContractRequest) (*pb.DeleteProblematicContractResponse, error) {
	err := s.repo.DeleteProblematicContract(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &pb.DeleteProblematicContractResponse{Message: "ok"}, nil
}

func (s *ProblematicContractService) IdentifyAndStoreProblematicContracts(ctx context.Context) error {
	contracts, err := s.repo.FetchContracts(ctx)
	if err != nil {
		return err
	}

	for _, contract := range contracts {
		err := s.repo.InsertProblematicContract(ctx, contract)
		if err != nil {
			return err
		}
	}

	return nil
}
