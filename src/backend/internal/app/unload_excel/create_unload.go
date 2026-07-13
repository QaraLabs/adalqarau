package unloadexcel

import (
	"context"

	"connectrpc.com/connect"
	"github.com/go-playground/validator/v10"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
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

func (impl *Implementation) CreateUnload(
	ctx context.Context,
	req *connect.Request[pb.CreateUnloadRequest],
) (*connect.Response[pb.CreateUnloadResponse], error) {
	const op = "unload_excel.Implementation.CreateUnload"

	if err := handlers.EnsureNotViewer(
		ctx,
		"Роль 'viewer' не может создавать выгрузки",
	); err != nil {
		return nil, err
	}

	reqValidation := createUnloadRequestValidation{
		Author: req.Msg.GetAuthor(),
	}

	validate := validator.New()
	if err := validate.Struct(reqValidation); err != nil {
		return nil, human_error.BadRequest(err, "Ошибка валидации данных выгрузки")
	}

	if req.Msg.GetIndicator() == pb.Indicator_INDICATOR_UNSPECIFIED {
		return nil, human_error.BadRequest(nil, "недопустимый индикатор")
	}
	if isUnsupportedRiskIndicatorExport(req.Msg.GetIndicator()) {
		return nil, human_error.BadRequest(
			nil,
			"Выгрузка для этого индикатора пока не поддерживается",
		)
	}
	if req.Msg.GetRequest() == nil {
		return nil, human_error.BadRequest(nil, "Не указаны параметры выгрузки")
	}
	if req.Msg.GetRequest().GetYear() <= 0 {
		return nil, human_error.BadRequest(nil, "Необходимо указать год выгрузки")
	}

	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		logger.Error(ctx, "Failed to get context info", logger.WithError(err))
		return nil, human_error.Internal(err, "Не удалось получить информацию о пользователе")
	}

	if req.Msg.GetAuthor() != contextInfo.Username {
		logger.Error(ctx, "Author does not match the context info")
		return nil, human_error.AccessDenied(
			nil,
			"Недостаточно прав для создания выгрузки",
		)
	}

	sortCriteria, err := new(export.SortCriteria).FromProto(req.Msg.GetRequest().GetSortCriteria())
	if err != nil {
		logger.Error(ctx, "Failed to extract sort criteria", logger.WithError(err))
		return nil, human_error.BadRequest(err, "Неверные параметры сортировки")
	}

	searchText := export.SortOption{}
	if req.Msg.GetRequest().GetSearchText() != nil {
		searchText = export.SortOption{
			Customer: req.Msg.GetRequest().GetSearchText().GetCustomer(),
			Supplier: req.Msg.GetRequest().GetSearchText().GetSupplier(),
			ID:       req.Msg.GetRequest().GetSearchText().GetId(),
		}
	}

	filter, err := filters.RepackGetIndicatorFilter(
		ctx,
		req.Msg.GetRequest().GetPage(),
		req.Msg.GetRequest().GetLimit(),
		sortCriteria,
		searchText,
		contextInfo.Regions,
		req.Msg.GetRequest().GetYear(),
		shared.SortIndicator(req.Msg.GetIndicator()),
		"",
		0, // Status: 0 = all statuses for exports
	)
	if err != nil {
		logger.Error(ctx, "Failed to repack request into filter", logger.WithError(err))
		return nil, human_error.BadRequest(err, "Неверные параметры запроса")
	}

	// Allow export requests up to 200 pages (4000 records),
	// overriding the default MaxLimit=1000 cap from RepackGetIndicatorFilter.
	const exportMaxLimit int32 = 4000
	requestedLimit := req.Msg.GetRequest().GetLimit()
	if requestedLimit > filters.MaxLimit && requestedLimit <= exportMaxLimit {
		filter.Limit = requestedLimit
		filter.Offset = (filter.Page - 1) * filter.Limit
	}

	var unload export.Unload
	unload.FromProto(req.Msg, filter)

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

	return connect.NewResponse(&pb.CreateUnloadResponse{
		UnloadId: unloadID,
	}), nil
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
