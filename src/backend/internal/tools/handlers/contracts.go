package handlers

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type ContractUpdateRequest struct {
	ID               int64
	Status           int32
	Reason           *string
	AssignedTo       *string
	ParticipantCount int32
}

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

type GetContractsRequest struct {
	Page             int32
	Limit            int32
	Pagination       *pbshared.PaginationRequest
	SortCriteria     []*pbshared.SortCriteria
	SearchText       *pbshared.SortOptions
	Year             int32
	FaktTradeMethod  string
	Status           int32
	FilterBINs       []string
	ParticipantCount int32
	TruCode          string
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

func ProcessGetContracts[Response any, Proto any, Contract any](
	ctx context.Context,
	operation string,
	req GetContractsRequest,
	indicator pbshared.SortIndicator,
	getContractsFunc func(context.Context, export.GetIndicatorFilter) ([]Contract, int, error),
	contractsToProto func([]Contract) []*Proto,
	responseBuilder func([]*Proto, *pbshared.PageDescriptor) Response,
	_ string,
) (Response, error) {
	var zero Response

	contextInfo, err := GetContextInfoSafely(ctx, operation)
	if err != nil {
		return zero, err
	}

	resolvedYear, err := ResolveHistoricalYear(ctx, req.Year)
	if err != nil {
		return zero, err
	}
	req.Year = resolvedYear

	sortCriteria, err := ParseSortCriteria(req.SortCriteria, operation)
	if err != nil {
		return zero, err
	}

	searchText := BuildSearchText(req.SearchText)
	page, limit := resolvePageAndLimit(req)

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
		return zero, err
	}

	applyExtraFilters(&filter, req)

	contracts, totalCount, err := getContractsFunc(ctx, filter)
	if err != nil {
		return zero, human_error.GetHumanErrorOrWrap(
			operation,
			err,
			"Не удалось получить контракты",
			human_error.Internal,
		)
	}

	pbContracts := contractsToProto(contracts)
	pageDescriptor := BuildPageDescriptor(totalCount, &filter)

	return responseBuilder(pbContracts, pageDescriptor), nil
}

func resolvePageAndLimit(req GetContractsRequest) (int32, int32) {
	if req.Pagination != nil && (req.Pagination.GetPage() > 0 || req.Pagination.GetLimit() > 0) {
		return req.Pagination.GetPage(), req.Pagination.GetLimit()
	}

	if req.Page > 0 || req.Limit > 0 {
		return req.Page, req.Limit
	}

	return 1, 0
}

func applyExtraFilters(filter *export.GetIndicatorFilter, req GetContractsRequest) {
	if len(req.FilterBINs) > 0 {
		filter.FilterBINs = req.FilterBINs
	}
	if req.ParticipantCount > 0 {
		filter.ParticipantCount = req.ParticipantCount
	}
	if req.TruCode != "" {
		filter.TruCode = req.TruCode
	}
}
