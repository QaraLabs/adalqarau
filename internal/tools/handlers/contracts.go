package handlers

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/export"

	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

// ContractUpdateRequest представляет общий запрос обновления контракта.
type ContractUpdateRequest struct {
	ID     int64
	Status int32
	Reason *string
}

// ProcessContractUpdate обрабатывает обновление контракта с общей логикой.
func ProcessContractUpdate[T any](
	ctx context.Context,
	operation string,
	req ContractUpdateRequest,
	indicator export.Indicator,
	updateFunc func(context.Context, common.UpdateRequest) error,
	responseBuilder func() T,
	errorMessage string,
) (T, error) {
	var zero T

	ctxInfo, err := contextinfo.GetContextInfo(ctx)
	if err != nil {
		return zero, human_error.GetHumanErrorOrWrap(
			operation,
			err,
			"Не удалось получить информацию о контексте запроса",
			human_error.Internal,
		)
	}

	reasonValue := ""
	if req.Reason != nil {
		reasonValue = *req.Reason
	}
	updateRequest := common.GetUpdateRequest(
		indicator,
		req.ID,
		int(req.Status),
		ctxInfo.Username,
		time.Now(),
		reasonValue,
	)

	if err = updateFunc(ctx, updateRequest); err != nil {
		return zero, human_error.GetHumanErrorOrWrap(
			operation,
			err,
			errorMessage,
			human_error.Internal,
		)
	}

	return responseBuilder(), nil
}

// GetContractsRequest представляет общий запрос получения контрактов.
type GetContractsRequest struct {
	Page            int32
	Limit           int32
	SortCriteria    []*pb_shared.SortCriteria
	SearchText      *pb_shared.SortOptions
	Year            int32
	FaktTradeMethod string
}

// ProcessGetContracts обрабатывает получение контрактов с общей логикой.
func ProcessGetContracts[T any, C any](
	ctx context.Context,
	operation string,
	req GetContractsRequest,
	indicator pb_shared.SortIndicator,
	getContractsFunc func(context.Context, export.GetIndicatorFilter) ([]C, int, error),
	contractsToProto func([]C) []*T,
	responseBuilder func([]*T, *pb_shared.PageDescriptor) interface{},
	notFoundMessage string,
) (interface{}, error) {
	// Получаем информацию о контексте
	contextInfo, err := GetContextInfoSafely(ctx, operation)
	if err != nil {
		return nil, err
	}

	// Парсим критерии сортировки
	sortCriteria, err := ParseSortCriteria(req.SortCriteria, operation)
	if err != nil {
		return nil, err
	}

	// Строим поисковый текст
	searchText := BuildSearchText(req.SearchText)

	// Создаем фильтр
	filter, err := BuildIndicatorFilter(
		ctx,
		req.Page,
		req.Limit,
		sortCriteria,
		searchText,
		contextInfo.Regions,
		&req.Year,
		indicator,
		&req.FaktTradeMethod,
		operation,
	)
	if err != nil {
		return nil, err
	}

	// Получаем контракты
	contracts, totalCount, err := getContractsFunc(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			operation,
			err,
			"Не удалось получить контракты",
			human_error.Internal,
		)
	}

	// Проверяем наличие результатов
	if (len(contracts) == 0 && totalCount == 0) || totalCount == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			operation,
			nil,
			notFoundMessage,
			human_error.NotFound,
		)
	}

	// Конвертируем в protobuf
	pbContracts := contractsToProto(contracts)

	// Создаем дескриптор страницы
	pageDescriptor := BuildPageDescriptor(totalCount, &filter)

	return responseBuilder(pbContracts, pageDescriptor), nil
}
