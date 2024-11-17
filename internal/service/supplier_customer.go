package service

import (
	"context"
	"strconv"

	contractpb "github.com/RomanVassilchenko/DACA/internal/api/contract"
	pairpb "github.com/RomanVassilchenko/DACA/internal/api/customer_supplier_pair"
	problematicpb "github.com/RomanVassilchenko/DACA/internal/api/problematic_contract"
	pb "github.com/RomanVassilchenko/DACA/internal/api/supplier_customer"

	"github.com/RomanVassilchenko/DACA/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SupplierCustomerServiceServer struct {
	pb.UnimplementedSupplierCustomerServiceServer
	contractRepo            ContractRepository
	pairRepo                CustomerSupplierPairRepository
	problematicContractRepo ProblematicContractRepository
}

func NewSupplierCustomerServiceServer(
	contractRepo ContractRepository,
	pairRepo CustomerSupplierPairRepository,
	problematicContractRepo ProblematicContractRepository,
) *SupplierCustomerServiceServer {
	return &SupplierCustomerServiceServer{
		contractRepo:            contractRepo,
		pairRepo:                pairRepo,
		problematicContractRepo: problematicContractRepo,
	}
}

func (s *SupplierCustomerServiceServer) GetSupplierData(ctx context.Context, req *pb.GetSupplierDataRequest) (*pb.GetSupplierDataResponse, error) {
	supplierBIN := req.SupplierBin

	// Fetch data
	contractDiffs, err := s.contractRepo.FetchContractDiffsBySupplier(ctx, supplierBIN)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch contract diffs: %v", err)
	}

	pairs, err := s.pairRepo.GetPairsBySupplier(ctx, supplierBIN)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch customer-supplier pairs: %v", err)
	}

	problematicContracts, err := s.problematicContractRepo.FetchProblematicContractsBySupplier(ctx, supplierBIN)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch problematic contracts: %v", err)
	}

	pbContractDiffs := mapContractDiffs(contractDiffs)
	pbPairs := mapCustomerSupplierPairs(pairs)
	pbProblematicContracts := mapProblematicContracts(problematicContracts)

	response := &pb.GetSupplierDataResponse{
		SupplierData: &pb.SupplierData{
			SupplierBin:           supplierBIN,
			ContractDiffs:         pbContractDiffs,
			CustomerSupplierPairs: pbPairs,
			ProblematicContracts:  pbProblematicContracts,
		},
	}

	return response, nil
}

func (s *SupplierCustomerServiceServer) GetCustomerData(ctx context.Context, req *pb.GetCustomerDataRequest) (*pb.GetCustomerDataResponse, error) {
	customerBIN := req.CustomerBin

	contractDiffs, err := s.contractRepo.FetchContractDiffsByCustomer(ctx, customerBIN)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch contract diffs: %v", err)
	}

	pairs, err := s.pairRepo.GetPairsByCustomer(ctx, customerBIN)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch customer-supplier pairs: %v", err)
	}

	problematicContracts, err := s.problematicContractRepo.FetchProblematicContractsByCustomer(ctx, customerBIN)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch problematic contracts: %v", err)
	}

	pbContractDiffs := mapContractDiffs(contractDiffs)
	pbPairs := mapCustomerSupplierPairs(pairs)
	pbProblematicContracts := mapProblematicContracts(problematicContracts)

	response := &pb.GetCustomerDataResponse{
		CustomerData: &pb.CustomerData{
			CustomerBin:           customerBIN,
			ContractDiffs:         pbContractDiffs,
			CustomerSupplierPairs: pbPairs,
			ProblematicContracts:  pbProblematicContracts,
		},
	}

	return response, nil
}

func mapContractDiffs(diffs []models.ContractDiff) []*contractpb.ContractDiff {
	var pbDiffs []*contractpb.ContractDiff
	for _, diff := range diffs {
		pbDiff := &contractpb.ContractDiff{
			Id:                         diff.ID,
			LastId:                     diff.LastID,
			FirstId:                    diff.FirstID,
			ContractSumDiffPercent:     float64Value(diff.ContractSumDiffPercent),
			ContractSumWndsDiffPercent: float64Value(diff.ContractSumWndsDiffPercent),
			FaktSumDiffPercent:         float64Value(diff.FaktSumDiffPercent),
			FaktSumWndsDiffPercent:     float64Value(diff.FaktSumWndsDiffPercent),
			CalculatedAt:               diff.CalculatedAt,
			LastContractUrl:            "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(diff.LastID, 10),
			FirstContractUrl:           "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(diff.FirstID, 10),
		}
		pbDiffs = append(pbDiffs, pbDiff)
	}
	return pbDiffs
}

func mapCustomerSupplierPairs(pairs []models.CustomerSupplierPair) []*pairpb.CustomerSupplierPair {
	var pbPairs []*pairpb.CustomerSupplierPair
	for _, pair := range pairs {
		pbPair := &pairpb.CustomerSupplierPair{
			Id:                 pair.ID,
			CustomerBin:        pair.CustomerBIN,
			SupplierBin:        pair.SupplierBIN,
			Count:              int32(pair.Count),
			CustomerPercentage: pair.CustomerPercentage,
			SupplierPercentage: pair.SupplierPercentage,
		}
		pbPairs = append(pbPairs, pbPair)
	}
	return pbPairs
}

func mapProblematicContracts(contracts []models.ProblematicContract) []*problematicpb.ProblematicContract {
	var pbContracts []*problematicpb.ProblematicContract
	for _, pc := range contracts {
		pbPC := &problematicpb.ProblematicContract{
			Id:                pc.ID,
			ContractNumberSys: pc.ContractNumberSys,
			Crdate:            pc.CrDate,
			PayDate:           pc.PayDate,
			ActTypes:          pc.ActTypes,
		}
		pbContracts = append(pbContracts, pbPC)
	}
	return pbContracts
}
