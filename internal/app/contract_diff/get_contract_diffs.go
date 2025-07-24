package contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/DACA-Project/daca-api/internal/tools/filters"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/DACA-Project/daca-api/internal/tools/pagination"
)

func (i *Implementation) GetContractDiffs(
	ctx context.Context,
	req *pb.GetContractDiffsRequest,
) (*pb.GetContractDiffsResponse, error) {
	const op = "GetContractDiffs"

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
		pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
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

	contractDiffs, totalCount, err := i.svc.GetContractDiffs(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить список 'Увеличение суммы договора'",
			human_error.Internal,
		)
	}

	if len(contractDiffs) == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			nil,
			"Не удалось найти 'Увеличение суммы договора' по указанным критериям",
			human_error.NotFound,
		)
	}

	totalPages := pagination.GetTotalPages(totalCount, filter.Limit)

	var pbContractDiffs []*pb.ContractDiff
	for _, diff := range contractDiffs {
		pbContractDiffs = append(pbContractDiffs, diff.ToProto())
	}

	return &pb.GetContractDiffsResponse{
		ContractDiffs: pbContractDiffs,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  filter.Page,
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: filter.Limit,
		},
	}, nil
}
