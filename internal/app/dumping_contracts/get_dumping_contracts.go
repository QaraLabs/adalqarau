package dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetDumpingContracts(
	ctx context.Context,
	req *pb.GetDumpingContractsRequest,
) (*pb.GetDumpingContractsResponse, error) {
	const op = "GetDumpingContracts"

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
		pb_shared.SortIndicator_SORT_INDICATOR_DUMPING_CONTRACT,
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

	contracts, totalCount, err := i.svc.GetDumpingContracts(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить 'Сверх демпинговые договоры'",
			human_error.Internal,
		)
	}

	if len(contracts) == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Нет доступных 'Сверх демпинговых договоров'",
			human_error.NotFound,
		)
	}

	totalPages := tools.GetTotalPages(totalCount, filter.Limit)

	var pbContracts []*pb.DumpingContract
	for _, contract := range contracts {
		pbContracts = append(pbContracts, repackDumpingContract(contract))
	}

	return &pb.GetDumpingContractsResponse{
		Contracts: pbContracts,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  filter.Page,
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: filter.Limit,
		},
	}, nil
}

func repackDumpingContract(contract models.DumpingContract) *pb.DumpingContract {
	return &pb.DumpingContract{
		Id:                contract.ID,
		DumpingPercentage: contract.DumpingPercentage,
		TotalPlannedSum:   contract.TotalPlannedSum,
		TotalContractSum:  contract.TotalContractSum,
		FaktTradeMethod:   contract.FaktTradeName,
		Customer:          repackCustomer(contract.Customer),
		Supplier:          repackSupplier(contract.Supplier),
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
