package minimal_dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/DACA-Project/daca-api/internal/tools/filters"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetMinimalDumpingContracts(
	ctx context.Context,
	req *pb.GetMinimalDumpingContractsRequest,
) (*pb.GetMinimalDumpingContractsResponse, error) {
	const op = "GetMinimalDumpingContracts"

	contextInfo, err := contextinfo.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить информацию о контексте запроса",
			human_error.Internal,
		)
	}

	sortCriteria, err := new(models.SortCriteria).FromProto(req.GetSortCriteria())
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

	filter, err := filters.RepackGetIndicatorFilter(
		req.GetPage(),
		req.GetLimit(),
		sortCriteria,
		searchText,
		contextInfo.Regions,
		req.GetYear(),
		pb_shared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT,
		req.GetFaktTradeMethod(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Некорректные параметры запроса",
			human_error.BadRequest,
		)
	}

	contracts, totalCount, err := i.svc.GetMinimalDumpingContracts(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить 'Сверх низкие демпинговые договора'",
			human_error.Internal,
		)
	}

	// Convert to protobuf
	pbContracts := make([]*pb.MinimalDumpingContract, len(contracts))
	for idx, contract := range contracts {
		pbContracts[idx] = contract.ToProto()
	}

	// Calculate pagination
	totalPages := int32(0)
	if req.GetLimit() > 0 {
		totalPages = int32((totalCount + int(req.GetLimit()) - 1) / int(req.GetLimit()))
	}

	return &pb.GetMinimalDumpingContractsResponse{
		Contracts: pbContracts,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  req.GetPage(),
			CurrentLimit: req.GetLimit(),
			TotalCount:   int32(totalCount),
			TotalPages:   totalPages,
		},
	}, nil
}
