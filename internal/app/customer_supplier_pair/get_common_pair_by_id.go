package customer_supplier_pair

import (
	"context"

	pb "github.com/RomanVassilchenko/DACA/internal/api/customer_supplier_pair"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetCommonPairsByID(ctx context.Context, req *pb.GetCommonPairByIDRequest) (*pb.GetCommonPairResponse, error) {
	pair, err := s.svc.GetCommonPairByID(ctx, req.Id)
	if err != nil {
		log.WithError(err).Error("Failed to fetch common pair by id")
		return nil, status.Errorf(codes.Internal, "Failed to fetch common pair by id")
	}

	return &pb.GetCommonPairResponse{
		Pair: &pb.CustomerSupplierPair{
			Id:                 pair.ID,
			CustomerBin:        pair.CustomerBIN,
			SupplierBin:        pair.SupplierBIN,
			Count:              int32(pair.Count),
			SupplierPercentage: pair.SupplierPercentage,
			CustomerPercentage: pair.CustomerPercentage,
		},
	}, nil
}
