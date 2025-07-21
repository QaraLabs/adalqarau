package problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetProblematicContracts(
	ctx context.Context,
	req *pb.GetProblematicContractsRequest,
) (*pb.GetProblematicContractsResponse, error) {
	const op = "GetProblematicContracts"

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
			"Неверные параметры сортировки",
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
		pb_shared.SortIndicator_SORT_INDICATOR_PROBLEMATIC_CONTRACT,
		req.GetFaktTradeMethod(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Неверные параметры запроса",
			human_error.BadRequest,
		)
	}

	contracts, totalCount, err := i.svc.GetProblematicContracts(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить 'Ускоренное согласование оплаты'",
			human_error.Internal,
		)
	}

	if totalCount == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Нет доступных 'Ускоренное согласование оплаты'",
			human_error.NotFound,
		)
	}

	totalPages := tools.GetTotalPages(totalCount, filter.Limit)

	var pbContracts []*pb.ProblematicContract
	for _, contract := range contracts {
		pbContracts = append(pbContracts, repackProblematicContract(contract))
	}

	return &pb.GetProblematicContractsResponse{
		Contracts: pbContracts,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  filter.Page,
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: filter.Limit,
		},
	}, nil
}

func repackProblematicContract(contract models.ProblematicContract) *pb.ProblematicContract {
	return &pb.ProblematicContract{
		Id:                contract.ID,
		ContractNumberSys: contract.ContractNumberSys,
		Crdate:            contract.CrDate,
		PayDate:           contract.PayDate,
		ActTypes:          contract.ActTypes,
		PaySum:            contract.PaySum,
		Supplier:          repackSupplier(contract.Supplier),
		Customer:          repackCustomer(contract.Customer),
		RegionId:          contract.RegionID,
		FaktTradeMethod:   contract.FaktTradeName,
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
