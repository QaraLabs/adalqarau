package customer_supplier_pair

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"

	pb "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetCustomerSupplierPairs(
	ctx context.Context,
	req *pb.GetCustomerSupplierPairsRequest,
) (*pb.GetCustomerSupplierPairsResponse, error) {
	const op = "GetCustomerSupplierPairs"

	result, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			// Legacy fields for backward compatibility
			Page:  req.GetPage(),  //nolint:staticcheck // deprecated until 2025-09-15
			Limit: req.GetLimit(), //nolint:staticcheck // deprecated until 2025-09-15
			// New structured pagination
			Pagination:      req.GetPagination(),
			SortCriteria:    req.GetSortCriteria(),
			SearchText:      req.GetSearchText(),
			Year:            req.GetYear(),
			FaktTradeMethod: "",
			Status:          int32(req.GetStatus()),
		},
		pbshared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
		i.svc.GetCustomerSupplierPairs,
		new(analysis.CustomerSupplierPair).ToProtoSlice,
		func(pbPairs []*pb.CustomerSupplierPair, page *pbshared.PageDescriptor) interface{} {
			return &pb.GetCustomerSupplierPairsResponse{
				Pairs: pbPairs,
				Page:  page,
			}
		},
		"Нет пар 'Заказчик - Поставщик' для указанных параметров",
	)
	if err != nil {
		return nil, err
	}

	response, ok := result.(*pb.GetCustomerSupplierPairsResponse)
	if !ok {
		return nil, human_error.Internal(nil, "Unexpected response type")
	}
	return response, nil
}
