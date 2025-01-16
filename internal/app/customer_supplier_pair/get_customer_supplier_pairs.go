package customer_supplier_pair

import (
	"context"
	"math"

	pb "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetCustomerSupplierPairs(ctx context.Context, req *pb.GetCustomerSupplierPairsRequest) (*pb.GetCustomerSupplierPairsResponse, error) {

	contextInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		log.WithError(err).Error("Failed to get context info")
		return nil, status.Errorf(codes.Internal, "Failed to get context info")
	}

	sortFieldInt32 := make([]int32, len(req.SortField))
	for i, field := range req.SortField {
		sortFieldInt32[i] = int32(field)
	}

	filter, err := tools.RepackGetIndicatorFilter(
		req.Page,
		req.Limit,
		sortFieldInt32,
		req.SortOrder,
		pb.SortField_name,
		req.SearchText,
		contextInfo.Regions,
		req.Year,
	)
	if err != nil {
		log.WithError(err).Error("Failed to parse request into filter")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid request parameters: %v", err)
	}

	pairs, totalCount, err := s.svc.GetCustomerSupplierPairs(ctx, filter)
	if err != nil {
		log.WithError(err).Error("Failed to fetch customer supplier pairs")
		return nil, status.Errorf(codes.Internal, "Failed to fetch customer supplier pairs")
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(filter.Limit)))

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
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  int32(filter.Page),
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: int32(filter.Limit),
		},
	}, nil
}

func repackSupplier(s models.Supplier) *pb_shared.Supplier {
	return &pb_shared.Supplier{
		Pid:      s.PID,
		Bin:      s.BIN,
		Name:     s.NameRu,
		FullName: s.FullNameRu,
	}
}

func repackCustomer(c models.Customer) *pb_shared.Customer {
	return &pb_shared.Customer{
		Pid:      c.PID,
		Bin:      c.BIN,
		Name:     c.NameRu,
		FullName: c.FullNameRu,
	}
}
