package service

import (
	"context"
	"encoding/json"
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
	GetCommonPairs(ctx context.Context) ([]models.CustomerSupplierPair, error)
	DeleteCustomerSupplierPair(ctx context.Context, id int64) error
}

type CustomerSupplierPairServiceServer struct {
	pb.UnimplementedCustomerSupplierPairServiceServer
	repo CustomerSupplierPairRepository
}

func NewCustomerSupplierPairServiceServer(repo CustomerSupplierPairRepository) *CustomerSupplierPairServiceServer {
	return &CustomerSupplierPairServiceServer{repo: repo}
}

func (s *CustomerSupplierPairServiceServer) GetCommonPairs(ctx context.Context, req *pb.GetCommonPairsRequest) (*pb.GetCommonPairsResponse, error) {
	pairs, err := s.repo.GetCommonPairs(ctx)
	if err != nil {
		log.WithError(err).Error("Failed to fetch common pairs")
		return nil, status.Errorf(codes.Internal, "Failed to fetch common pairs")
	}

	var pbPairs []*pb.CustomerSupplierPair
	for _, pair := range pairs {
		pbPair := &pb.CustomerSupplierPair{
			Id:          pair.ID,
			CustomerBin: pair.CustomerBIN,
			SupplierBin: pair.SupplierBIN,
			Count:       int32(pair.Count),
		}
		pbPairs = append(pbPairs, pbPair)
	}

	return &pb.GetCommonPairsResponse{
		Pairs: pbPairs,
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

func (s *CustomerSupplierPairService) GetCommonPairs(ctx context.Context) ([]models.CustomerSupplierPair, error) {
	return s.repo.GetCommonPairs(ctx)
}

func (s *CustomerSupplierPairService) HandleCustomerSupplierPairRequest(w http.ResponseWriter, r *http.Request) {
	pairs, err := s.GetCommonPairs(r.Context())
	if err != nil {
		http.Error(w, "Failed to fetch common pairs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(pairs); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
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
