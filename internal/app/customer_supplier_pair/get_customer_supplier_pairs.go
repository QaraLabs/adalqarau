package customer_supplier_pair

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) GetCustomerSupplierPairs(
	ctx context.Context,
	req *pb.GetCustomerSupplierPairsRequest,
) (*pb.GetCustomerSupplierPairsResponse, error) {
	contextInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get context info")
		return nil, status.Errorf(codes.Internal, "Failed to get context info")
	}

	sortCriteria, err := tools.ExtractSortCriteria(req.GetSortCriteria())
	if err != nil {
		log.Error().Err(err).Msg("Invalid sorting parameters")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid sorting parameters: %v", err)
	}

	searchText := models.SortOption{}
	if req.GetSearchText() != nil {
		searchText = models.SortOption{
			Customer: req.GetSearchText().GetCustomer(),
			Supplier: req.GetSearchText().GetSupplier(),
			ID:       req.GetSearchText().GetId(),
		}
	}

	filter, err := tools.RepackGetIndicatorFilter(
		req.GetPage(),
		req.GetLimit(),
		sortCriteria,
		searchText,
		contextInfo.Regions,
		req.GetYear(),
		pb_shared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
		"",
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to parse request into filter")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid request parameters: %v", err)
	}

	pairs, totalCount, err := i.svc.GetCustomerSupplierPairs(ctx, filter)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch customer supplier pairs")
		return nil, status.Errorf(codes.Internal, "Failed to fetch customer supplier pairs")
	}

	totalPages := tools.GetTotalPages(totalCount, filter.Limit)

	var pbPairs []*pb.CustomerSupplierPair
	for _, pair := range pairs {
		pbPairs = append(pbPairs, repackCustomerSupplierPair(pair))
	}

	return &pb.GetCustomerSupplierPairsResponse{
		Pairs: pbPairs,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  filter.Page,
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: filter.Limit,
		},
	}, nil
}

func repackCustomerSupplierPair(pair models.CustomerSupplierPair) *pb.CustomerSupplierPair {
	return &pb.CustomerSupplierPair{
		Id:                 pair.ID,
		CustomerBin:        pair.CustomerBIN,
		SupplierBin:        pair.SupplierBIN,
		Count:              int32(pair.Count),
		CustomerPercentage: pair.CustomerPercentage,
		SupplierPercentage: pair.SupplierPercentage,
		Supplier:           repackSupplier(pair.Supplier),
		Customer:           repackCustomer(pair.Customer),
	}
}

func repackSupplier(s models.Company) *pb_shared.Supplier {
	return &pb_shared.Supplier{
		Pid:      s.PID,
		Bin:      s.BIN,
		Name:     s.NameRu,
		FullName: s.FullNameRu,
	}
}

func repackCustomer(c models.Company) *pb_shared.Customer {
	return &pb_shared.Customer{
		Pid:      c.PID,
		Bin:      c.BIN,
		Name:     c.NameRu,
		FullName: c.FullNameRu,
	}
}
