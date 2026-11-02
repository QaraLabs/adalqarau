package handlers

import (
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/filters"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

// FilterRequest is what a list request asks of an indicator. Region access and
// public-request limits come from the context, never from these fields.
type FilterRequest struct {
	// Operation names the calling handler in wrapped errors.
	Operation               string
	Pagination              *pbshared.PaginationRequest
	Sort                    *pbshared.SortCriteria
	CommonFilters           *pbshared.CommonFilters
	Indicator               pbshared.SortIndicator
	FilterBINs              []string
	ParticipantCount        int32
	MinimumJointTenderCount int32
	TruCode                 string
	ExactID                 *int64
}

// IndicatorFilter turns a list request into the filter the indicator services
// read: it validates the sort against the allow-list, checks every requested
// year, narrows the regions to the caller's access, and normalizes pagination.
func IndicatorFilter(ctx context.Context, req FilterRequest) (export.GetIndicatorFilter, error) {
	contextInfo, err := GetContextInfoSafely(ctx, req.Operation)
	if err != nil {
		return export.GetIndicatorFilter{}, err
	}

	var sortRequest []*pbshared.SortCriteria
	if req.Sort != nil {
		sortRequest = []*pbshared.SortCriteria{req.Sort}
	}
	sortCriteria, err := ParseSortCriteria(sortRequest, req.Operation)
	if err != nil {
		return export.GetIndicatorFilter{}, err
	}

	commonFilters := req.CommonFilters
	for _, year := range commonFilters.GetYears() {
		if year <= 0 {
			continue
		}
		if _, err = ResolveHistoricalYear(ctx, year); err != nil {
			return export.GetIndicatorFilter{}, err
		}
	}

	regions, err := resolveRequestedRegions(contextInfo.Regions, commonFilters.GetRegions())
	if err != nil {
		return export.GetIndicatorFilter{}, human_error.GetHumanErrorOrWrap(
			req.Operation, err, "Нет доступа к запрошенному региону", human_error.BadRequest,
		)
	}

	pagination, err := filters.NormalizePagination(req.Pagination.GetPage(), req.Pagination.GetLimit())
	if err != nil {
		return export.GetIndicatorFilter{}, human_error.GetHumanErrorOrWrap(
			req.Operation, err, "Неверные параметры запроса", human_error.BadRequest,
		)
	}
	sortQueries, err := filters.IndicatorSortQueries(sortCriteria, req.Indicator)
	if err != nil {
		return export.GetIndicatorFilter{}, human_error.GetHumanErrorOrWrap(
			req.Operation, err, "Неверные параметры запроса", human_error.BadRequest,
		)
	}

	filter := export.GetIndicatorFilter{
		Page:         pagination.Page,
		Limit:        pagination.Limit,
		Offset:       pagination.Offset,
		SortCriteria: sortQueries,
		SearchText:   BuildSearchText(commonFilters.GetSearch()),
		Regions:      regions,
		Years:        append([]int32(nil), commonFilters.GetYears()...),
		Months:       append([]int32(nil), commonFilters.GetMonths()...),
		TradeMethods: append([]string(nil), commonFilters.GetTradeMethods()...),
		TruCode:      req.TruCode,
		ExactID:      req.ExactID,
	}
	if len(req.FilterBINs) > 0 {
		filter.FilterBINs = req.FilterBINs
	}
	if req.ParticipantCount > 0 {
		filter.ParticipantCount = req.ParticipantCount
	}
	if req.MinimumJointTenderCount > 0 {
		filter.MinimumJointTenderCount = req.MinimumJointTenderCount
	}
	return filter, nil
}

// IndicatorLister is what a list handler reads of an indicator.
type IndicatorLister[T any] interface {
	List(context.Context, export.GetIndicatorFilter) ([]T, int, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
}

// IndicatorPage is one answered list request.
type IndicatorPage[T any] struct {
	Items       []T
	Page        *pbshared.PageDescriptor
	LastUpdated *timestamppb.Timestamp
}

// ListIndicator answers a list request: the filter, the rows, the page
// descriptor, and the freshness.
func ListIndicator[T any](
	ctx context.Context,
	indicator IndicatorLister[T],
	req FilterRequest,
) (IndicatorPage[T], error) {
	filter, err := IndicatorFilter(ctx, req)
	if err != nil {
		return IndicatorPage[T]{}, err
	}
	items, total, err := indicator.List(ctx, filter)
	if err != nil {
		return IndicatorPage[T]{}, human_error.GetHumanErrorOrWrap(
			req.Operation, err, "Не удалось получить контракты", human_error.Internal,
		)
	}
	return IndicatorPage[T]{
		Items:       items,
		Page:        BuildPageDescriptor(total, &filter),
		LastUpdated: ResolveLastUpdated(ctx, indicator.GetLastUpdatedAt, req.Operation),
	}, nil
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
