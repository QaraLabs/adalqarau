package unloadexcel

import (
	"context"

	"connectrpc.com/connect"
	"github.com/go-playground/validator/v10"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	shared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/filters"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

type createUnloadRequestValidation struct {
	Author string `validate:"required,min=3,max=50" json:"author"`
}

const exportMaxLimit int32 = 4000

func (impl *Implementation) CreateUnload(
	ctx context.Context,
	req *connect.Request[pb.CreateUnloadRequest],
) (*connect.Response[pb.CreateUnloadResponse], error) {
	const op = "unload_excel.Implementation.CreateUnload"

	contextInfo, err := validateCreateUnloadRequest(ctx, req.Msg)
	if err != nil {
		return nil, err
	}

	filter, err := buildCreateUnloadFilter(ctx, req.Msg, contextInfo.Regions)
	if err != nil {
		return nil, err
	}

	var unload export.Unload
	unload.FromProto(req.Msg, filter)
	unload.OwnerUserID = contextInfo.UserID
	if contextInfo.IsE2E {
		unload.CreatedByUserID = contextInfo.UserID
		unload.E2ERunID = contextInfo.E2ERunID
	}

	unloadID, err := impl.svc.CreateUnload(ctx, unload)
	if err != nil {
		logger.Error(ctx, "Failed to create unload", logger.WithError(err))
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось создать выгрузку. Попробуйте позже.",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.CreateUnloadResponse{UnloadId: unloadID}), nil
}

func validateCreateUnloadRequest(
	ctx context.Context,
	req *pb.CreateUnloadRequest,
) (*context_info.ContextInfo, error) {
	if err := handlers.EnsureNotViewer(
		ctx,
		"Роль 'viewer' не может создавать выгрузки",
	); err != nil {
		return nil, err
	}

	validate := validator.New()
	if err := validate.Struct(createUnloadRequestValidation{Author: req.GetAuthor()}); err != nil {
		return nil, human_error.BadRequest(err, "Ошибка валидации данных выгрузки")
	}

	if req.GetIndicator() == pb.Indicator_INDICATOR_UNSPECIFIED {
		return nil, human_error.BadRequest(nil, "недопустимый индикатор")
	}
	if isUnsupportedRiskIndicatorExport(req.GetIndicator()) {
		return nil, human_error.BadRequest(
			nil,
			"Выгрузка для этого индикатора пока не поддерживается",
		)
	}
	if req.GetRequest() == nil {
		return nil, human_error.BadRequest(nil, "Не указаны параметры выгрузки")
	}
	if req.GetRequest().GetYear() <= 0 {
		return nil, human_error.BadRequest(nil, "Необходимо указать год выгрузки")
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

	return contextInfo, nil
}

func buildCreateUnloadFilter(
	ctx context.Context,
	req *pb.CreateUnloadRequest,
	regions region.Regions,
) (export.GetIndicatorFilter, error) {
	sortCriteria, err := new(export.SortCriteria).FromProto(req.GetRequest().GetSortCriteria())
	if err != nil {
		logger.Error(ctx, "Failed to extract sort criteria", logger.WithError(err))
		return export.GetIndicatorFilter{}, human_error.BadRequest(err, "Неверные параметры сортировки")
	}

	searchText := export.SortOption{}
	if req.GetRequest().GetSearchText() != nil {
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
		regions,
		req.GetRequest().GetYear(),
		shared.SortIndicator(req.GetIndicator()),
		"",
		0,
	)
	if err != nil {
		logger.Error(ctx, "Failed to repack request into filter", logger.WithError(err))
		return export.GetIndicatorFilter{}, human_error.BadRequest(err, "Неверные параметры запроса")
	}

	requestedLimit := req.GetRequest().GetLimit()
	if requestedLimit > filters.MaxLimit && requestedLimit <= exportMaxLimit {
		filter.Limit = requestedLimit
		filter.Offset = (filter.Page - 1) * filter.Limit
	}
	return filter, nil
}

func isUnsupportedRiskIndicatorExport(indicator pb.Indicator) bool {
	if int32(indicator) == 14 {
		return true
	}

	switch indicator {
	case pb.Indicator_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		pb.Indicator_INDICATOR_DUPLICATE_PLAN_COSTS,
		pb.Indicator_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		return true
	default:
		return false
	}
}
