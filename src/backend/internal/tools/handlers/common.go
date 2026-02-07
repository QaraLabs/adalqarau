package handlers

import (
	"context"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"

	"github.com/DACA-Project/daca/src/backend/internal/model/export"
	"github.com/DACA-Project/daca/src/backend/internal/model/region"

	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/filters"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
	"github.com/DACA-Project/daca/src/backend/internal/tools/pagination"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// GetContextInfoSafely извлекает информацию о контексте с обработкой ошибок.
func GetContextInfoSafely(
	ctx context.Context,
	operation string,
) (*context_info.ContextInfo, error) {
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			operation,
			err,
			"Не удалось получить информацию о контексте запроса",
			human_error.Internal,
		)
	}
	return contextInfo, nil
}

// ParseSortCriteria парсит критерии сортировки с обработкой ошибок.
func ParseSortCriteria(
	sortCriteria []*pbshared.SortCriteria,
	operation string,
) ([]export.SortCriteria, error) {
	criteria, err := new(export.SortCriteria).FromProto(sortCriteria)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			operation,
			err,
			"Неверные параметры сортировки",
			human_error.BadRequest,
		)
	}
	return criteria, nil
}

// BuildSearchText создает поисковый текст из протобуф сообщения.
func BuildSearchText(searchText *pbshared.SortOptions) export.SortOption {
	result := export.SortOption{}
	if searchText != nil {
		result = export.SortOption{
			Customer: searchText.GetCustomer(),
			Supplier: searchText.GetSupplier(),
			ID:       searchText.GetId(),
		}
	}
	return result
}

// BuildIndicatorFilter создает фильтр для индикаторов с общими параметрами.
func BuildIndicatorFilter(
	ctx context.Context,
	page, limit int32,
	sortCriteria []export.SortCriteria,
	searchText export.SortOption,
	regions region.Regions,
	year *int32,
	indicator pbshared.SortIndicator,
	faktTradeMethod *string,
	status int32,
	operation string,
) (export.GetIndicatorFilter, error) {
	yearValue := int32(0)
	if year != nil {
		yearValue = *year
	}
	faktTradeMethodValue := ""
	if faktTradeMethod != nil {
		faktTradeMethodValue = *faktTradeMethod
	}
	filter, err := filters.RepackGetIndicatorFilter(
		ctx,
		page,
		limit,
		sortCriteria,
		searchText,
		regions,
		yearValue,
		indicator,
		faktTradeMethodValue,
		status,
	)
	if err != nil {
		return export.GetIndicatorFilter{}, human_error.GetHumanErrorOrWrap(
			operation,
			err,
			"Неверные параметры запроса",
			human_error.BadRequest,
		)
	}
	return filter, nil
}

// BuildPageDescriptor создает дескриптор страницы для ответа.
func BuildPageDescriptor(
	totalCount int,
	filter *export.GetIndicatorFilter,
) *pbshared.PageDescriptor {
	totalPages := pagination.GetTotalPages(totalCount, filter.Limit)
	return &pbshared.PageDescriptor{
		CurrentPage:  filter.Page,
		TotalPages:   int32(totalPages),
		TotalCount:   int32(totalCount),
		CurrentLimit: filter.Limit,
	}
}

// HandleYearsRequest обрабатывает запросы на получение доступных годов.
func HandleYearsRequest[T any](
	ctx context.Context,
	operation string,
	getYearsFunc func(context.Context) ([]int32, error),
	responseBuilder func([]int32) T,
	notFoundMessage string,
) (T, error) {
	var zero T

	years, err := getYearsFunc(ctx)
	if err != nil {
		return zero, human_error.GetHumanErrorOrWrap(
			operation,
			err,
			"Не удалось получить доступные годы",
			human_error.Internal,
		)
	}

	if len(years) == 0 {
		return zero, human_error.GetHumanErrorOrWrap(
			operation,
			nil,
			notFoundMessage,
			human_error.NotFound,
		)
	}

	return responseBuilder(years), nil
}

// HandleFaktTradeMethodsRequest обрабатывает запросы на получение методов закупок.
func HandleFaktTradeMethodsRequest[T any](
	ctx context.Context,
	operation string,
	getFaktTradeMethodsFunc func(context.Context) ([]string, error),
	responseBuilder func([]string) T,
	notFoundMessage string,
) (T, error) {
	var zero T

	faktTradeMethods, err := getFaktTradeMethodsFunc(ctx)
	if err != nil {
		return zero, human_error.GetHumanErrorOrWrap(
			operation,
			err,
			"Не удалось получить доступные методы закупок",
			human_error.Internal,
		)
	}

	if len(faktTradeMethods) == 0 {
		return zero, human_error.GetHumanErrorOrWrap(
			operation,
			nil,
			notFoundMessage,
			human_error.NotFound,
		)
	}

	return responseBuilder(faktTradeMethods), nil
}

// ToProtoTimestamp converts optional time to protobuf timestamp.
func ToProtoTimestamp(value *time.Time) *timestamppb.Timestamp {
	if value == nil || value.IsZero() {
		return nil
	}
	return timestamppb.New(*value)
}

// ResolveLastUpdated fetches last updated timestamp and logs on failure.
func ResolveLastUpdated(
	ctx context.Context,
	fetch func(context.Context) (*time.Time, error),
	operation string,
) *timestamppb.Timestamp {
	updatedAt, err := fetch(ctx)
	if err != nil {
		logger.Warn(ctx, "Failed to load last updated timestamp",
			logger.WithString("operation", operation),
			logger.WithError(err))
		return nil
	}
	return ToProtoTimestamp(updatedAt)
}
