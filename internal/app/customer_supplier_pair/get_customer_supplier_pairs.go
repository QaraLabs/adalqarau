package customer_supplier_pair

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetCustomerSupplierPairs(
	ctx context.Context,
	req *pb.GetCustomerSupplierPairsRequest,
) (*pb.GetCustomerSupplierPairsResponse, error) {
	const op = "GetCustomerSupplierPairs"

	contextInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить информацию о контексте запроса",
			human_error.Internal,
		)
	}

	sortCriteria, err := tools.ExtractSortCriteria(req.GetSortCriteria())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Некорректные параметры сортировки",
			human_error.BadRequest,
		)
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
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Некорректные параметры запроса",
			human_error.BadRequest,
		)
	}

	pairs, totalCount, err := i.svc.GetCustomerSupplierPairs(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить список пар 'Заказчик - Поставщик'",
			human_error.Internal,
		)
	}

	if len(pairs) == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			nil,
			"Нет пар 'Заказчик - Поставщик' для указанных параметров",
			human_error.NotFound,
		)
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
