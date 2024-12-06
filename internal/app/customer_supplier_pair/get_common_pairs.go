package customer_supplier_pair

import (
	"context"
	"fmt"
	"math"

	pb "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetCustomerSupplierPairs(ctx context.Context, req *pb.GetCustomerSupplierPairsRequest) (*pb.GetCustomerSupplierPairsResponse, error) {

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

	pairs, totalCount, err := s.svc.GetCustomerSupplierPairs(ctx, limit, offset, sortCriteria)
	if err != nil {
		log.WithError(err).Error("Failed to fetch customer supplier pairs")
		return nil, status.Errorf(codes.Internal, "Failed to fetch customer supplier pairs")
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

	return &pb.GetCustomerSupplierPairsResponse{
		Pairs: pbPairs,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  int32(page),
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: int32(limit),
		},
	}, nil
}
