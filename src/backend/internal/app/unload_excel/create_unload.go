package unload_excel

import (
	"context"

	"connectrpc.com/connect"
	"github.com/go-playground/validator/v10"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"
	shared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/unload_excel/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/filters"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

// CreateUnloadRequest validation struct.
type createUnloadRequestValidation struct {
	Author string `validate:"required,min=3,max=50" json:"author"`
}

func (i *Implementation) CreateUnload(
	ctx context.Context,
	req *connect.Request[pb.CreateUnloadRequest],
) (*connect.Response[pb.CreateUnloadResponse], error) {
	const op = "CreateUnload"

	roles, _ := ctx.Value(context_info.RolesContextKey).(auth.UserRoles)
	if roles.IsViewer() {
		return nil, human_error.AccessDenied(nil, "Роль 'viewer' не может создавать выгрузки")
	}

	// Validate request DTOs at API boundary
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
	if req.Msg.GetRequest() != nil && req.Msg.GetRequest().GetSearchText() != nil {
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

	return connect.NewResponse(&pb.CreateUnloadResponse{
		UnloadId: unloadID,
	}), nil
}
