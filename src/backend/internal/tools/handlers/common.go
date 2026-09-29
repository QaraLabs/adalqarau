package handlers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/filters"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func GetContextInfoSafely(
	ctx context.Context,
	operation string,
) (*context_info.ContextInfo, error) {
	const op = "handlers.GetContextInfoSafely"

	if operation == "" {
		operation = op
	}

	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		if IsPublicRequest(ctx) {
			return PublicContextInfo(), nil
		}
		return nil, human_error.GetHumanErrorOrWrap(
			operation,
			err,
			"Не удалось получить информацию о контексте запроса",
			human_error.Internal,
		)
	}
	return contextInfo, nil
}

// ParseInclusiveCalendarDateRange parses YYYY-MM-DD bounds in Kazakhstan time.
// The upper bound is advanced one day so repository predicates can remain exclusive.
func ParseInclusiveCalendarDateRange(fromRaw, throughRaw string) (*time.Time, *time.Time, error) {
	location, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		return nil, nil, fmt.Errorf("load Asia/Almaty timezone: %w", err)
	}
	var fromDate, throughDate time.Time
	var hasFrom, hasThrough bool
	if fromRaw != "" {
		fromDate, err = time.ParseInLocation(time.DateOnly, fromRaw, location)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid lower bound, expected YYYY-MM-DD: %w", err)
		}
		hasFrom = true
	}
	if throughRaw != "" {
		throughDate, err = time.ParseInLocation(time.DateOnly, throughRaw, location)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid upper bound, expected YYYY-MM-DD: %w", err)
		}
		hasThrough = true
	}
	if hasFrom && hasThrough && fromDate.After(throughDate) {
		return nil, nil, errors.New("lower bound must not be after upper bound")
	}
	var fromPtr, throughPtr *time.Time
	if hasFrom {
		fromPtr = &fromDate
	}
	if hasThrough {
		throughExclusive := throughDate.AddDate(0, 0, 1)
		throughPtr = &throughExclusive
	}
	return fromPtr, throughPtr, nil
}

func ParseSortCriteria(
	sortCriteria []*pbshared.SortCriteria,
	operation string,
) ([]export.SortCriteria, error) {
	const op = "handlers.ParseSortCriteria"

	if operation == "" {
		operation = op
	}
	if len(sortCriteria) > 1 {
		return nil, human_error.GetHumanErrorOrWrap(
			operation,
			nil,
			"Допускается только одно поле сортировки",
			human_error.BadRequest,
		)
	}
	if len(sortCriteria) == 1 && sortCriteria[0].GetSortField() != "" && !filters.IsAllowedClientSortField(
		sortCriteria[0].GetSortField(), sortCriteria[0].GetIndicator(),
	) {
		return nil, human_error.GetHumanErrorOrWrap(
			operation, nil, "Поле сортировки не поддерживается", human_error.BadRequest,
		)
	}

	if len(sortCriteria) == 1 && sortCriteria[0].GetSortField() == "" {
		return nil, human_error.GetHumanErrorOrWrap(
			operation,
			errors.New("sort field cannot be empty"),
			"Неверные параметры сортировки",
			human_error.BadRequest,
		)
	}
	if len(sortCriteria) == 0 {
		return nil, nil
	}
	return []export.SortCriteria{{
		SortField: sortCriteria[0].GetSortField(),
		SortOrder: export.SortOrder(sortCriteria[0].GetSortOrder()),
		Indicator: export.SortIndicator(sortCriteria[0].GetIndicator()),
	}}, nil
}

func BuildSearchText(searchText *pbshared.SearchFilter) export.SortOption {
	result := export.SortOption{}
	if searchText != nil {
		result = export.SortOption{
			Customer:    searchText.GetCustomer(),
			CustomerBIN: searchText.GetCustomerBin(),
			Supplier:    searchText.GetSupplier(),
			SupplierBIN: searchText.GetSupplierBin(),
			ID:          searchText.GetId(),
			ContractID:  searchText.GetContractId(),
			TenderID:    searchText.GetTenderId(),
		}
	}
	return result
}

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
	const op = "handlers.BuildIndicatorFilter"

	if operation == "" {
		operation = op
	}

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

func BuildPageDescriptor(
	totalCount int,
	filter *export.GetIndicatorFilter,
) *pbshared.PageDescriptor {
	totalPages := int(math.Ceil(float64(totalCount) / float64(filter.Limit)))
	return &pbshared.PageDescriptor{
		CurrentPage:  filter.Page,
		TotalPages:   int32(totalPages),
		TotalCount:   int32(totalCount),
		CurrentLimit: filter.Limit,
	}
}

func HandleYearsRequestOrEmpty(
	ctx context.Context,
	operation string,
	getYearsFunc func(context.Context) ([]int32, error),
) ([]int32, error) {
	const op = "handlers.HandleYearsRequestOrEmpty"

	if operation == "" {
		operation = op
	}

	years, err := getYearsFunc(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			operation,
			err,
			"Не удалось получить доступные годы",
			human_error.Internal,
		)
	}
	if years == nil {
		years = []int32{}
	}

	return years, nil
}

func HandleFilterOptionsRequest(
	ctx context.Context,
	operation string,
	getYears func(context.Context) ([]int32, error),
	getTradeMethods func(context.Context) ([]string, error),
) (*pbshared.FilterOptions, error) {

	years, err := getYears(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			operation, err, "Не удалось получить доступные годы", human_error.Internal,
		)
	}
	tradeMethods, err := getTradeMethods(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			operation, err, "Не удалось получить доступные методы закупок", human_error.Internal,
		)
	}
	if years == nil {
		years = []int32{}
	}
	if tradeMethods == nil {
		tradeMethods = []string{}
	}

	options, err := BuildFilterOptions(ctx, operation, years, tradeMethods)
	if err != nil {
		return nil, err
	}
	return options, nil
}

func BuildFilterOptions(
	ctx context.Context,
	operation string,
	years []int32,
	tradeMethods []string,
) (*pbshared.FilterOptions, error) {
	contextInfo, err := GetContextInfoSafely(ctx, operation)
	if err != nil {
		return nil, err
	}
	regions := contextInfo.Regions
	if _, hasAllAccess := regions.AccessFilterInt32s(); hasAllAccess {
		regions = region.AllConcreteRegions()
	}

	pbRegions := make([]pbshared.Region, len(regions))
	for i, item := range regions {
		pbRegions[i] = pbshared.Region(item)
	}

	return &pbshared.FilterOptions{
		Years: years, TradeMethods: tradeMethods, Months: []int32{}, Regions: pbRegions,
	}, nil
}

func ToProtoTimestamp(value *time.Time) *timestamppb.Timestamp {
	if value == nil || value.IsZero() {
		return nil
	}
	return timestamppb.New(*value)
}

func ResolveLastUpdated(
	ctx context.Context,
	fetch func(context.Context) (*time.Time, error),
	operation string,
) *timestamppb.Timestamp {
	const op = "handlers.ResolveLastUpdated"

	if operation == "" {
		operation = op
	}

	updatedAt, err := fetch(ctx)
	if err != nil {
		logger.Warn(ctx, "Failed to load last updated timestamp",
			slog.String("operation", operation),
			logger.WithError(err))
		return nil
	}
	return ToProtoTimestamp(updatedAt)
}
