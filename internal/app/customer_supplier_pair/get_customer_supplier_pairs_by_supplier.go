package customer_supplier_pair

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetCustomerSupplierPairsBySupplier(ctx context.Context, req *pb.GetCustomerSupplierPairsBySupplierRequest) (*pb.GetCustomerSupplierPairsResponse, error) {
	pairs, err := s.svc.GetCustomerSupplierPairsBySupplier(ctx, req.SupplierBin)
	if err != nil {
		log.WithError(err).Error("Failed to fetch customer supplier pairs by supplier")
		return nil, status.Errorf(codes.Internal, "Failed to fetch customer supplier pairs by supplier")
	}

	var pbPairs []*pb.CustomerSupplierPair
	for _, pair := range pairs {
		pbPair := &pb.CustomerSupplierPair{
			Id:                 pair.ID,
			CustomerBin:        pair.CustomerBIN,
			SupplierBin:        pair.SupplierBIN,
			Count:              int32(pair.Count),
			CustomerPercentage: pair.CustomerPercentage,
			SupplierPercentage: pair.SupplierPercentage,
			Supplier:           repackSupplier(pair.Supplier),
			Customer:           repackCustomer(pair.Customer),
		}
		pbPairs = append(pbPairs, pbPair)
	}

	return &pb.GetCustomerSupplierPairsResponse{
		Pairs: pbPairs,
	}, nil
}
