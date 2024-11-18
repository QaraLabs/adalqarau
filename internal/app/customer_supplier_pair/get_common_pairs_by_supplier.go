package customer_supplier_pair

import (
	"context"

	pb "github.com/RomanVassilchenko/DACA/internal/api/customer_supplier_pair"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetCommonPairsBySupplier(ctx context.Context, req *pb.GetCommonPairsBySupplierRequest) (*pb.GetCommonPairsResponse, error) {
	pairs, err := s.svc.GetCommonPairsBySupplier(ctx, req.SupplierBin)
	if err != nil {
		log.WithError(err).Error("Failed to fetch common pairs by supplier")
		return nil, status.Errorf(codes.Internal, "Failed to fetch common pairs by supplier")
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
		}
		pbPairs = append(pbPairs, pbPair)
	}

	return &pb.GetCommonPairsResponse{
		Pairs: pbPairs,
	}, nil
}
