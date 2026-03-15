package handlers

import (
	"context"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"

	"github.com/DACA-Project/daca/src/backend/internal/model/common"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"

	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// ContractUpdateRequest представляет общий запрос обновления контракта.
type ContractUpdateRequest struct {
	ID               int64
	Status           int32
	Reason           *string
	AssignedTo       *string
	ParticipantCount int32 // For FrequentCobidders: 2, 3, or 4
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

	ctxInfo, err := context_info.GetContextInfo(ctx)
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
	assignedToValue := ""
	if req.AssignedTo != nil {
		assignedToValue = *req.AssignedTo
	}
	updateRequest := common.GetUpdateRequest(
		indicator,
		req.ID,
		int(req.Status),
		ctxInfo.Username,
		time.Now(),
		reasonValue,
		assignedToValue,
	)
	updateRequest.ParticipantCount = req.ParticipantCount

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
	// Legacy fields resolved via reflection for backward compatibility.
	Page  int32
	Limit int32
	// New structured pagination (preferred)
	Pagination      *pbshared.PaginationRequest
	SortCriteria    []*pbshared.SortCriteria
	SearchText      *pbshared.SortOptions
	Year            int32
	FaktTradeMethod string
	// Status filter (0=all, 1=IN_REVIEW, 2=IN_PROGRESS, 3=DONE, 4=CANCELLED)
	Status int32
	// FilterBINs for filtering by specific participant BINs (used for FrequentCobidders)
	FilterBINs []string
	// ParticipantCount determines the number of participants (2, 3, or 4) for FrequentCobidders.
	ParticipantCount int32
	// TruCode filters by TRU code prefix (goods/works/services code).
	TruCode string
}

func GetLegacyPage(msg proto.Message) int32 {
	return getInt32Field(msg, "page")
}

func GetLegacyLimit(msg proto.Message) int32 {
	return getInt32Field(msg, "limit")
}

func GetOptionalStringField(msg proto.Message, fieldName protoreflect.Name) *string {
	fieldValue, ok := getField(msg, fieldName)
	if !ok {
		return nil
	}

	value := fieldValue.String()
	return &value
}

func getInt32Field(msg proto.Message, fieldName protoreflect.Name) int32 {
	fieldValue, ok := getField(msg, fieldName)
	if !ok {
		return 0
	}

	return int32(fieldValue.Int())
}

func getField(msg proto.Message, fieldName protoreflect.Name) (protoreflect.Value, bool) {
	if msg == nil {
		return protoreflect.Value{}, false
	}

	message := msg.ProtoReflect()
	field := message.Descriptor().Fields().ByName(fieldName)
	if field == nil || !message.Has(field) {
		return protoreflect.Value{}, false
	}

	return message.Get(field), true
}

// ProcessGetContracts обрабатывает получение контрактов с общей логикой.
func ProcessGetContracts[T any, C any](
	ctx context.Context,
	operation string,
	req GetContractsRequest,
	indicator pbshared.SortIndicator,
	getContractsFunc func(context.Context, export.GetIndicatorFilter) ([]C, int, error),
	contractsToProto func([]C) []*T,
	responseBuilder func([]*T, *pbshared.PageDescriptor) interface{},
	_ string, // notFoundMessage - unused, kept for backward compatibility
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

	// Извлекаем параметры пагинации с поддержкой обратной совместимости
	page := int32(1)
	limit := int32(0)

	// Сначала проверяем новые поля (приоритет)
	if req.Pagination != nil && (req.Pagination.GetPage() > 0 || req.Pagination.GetLimit() > 0) {
		page = req.Pagination.GetPage()
		limit = req.Pagination.GetLimit()
	} else if req.Page > 0 || req.Limit > 0 {
		// Используем legacy поля если новые не заданы
		page = req.Page
		limit = req.Limit
	}

	// Создаем фильтр
	filter, err := BuildIndicatorFilter(
		ctx,
		page,
		limit,
		sortCriteria,
		searchText,
		contextInfo.Regions,
		&req.Year,
		indicator,
		&req.FaktTradeMethod,
		req.Status,
		operation,
	)
	if err != nil {
		return nil, err
	}

	// Apply additional filter options
	if len(req.FilterBINs) > 0 {
		filter.FilterBINs = req.FilterBINs
	}
	if req.ParticipantCount > 0 {
		filter.ParticipantCount = req.ParticipantCount
	}
	if req.TruCode != "" {
		filter.TruCode = req.TruCode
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

	// Конвертируем в protobuf
	pbContracts := contractsToProto(contracts)

	// Создаем дескриптор страницы
	pageDescriptor := BuildPageDescriptor(totalCount, &filter)

	return responseBuilder(pbContracts, pageDescriptor), nil
}
