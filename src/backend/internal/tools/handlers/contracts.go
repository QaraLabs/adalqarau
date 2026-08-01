package handlers

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

type GetContractsRequest struct {
	Pagination              *pbshared.PaginationRequest
	Sort                    *pbshared.SortCriteria
	CommonFilters           *pbshared.CommonFilters
	Status                  int32
	FilterBINs              []string
	ParticipantCount        int32
	MinimumJointTenderCount int32
	TruCode                 string
}

func ProcessGetContracts[Response any, Proto any, Contract any](
	ctx context.Context,
	operation string,
	req GetContractsRequest,
	indicator pbshared.SortIndicator,
	getContractsFunc func(context.Context, export.GetIndicatorFilter) ([]Contract, int, error),
	contractsToProto func([]Contract) []*Proto,
	responseBuilder func([]*Proto, *pbshared.PageDescriptor) Response,
) (Response, error) {
	const op = "handlers.ProcessGetContracts"

	if operation == "" {
		operation = op
	}

	var zero Response

	contextInfo, err := GetContextInfoSafely(ctx, operation)
	if err != nil {
		return zero, err
	}

	var sortRequest []*pbshared.SortCriteria
	if req.Sort != nil {
		sortRequest = []*pbshared.SortCriteria{req.Sort}
	}
	sortCriteria, err := ParseSortCriteria(sortRequest, operation)
	if err != nil {
		return zero, err
	}

	commonFilters := req.CommonFilters
	searchText := BuildSearchText(commonFilters.GetSearch())
	year := firstInt32(commonFilters.GetYears())
	if year > 0 {
		year, err = ResolveHistoricalYear(ctx, year)
		if err != nil {
			return zero, err
		}
	}
	tradeMethod := firstString(commonFilters.GetTradeMethods())
	resolvedRegions, err := resolveRequestedRegions(contextInfo.Regions, commonFilters.GetRegions())
	if err != nil {
		return zero, human_error.GetHumanErrorOrWrap(
			operation, err, "Нет доступа к запрошенному региону", human_error.BadRequest,
		)
	}
	page, limit := resolvePageAndLimit(req)

	filter, err := BuildIndicatorFilter(
		ctx,
		page,
		limit,
		sortCriteria,
		searchText,
		resolvedRegions,
		&year,
		indicator,
		&tradeMethod,
		req.Status,
		operation,
	)
	if err != nil {
		return zero, err
	}

	applyExtraFilters(&filter, req)
	filter.Years = append([]int32(nil), commonFilters.GetYears()...)
	filter.Months = append([]int32(nil), commonFilters.GetMonths()...)
	filter.TradeMethods = append([]string(nil), commonFilters.GetTradeMethods()...)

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

func firstInt32(values []int32) int32 {
	if len(values) == 0 {
		return 0
	}
	return values[0]
}

func firstString(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func resolveRequestedRegions(
	allowed region.Regions,
	requested []pbshared.Region,
) (region.Regions, error) {
	requestedIDs := make([]int32, 0, len(requested))
	for _, requestedRegion := range requested {
		requestedIDs = append(requestedIDs, int32(requestedRegion))
	}
	resolved, err := allowed.ResolveRequestedInt32s(requestedIDs)
	if err != nil {
		return nil, err
	}
	regions := make(region.Regions, 0, len(resolved))
	for _, resolvedRegion := range resolved {
		regions = append(regions, region.FromInt32(int32(resolvedRegion)))
	}
	if len(requested) == 0 && len(regions) == 0 {
		return allowed, nil
	}
	return regions, nil
}

func resolvePageAndLimit(req GetContractsRequest) (int32, int32) {
	if req.Pagination != nil && (req.Pagination.GetPage() > 0 || req.Pagination.GetLimit() > 0) {
		return req.Pagination.GetPage(), req.Pagination.GetLimit()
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
	if req.MinimumJointTenderCount > 0 {
		filter.MinimumJointTenderCount = req.MinimumJointTenderCount
	}
	if req.TruCode != "" {
		filter.TruCode = req.TruCode
	}
}
