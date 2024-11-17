package service

import (
	"context"
	"math"
	"net/http"
	"strconv"

	pb "github.com/RomanVassilchenko/DACA/internal/api/customer_supplier_pair"
	"github.com/RomanVassilchenko/DACA/internal/models"
	"github.com/gorilla/mux"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CustomerSupplierPairRepository interface {
	ProcessContractsForPairs(ctx context.Context) error
	SaveContractsCustomerSupplierRaw(ctx context.Context, contracts models.ContractsCustomerSupplierRaw) error
	GetCommonPairs(ctx context.Context, limit, offset int, sortCriteria []models.CustomerSupplierPairSortCriteria, sortOrder []string) ([]models.CustomerSupplierPair, error)
	GetTotalCommonPairsCount(ctx context.Context) (int64, error)
	DeleteCustomerSupplierPair(ctx context.Context, id int64) error
	GetPairsBySupplier(ctx context.Context, supplierBIN string) ([]models.CustomerSupplierPair, error)
	GetPairsByCustomer(ctx context.Context, customerBIN string) ([]models.CustomerSupplierPair, error)
}

type CustomerSupplierPairServiceServer struct {
	pb.UnimplementedCustomerSupplierPairServiceServer
	repo CustomerSupplierPairRepository
}

func NewCustomerSupplierPairServiceServer(repo CustomerSupplierPairRepository) *CustomerSupplierPairServiceServer {
	return &CustomerSupplierPairServiceServer{repo: repo}
}

func (s *CustomerSupplierPairServiceServer) GetCommonPairs(ctx context.Context, req *pb.GetCommonPairsRequest) (*pb.GetCommonPairsResponse, error) {

	page := int(req.Page)
	if page < 1 {
		page = 1
	}

	limit := int(req.Limit)
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	sortCriteria := req.Sort
	sortOrder := req.Order

	var criteria []models.CustomerSupplierPairSortCriteria
	validSortFields := map[string]models.CustomerSupplierPairSortCriteria{
		"count":               models.CustomerSupplierPairCount,
		"supplier_percentage": models.CustomerSupplierSupplierPercentage,
		"customer_percentage": models.CustomerSupplierCustomerPercentage,
	}

	for _, sortField := range sortCriteria {
		if criterion, ok := validSortFields[sortField]; ok {
			criteria = append(criteria, criterion)
		} else {
			return nil, status.Errorf(codes.InvalidArgument, "Invalid sort parameter: %s", sortField)
		}
	}

	pairs, err := s.repo.GetCommonPairs(ctx, limit, offset, criteria, sortOrder)
	if err != nil {
		log.WithError(err).Error("Failed to fetch common pairs")
		return nil, status.Errorf(codes.Internal, "Failed to fetch common pairs")
	}

	totalCount, err := s.repo.GetTotalCommonPairsCount(ctx)
	if err != nil {
		log.WithError(err).Error("Failed to get total common pairs count")
		return nil, status.Errorf(codes.Internal, "Failed to get total common pairs count")
	}
	totalPages := int(math.Ceil(float64(totalCount) / float64(limit)))

	var pbPairs []*pb.CustomerSupplierPair
	for _, pair := range pairs {
		pbPair := &pb.CustomerSupplierPair{
			Id:                 pair.ID,
			CustomerBin:        pair.CustomerBIN,
			SupplierBin:        pair.SupplierBIN,
			Count:              int32(pair.Count),
			CustomerPercentage: pair.CustomerPercentage,
			SupplierPercentage: pair.SupplierPercentage,
		}
		pbPairs = append(pbPairs, pbPair)
	}

	return &pb.GetCommonPairsResponse{
		Pairs: pbPairs,
		Page: &pb.PageDescriptor{
			CurrentPage:  int32(page),
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: int32(limit),
		},
	}, nil
}

func (s *CustomerSupplierPairServiceServer) DeleteCustomerSupplierPair(ctx context.Context, req *pb.DeleteCustomerSupplierPairRequest) (*pb.DeleteCustomerSupplierPairResponse, error) {
	if err := s.repo.DeleteCustomerSupplierPair(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to delete customer-supplier pair")
	}

	return &pb.DeleteCustomerSupplierPairResponse{
		Message: "Customer-supplier pair deleted successfully",
	}, nil
}

type CustomerSupplierPairService struct {
	repo CustomerSupplierPairRepository
}

func NewCustomerSupplierPairService(repo CustomerSupplierPairRepository) *CustomerSupplierPairService {
	return &CustomerSupplierPairService{repo: repo}
}

func (s *CustomerSupplierPairService) ProcessContractsForPairs(ctx context.Context) error {
	return s.repo.ProcessContractsForPairs(ctx)
}

func (s *CustomerSupplierPairService) SaveContractsCustomerSupplierRaw(ctx context.Context, contracts models.ContractsCustomerSupplierRaw) error {
	return s.repo.SaveContractsCustomerSupplierRaw(ctx, contracts)
}

func (s *CustomerSupplierPairService) HandleDeleteCustomerSupplierPair(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := s.repo.DeleteCustomerSupplierPair(r.Context(), id); err != nil {
		http.Error(w, "Failed to delete customer-supplier pair", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
