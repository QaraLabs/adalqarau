package customer_supplier_pair

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetCustomerSupplierPairsByID(ctx context.Context, req *pb.GetCustomerSupplierPairByIDRequest) (*pb.GetCustomerSupplierPairResponse, error) {
	pair, err := s.svc.GetCustomerSupplierPairByID(ctx, req.Id)
	if err != nil {
		log.WithError(err).Error("Failed to fetch customer supplier pair by id")
		return nil, status.Errorf(codes.Internal, "Failed to fetch customer supplier pair by id")
	}

	return &pb.GetCustomerSupplierPairResponse{
		Pair: &pb.CustomerSupplierPair{
			Id:                 pair.ID,
			CustomerBin:        pair.CustomerBIN,
			SupplierBin:        pair.SupplierBIN,
			Count:              int32(pair.Count),
			SupplierPercentage: pair.SupplierPercentage,
			CustomerPercentage: pair.CustomerPercentage,
			Supplier:           repackSupplier(pair.Supplier),
			Customer:           repackCustomer(pair.Customer),
		},
	}, nil
}
