// Package request holds what Connect handlers share when reading a request: the
// caller's context, sort policy, and indicator list filters.
package request

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func GetContextInfoSafely(
	ctx context.Context,
) (*authctx.ContextInfo, error) {
	contextInfo, err := authctx.GetContextInfo(ctx)
	if err != nil {
		if IsPublicRequest(ctx) {
			return PublicContextInfo(), nil
		}
		return nil, apperror.Wrap(err, apperror.ReasonRequestContextFailed, apperror.Internal)
	}
	return contextInfo, nil
}

var (
	almatyLocationOnce sync.Once
	almatyLocation     *time.Location
	almatyLocationErr  error
)

func loadAlmatyLocation() (*time.Location, error) {
	almatyLocationOnce.Do(func() {
		almatyLocation, almatyLocationErr = time.LoadLocation("Asia/Almaty")
	})
	return almatyLocation, almatyLocationErr
}

// ParseInclusiveCalendarDateRange parses YYYY-MM-DD bounds in Kazakhstan time.
// The upper bound is advanced one day so repository predicates can remain exclusive.
func ParseInclusiveCalendarDateRange(fromRaw, throughRaw string) (*time.Time, *time.Time, error) {
	location, err := loadAlmatyLocation()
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
) ([]export.SortCriteria, error) {
	if len(sortCriteria) > 1 {
		return nil, apperror.Wrap(nil, apperror.ReasonSingleSortFieldRequired, apperror.BadRequest)
	}
	if len(sortCriteria) == 1 && sortCriteria[0].GetSortField() != "" && !IsAllowedClientSortField(
		sortCriteria[0].GetSortField(), sortCriteria[0].GetIndicator(),
	) {
		return nil, apperror.Wrap(nil, apperror.ReasonUnsupportedSortField, apperror.BadRequest)
	}

	if len(sortCriteria) == 1 && sortCriteria[0].GetSortField() == "" {
		return nil, apperror.Wrap(errors.New("sort field cannot be empty"), apperror.ReasonInvalidSort, apperror.BadRequest)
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

// PriorityLevel reads a review level of the suspicious contracts: low,
// medium, or high, or empty for every contract.
func PriorityLevel(raw string) (string, error) {
	level := strings.ToLower(strings.TrimSpace(raw))
	switch level {
	case "", "low", "medium", "high":
		return level, nil
	default:
		return "", apperror.BadRequest(fmt.Errorf("unknown priority level %q", level), apperror.ReasonInvalidFilter)
	}
}

// SearchedContractID returns the contract that a search of the suspicious
// contracts names, in its contract field or else in its general one, or nil
// without one. Their list and their export read a search alike.
func SearchedContractID(search *pbshared.SearchFilter) (*int64, error) {
	raw := strings.TrimSpace(search.GetContractId())
	if raw == "" {
		raw = strings.TrimSpace(search.GetId())
	}
	if raw == "" {
		return nil, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, apperror.BadRequest(err, apperror.ReasonInvalidContractID)
	}
	return &id, nil
}

func BuildPageDescriptor(
	totalCount int64,
	filter *export.GetIndicatorFilter,
) *pbshared.PageDescriptor {
	return protomapping.PageDescriptor(filter.Page, filter.Limit, totalCount)
}

func HandleYearsRequestOrEmpty(
	ctx context.Context,
	getYearsFunc func(context.Context) ([]int32, error),
) ([]int32, error) {
	years, err := getYearsFunc(ctx)
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonAvailableYearsFailed, apperror.Internal)
	}
	if years == nil {
		years = []int32{}
	}

	return years, nil
}

func HandleFilterOptionsRequest(
	ctx context.Context,
	getYears func(context.Context) ([]int32, error),
	getTradeMethods func(context.Context) ([]string, error),
) (*pbshared.FilterOptions, error) {
	var (
		years        []int32
		tradeMethods []string
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		years, err = getYears(gctx)
		if err != nil {
			return apperror.Wrap(err, apperror.ReasonAvailableYearsFailed, apperror.Internal)
		}
		return nil
	})
	g.Go(func() error {
		var err error
		tradeMethods, err = getTradeMethods(gctx)
		if err != nil {
			return apperror.Wrap(err, apperror.ReasonTradeMethodsFailed, apperror.Internal)
		}
		return nil
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}
	if years == nil {
		years = []int32{}
	}
	if tradeMethods == nil {
		tradeMethods = []string{}
	}

	options, err := BuildFilterOptions(ctx, years, tradeMethods)
	if err != nil {
		return nil, err
	}
	return options, nil
}

func BuildFilterOptions(
	ctx context.Context,
	years []int32,
	tradeMethods []string,
) (*pbshared.FilterOptions, error) {
	contextInfo, err := GetContextInfoSafely(ctx)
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

func ResolveLastUpdated(
	ctx context.Context,
	logger *slog.Logger,
	fetch func(context.Context) (*time.Time, error),
) *timestamppb.Timestamp {
	updatedAt, err := fetch(ctx)
	if err != nil {
		logger.WarnContext(ctx, "Failed to load last updated timestamp",
			logging.WithError(err))
		return nil
	}
	return protomapping.ToProtoTimestamp(updatedAt)
}
