package service

import (
	"context"
	"fmt"
	"math"
	"strconv"

	contractpb "github.com/RomanVassilchenko/DACA/internal/api/contract"
	pairpb "github.com/RomanVassilchenko/DACA/internal/api/customer_supplier_pair"
	problematicpb "github.com/RomanVassilchenko/DACA/internal/api/problematic_contract"
	pb_shared "github.com/RomanVassilchenko/DACA/internal/api/shared"
	pb "github.com/RomanVassilchenko/DACA/internal/api/supplier_customer"
	"github.com/RomanVassilchenko/DACA/internal/tools"
	log "github.com/sirupsen/logrus"

	"github.com/RomanVassilchenko/DACA/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ContractService interface {
	FetchContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error)
	FetchContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error)
	ListSuppliersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.SupplierSummary, int64, error)
	ListCustomersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSummary, int64, error)
	ListCustomersSuppliersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSupplier, int64, error)
}

type PairService interface {
	GetPairsBySupplier(ctx context.Context, supplierBIN string) ([]models.CustomerSupplierPair, error)
	GetPairsByCustomer(ctx context.Context, customerBIN string) ([]models.CustomerSupplierPair, error)
}

type ProblematicContractService interface {
	FetchProblematicContractsBySupplier(ctx context.Context, supplierBIN string) ([]models.ProblematicContract, error)
	FetchProblematicContractsByCustomer(ctx context.Context, customerBIN string) ([]models.ProblematicContract, error)
}

type Implementation struct {
	pb.UnimplementedSupplierCustomerServiceServer
	contractSvc    ContractService
	pairSvc        PairService
	problematicSvc ProblematicContractService
}

func NewSupplierCustomerServiceServer(
	contractSvc ContractService,
	pairSvc PairService,
	problematicSvc ProblematicContractService,
) *Implementation {
	return &Implementation{
		contractSvc:    contractSvc,
		pairSvc:        pairSvc,
		problematicSvc: problematicSvc,
	}
}

func (s *Implementation) GetSupplierData(ctx context.Context, req *pb.GetSupplierDataRequest) (*pb.GetSupplierDataResponse, error) {
	supplierBIN := req.SupplierBin

	contractDiffs, err := s.contractSvc.FetchContractDiffsBySupplier(ctx, supplierBIN)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch contract diffs: %v", err)
	}

	pairs, err := s.pairSvc.GetPairsBySupplier(ctx, supplierBIN)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch customer-supplier pairs: %v", err)
	}

	problematicContracts, err := s.problematicSvc.FetchProblematicContractsBySupplier(ctx, supplierBIN)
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

func (s *Implementation) GetCustomerData(ctx context.Context, req *pb.GetCustomerDataRequest) (*pb.GetCustomerDataResponse, error) {
	customerBIN := req.CustomerBin

	contractDiffs, err := s.contractSvc.FetchContractDiffsByCustomer(ctx, customerBIN)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch contract diffs: %v", err)
	}

	pairs, err := s.pairSvc.GetPairsByCustomer(ctx, customerBIN)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to fetch customer-supplier pairs: %v", err)
	}

	problematicContracts, err := s.problematicSvc.FetchProblematicContractsByCustomer(ctx, customerBIN)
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
			ContractSumDiffPercent:     tools.Float64Value(diff.ContractSumDiffPercent),
			ContractSumWndsDiffPercent: tools.Float64Value(diff.ContractSumWndsDiffPercent),
			FaktSumDiffPercent:         tools.Float64Value(diff.FaktSumDiffPercent),
			FaktSumWndsDiffPercent:     tools.Float64Value(diff.FaktSumWndsDiffPercent),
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

func (s *Implementation) ListSuppliers(ctx context.Context, req *pb.ListSuppliersRequest) (*pb.ListSuppliersResponse, error) {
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

	suppliers, totalCount, err := s.contractSvc.ListSuppliersWithSummary(ctx, limit, offset, sortCriteria)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to list suppliers: %v", err)
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(limit)))

	var pbSuppliers []*pb.SupplierData
	for _, supplier := range suppliers {
		pbSuppliers = append(pbSuppliers, &pb.SupplierData{
			SupplierBin: supplier.SupplierBIN,
			ContractDiffs: []*contractpb.ContractDiff{
				{
					Id:                         supplier.ContractDiff.ID,
					LastId:                     supplier.ContractDiff.LastID,
					FirstId:                    supplier.ContractDiff.FirstID,
					ContractSumDiffPercent:     tools.Float64Value(supplier.ContractDiff.ContractSumDiffPercent),
					ContractSumWndsDiffPercent: tools.Float64Value(supplier.ContractDiff.ContractSumWndsDiffPercent),
					FaktSumDiffPercent:         tools.Float64Value(supplier.ContractDiff.FaktSumDiffPercent),
					FaktSumWndsDiffPercent:     tools.Float64Value(supplier.ContractDiff.FaktSumWndsDiffPercent),
					CalculatedAt:               supplier.ContractDiff.CalculatedAt,
				},
			},
			CustomerSupplierPairs: []*pairpb.CustomerSupplierPair{
				{
					Id:                 supplier.CustomerSupplierPair.ID,
					CustomerBin:        supplier.CustomerSupplierPair.CustomerBIN,
					SupplierBin:        supplier.CustomerSupplierPair.SupplierBIN,
					Count:              int32(supplier.CustomerSupplierPair.Count),
					SupplierPercentage: supplier.CustomerSupplierPair.SupplierPercentage,
					CustomerPercentage: supplier.CustomerSupplierPair.CustomerPercentage,
				},
			},
			ProblematicContracts: []*problematicpb.ProblematicContract{
				{
					Id:                supplier.ProblematicContract.ID,
					ContractNumberSys: supplier.ProblematicContract.ContractNumberSys,
					Crdate:            supplier.ProblematicContract.CrDate,
					PayDate:           supplier.ProblematicContract.PayDate,
					ActTypes:          supplier.ProblematicContract.ActTypes,
				},
			},
		})
	}

	response := &pb.ListSuppliersResponse{
		Suppliers: pbSuppliers,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  int32(page),
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: int32(limit),
		},
	}

	return response, nil
}

func (s *Implementation) ListCustomers(ctx context.Context, req *pb.ListCustomersRequest) (*pb.ListCustomersResponse, error) {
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

	customers, totalCount, err := s.contractSvc.ListCustomersWithSummary(ctx, limit, offset, sortCriteria)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to list customers: %v", err)
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(limit)))

	var pbCustomers []*pb.CustomerData
	for _, customer := range customers {
		pbCustomers = append(pbCustomers, &pb.CustomerData{
			CustomerBin: customer.CustomerBIN,
			ContractDiffs: []*contractpb.ContractDiff{
				{
					Id:                         customer.ContractDiff.ID,
					LastId:                     customer.ContractDiff.LastID,
					FirstId:                    customer.ContractDiff.FirstID,
					ContractSumDiffPercent:     tools.Float64Value(customer.ContractDiff.ContractSumDiffPercent),
					ContractSumWndsDiffPercent: tools.Float64Value(customer.ContractDiff.ContractSumWndsDiffPercent),
					FaktSumDiffPercent:         tools.Float64Value(customer.ContractDiff.FaktSumDiffPercent),
					FaktSumWndsDiffPercent:     tools.Float64Value(customer.ContractDiff.FaktSumWndsDiffPercent),
					CalculatedAt:               customer.ContractDiff.CalculatedAt,
				},
			},
			CustomerSupplierPairs: []*pairpb.CustomerSupplierPair{
				{
					Id:                 customer.CustomerSupplierPair.ID,
					CustomerBin:        customer.CustomerSupplierPair.CustomerBIN,
					SupplierBin:        customer.CustomerSupplierPair.SupplierBIN,
					Count:              int32(customer.CustomerSupplierPair.Count),
					SupplierPercentage: customer.CustomerSupplierPair.SupplierPercentage,
					CustomerPercentage: customer.CustomerSupplierPair.CustomerPercentage,
				},
			},
			ProblematicContracts: []*problematicpb.ProblematicContract{
				{
					Id:                customer.ProblematicContract.ID,
					ContractNumberSys: customer.ProblematicContract.ContractNumberSys,
					Crdate:            customer.ProblematicContract.CrDate,
					PayDate:           customer.ProblematicContract.PayDate,
					ActTypes:          customer.ProblematicContract.ActTypes,
				},
			},
		})
	}

	response := &pb.ListCustomersResponse{
		Customers: pbCustomers,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  int32(page),
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: int32(limit),
		},
	}

	return response, nil
}

func (s *Implementation) ListCustomersSuppliers(ctx context.Context, req *pb.ListCustomersSuppliersRequest) (*pb.ListCustomersSuppliersResponse, error) {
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

	customerSuppliers, totalCount, err := s.contractSvc.ListCustomersSuppliersWithSummary(ctx, limit, offset, sortCriteria)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to list customers-suppliers: %v", err)
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(limit)))

	var pbCustomerSuppliers []*pb.CustomerSupplierData
	for _, customerSupplier := range customerSuppliers {
		pbCustomerSuppliers = append(pbCustomerSuppliers, &pb.CustomerSupplierData{
			CustomerBin: customerSupplier.CustomerBIN,
			SupplierBin: customerSupplier.SupplierBIN,
			ContractDiffs: []*contractpb.ContractDiff{
				{
					Id:                         customerSupplier.ContractDiff.ID,
					LastId:                     customerSupplier.ContractDiff.LastID,
					FirstId:                    customerSupplier.ContractDiff.FirstID,
					ContractSumDiffPercent:     tools.Float64Value(customerSupplier.ContractDiff.ContractSumDiffPercent),
					ContractSumWndsDiffPercent: tools.Float64Value(customerSupplier.ContractDiff.ContractSumWndsDiffPercent),
					FaktSumDiffPercent:         tools.Float64Value(customerSupplier.ContractDiff.FaktSumDiffPercent),
					FaktSumWndsDiffPercent:     tools.Float64Value(customerSupplier.ContractDiff.FaktSumWndsDiffPercent),
					CalculatedAt:               customerSupplier.ContractDiff.CalculatedAt,
				},
			},
			CustomerSupplierPairs: []*pairpb.CustomerSupplierPair{
				{
					Id:                 customerSupplier.CustomerSupplierPair.ID,
					CustomerBin:        customerSupplier.CustomerSupplierPair.CustomerBIN,
					SupplierBin:        customerSupplier.CustomerSupplierPair.SupplierBIN,
					Count:              int32(customerSupplier.CustomerSupplierPair.Count),
					SupplierPercentage: customerSupplier.CustomerSupplierPair.SupplierPercentage,
					CustomerPercentage: customerSupplier.CustomerSupplierPair.CustomerPercentage,
				},
			},
			ProblematicContracts: []*problematicpb.ProblematicContract{
				{
					Id:                customerSupplier.ProblematicContract.ID,
					ContractNumberSys: customerSupplier.ProblematicContract.ContractNumberSys,
					Crdate:            customerSupplier.ProblematicContract.CrDate,
					PayDate:           customerSupplier.ProblematicContract.PayDate,
					ActTypes:          customerSupplier.ProblematicContract.ActTypes,
				},
			},
		})
	}

	response := &pb.ListCustomersSuppliersResponse{
		CustomerSupplierData: pbCustomerSuppliers,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  int32(page),
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: int32(limit),
		},
	}

	return response, nil
}
