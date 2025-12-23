package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/context_info"

	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/go-playground/validator/v10"

	"github.com/DACA-Project/daca-api/internal/model/export"

	shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
	"github.com/DACA-Project/daca-api/internal/tools/filters"
)

// CreateUnloadRequest validation struct.
type createUnloadRequestValidation struct {
	Author string `validate:"required,min=3,max=50" json:"author"`
}

func (i *Implementation) CreateUnload(
	ctx context.Context,
	req *pb.CreateUnloadRequest,
) (*pb.CreateUnloadResponse, error) {
	const op = "CreateUnload"

	// Validate request DTOs at API boundary
	reqValidation := createUnloadRequestValidation{
		Author: req.GetAuthor(),
	}

	validate := validator.New()
	if err := validate.Struct(reqValidation); err != nil {
		return nil, human_error.BadRequest(err, "Ошибка валидации данных выгрузки")
	}

	if req.GetIndicator() == pb.Indicator_INDICATOR_UNSPECIFIED {
		return nil, human_error.BadRequest(nil, "недопустимый индикатор")
	}

	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		logger.Error(ctx, "Failed to get context info", logger.WithError(err))
		return nil, human_error.Internal(err, "Не удалось получить информацию о пользователе")
	}

	if req.GetAuthor() != contextInfo.Username {
		logger.Error(ctx, "Author does not match the context info")
		return nil, human_error.AccessDenied(
			nil,
			"Недостаточно прав для создания выгрузки",
		)
	}

	sortCriteria, err := new(export.SortCriteria).FromProto(req.GetRequest().GetSortCriteria())
	if err != nil {
		logger.Error(ctx, "Failed to extract sort criteria", logger.WithError(err))
		return nil, human_error.BadRequest(err, "Неверные параметры сортировки")
	}

	searchText := export.SortOption{}
	if req.GetRequest() != nil && req.GetRequest().GetSearchText() != nil {
		searchText = export.SortOption{
			Customer: req.GetRequest().GetSearchText().GetCustomer(),
			Supplier: req.GetRequest().GetSearchText().GetSupplier(),
			ID:       req.GetRequest().GetSearchText().GetId(),
		}
	}

	filter, err := filters.RepackGetIndicatorFilter(
		ctx,
		req.GetRequest().GetPage(),
		req.GetRequest().GetLimit(),
		sortCriteria,
		searchText,
		contextInfo.Regions,
		req.GetRequest().GetYear(),
		shared.SortIndicator(req.GetIndicator()),
		"",
		0, // Status: 0 = all statuses for exports
	)
	if err != nil {
		logger.Error(ctx, "Failed to repack request into filter", logger.WithError(err))
		return nil, human_error.BadRequest(err, "Неверные параметры запроса")
	}
	filter.IsFetchAll = req.GetRequest().GetIsFetchAll()

	var unload export.Unload
	unload.FromProto(req, filter)

	unloadID, err := i.svc.CreateUnload(ctx, unload)
	if err != nil {
		logger.Error(ctx, "Failed to create unload", logger.WithError(err))
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось создать выгрузку. Попробуйте позже.",
			human_error.Internal,
		)
	}

	return &pb.CreateUnloadResponse{
		UnloadId: unloadID,
	}, nil
}
