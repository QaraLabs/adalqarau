package handlers

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetContextInfoSafely_Success(t *testing.T) {
	// Create context with context info
	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1, 2, 3},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	result, err := GetContextInfoSafely(ctx, "test-operation")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "testuser", result.Username)
	assert.Equal(t, region.Regions{1, 2, 3}, result.Regions)
}

func TestGetContextInfoSafely_MissingContextInfo(t *testing.T) {
	ctx := t.Context()

	result, err := GetContextInfoSafely(ctx, "test-operation")

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestParseSortCriteria_Success(t *testing.T) {
	sortCriteria := []*pbshared.SortCriteria{
		{
			SortField: "customer_name",
			SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
		},
		{
			SortField: "created_at",
			SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
		},
	}

	result, err := ParseSortCriteria(sortCriteria, "test-operation")

	require.NoError(t, err)
	require.Len(t, result, 2)
	assert.Equal(t, "customer_name", result[0].SortField)
	assert.Equal(t, pbshared.SortOrder_SORT_ORDER_ASC, result[0].SortOrder)
	assert.Equal(t, "created_at", result[1].SortField)
	assert.Equal(t, pbshared.SortOrder_SORT_ORDER_DESC, result[1].SortOrder)
}

func TestParseSortCriteria_Empty(t *testing.T) {
	result, err := ParseSortCriteria(nil, "test-operation")

	require.NoError(t, err)
	assert.Empty(t, result)
}

func TestParseSortCriteria_EmptyField(t *testing.T) {
	sortCriteria := []*pbshared.SortCriteria{
		{
			SortField: "", // Empty field
			SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
		},
	}

	result, err := ParseSortCriteria(sortCriteria, "test-operation")

	// The FromProto method should return error for empty sort field
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "sort field cannot be empty")
}

func TestBuildSearchText_WithData(t *testing.T) {
	searchOptions := &pbshared.SortOptions{
		Customer: "Test Customer",
		Supplier: "Test Supplier",
		Id:       "12345",
	}

	result := BuildSearchText(searchOptions)

	assert.Equal(t, "Test Customer", result.Customer)
	assert.Equal(t, "Test Supplier", result.Supplier)
	assert.Equal(t, "12345", result.ID)
}

func TestBuildSearchText_Nil(t *testing.T) {
	result := BuildSearchText(nil)

	assert.Equal(t, "", result.Customer)
	assert.Equal(t, "", result.Supplier)
	assert.Equal(t, "", result.ID)
}

func TestBuildSearchText_EmptyStrings(t *testing.T) {
	searchOptions := &pbshared.SortOptions{
		Customer: "",
		Supplier: "",
		Id:       "",
	}

	result := BuildSearchText(searchOptions)

	assert.Equal(t, "", result.Customer)
	assert.Equal(t, "", result.Supplier)
	assert.Equal(t, "", result.ID)
}

func TestBuildIndicatorFilter_Success(t *testing.T) {
	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1, 2},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	sortCriteria := []export.SortCriteria{
		{SortField: "customer_name", SortOrder: pbshared.SortOrder_SORT_ORDER_ASC},
	}
	searchText := export.SortOption{
		Customer: "Test",
	}
	year := int32(2023)
	faktTradeMethod := "method1"

	filter, err := BuildIndicatorFilter(
		ctx,
		1,
		10,
		sortCriteria,
		searchText,
		region.Regions{1, 2},
		&year,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		&faktTradeMethod,
		0,
		"test-operation",
	)

	require.NoError(t, err)
	assert.Equal(t, int32(1), filter.Page)
	assert.Equal(t, int32(10), filter.Limit)
}

func TestBuildIndicatorFilter_WithNilYear(t *testing.T) {
	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	sortCriteria := []export.SortCriteria{}
	searchText := export.SortOption{}

	filter, err := BuildIndicatorFilter(
		ctx,
		1,
		10,
		sortCriteria,
		searchText,
		region.Regions{1},
		nil,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		nil,
		0,
		"test-operation",
	)

	require.NoError(t, err)
	assert.Equal(t, int32(1), filter.Page)
	assert.Equal(t, int32(10), filter.Limit)
}

func TestBuildPageDescriptor(t *testing.T) {
	filter := &export.GetIndicatorFilter{
		Page:  2,
		Limit: 10,
	}
	totalCount := 45

	result := BuildPageDescriptor(totalCount, filter)

	assert.NotNil(t, result)
	assert.Equal(t, int32(2), result.GetCurrentPage())
	assert.Equal(t, int32(5), result.GetTotalPages()) // 45 / 10 = 5 pages
	assert.Equal(t, int32(45), result.GetTotalCount())
	assert.Equal(t, int32(10), result.GetCurrentLimit())
}

func TestBuildPageDescriptor_ZeroCount(t *testing.T) {
	filter := &export.GetIndicatorFilter{
		Page:  1,
		Limit: 10,
	}
	totalCount := 0

	result := BuildPageDescriptor(totalCount, filter)

	assert.NotNil(t, result)
	assert.Equal(t, int32(1), result.GetCurrentPage())
	assert.Equal(t, int32(0), result.GetTotalPages())
	assert.Equal(t, int32(0), result.GetTotalCount())
}

func TestBuildPageDescriptor_ExactMultiple(t *testing.T) {
	filter := &export.GetIndicatorFilter{
		Page:  1,
		Limit: 10,
	}
	totalCount := 30

	result := BuildPageDescriptor(totalCount, filter)

	assert.NotNil(t, result)
	assert.Equal(t, int32(3), result.GetTotalPages()) // 30 / 10 = 3 pages
	assert.Equal(t, int32(30), result.GetTotalCount())
}

func TestHandleYearsRequest_Success(t *testing.T) {
	ctx := t.Context()
	expectedYears := []int32{2020, 2021, 2022, 2023}

	getYearsFunc := func(_ context.Context) ([]int32, error) {
		return expectedYears, nil
	}

	responseBuilder := func(years []int32) []int32 {
		return years
	}

	result, err := HandleYearsRequest(
		ctx,
		"test-operation",
		getYearsFunc,
		responseBuilder,
		"Годы не найдены",
	)

	require.NoError(t, err)
	assert.Equal(t, expectedYears, result)
}

func TestHandleYearsRequest_Error(t *testing.T) {
	ctx := t.Context()
	expectedErr := errors.New("database error")

	getYearsFunc := func(_ context.Context) ([]int32, error) {
		return nil, expectedErr
	}

	responseBuilder := func(years []int32) []int32 {
		return years
	}

	result, err := HandleYearsRequest(
		ctx,
		"test-operation",
		getYearsFunc,
		responseBuilder,
		"Годы не найдены",
	)

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestHandleYearsRequest_EmptyResult(t *testing.T) {
	ctx := t.Context()

	getYearsFunc := func(_ context.Context) ([]int32, error) {
		return []int32{}, nil
	}

	responseBuilder := func(years []int32) []int32 {
		return years
	}

	result, err := HandleYearsRequest(
		ctx,
		"test-operation",
		getYearsFunc,
		responseBuilder,
		"Годы не найдены",
	)

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestHandleYearsRequest_EmptyResultAllowed(t *testing.T) {
	ctx := t.Context()

	getYearsFunc := func(_ context.Context) ([]int32, error) {
		return []int32{}, nil
	}

	responseBuilder := func(years []int32) []int32 {
		return years
	}

	result, err := HandleYearsRequestOrEmpty(
		ctx,
		"test-operation",
		getYearsFunc,
		responseBuilder,
		"Годы не найдены",
	)

	require.NoError(t, err)
	assert.Equal(t, []int32{}, result)
}

func TestHandleFaktTradeMethodsRequest_Success(t *testing.T) {
	ctx := t.Context()
	expectedMethods := []string{"method1", "method2", "method3"}

	getMethodsFunc := func(_ context.Context) ([]string, error) {
		return expectedMethods, nil
	}

	responseBuilder := func(methods []string) []string {
		return methods
	}

	result, err := HandleFaktTradeMethodsRequest(
		ctx,
		"test-operation",
		getMethodsFunc,
		responseBuilder,
		"Методы не найдены",
	)

	require.NoError(t, err)
	assert.Equal(t, expectedMethods, result)
}

func TestHandleFaktTradeMethodsRequest_Error(t *testing.T) {
	ctx := t.Context()
	expectedErr := errors.New("database error")

	getMethodsFunc := func(_ context.Context) ([]string, error) {
		return nil, expectedErr
	}

	responseBuilder := func(methods []string) []string {
		return methods
	}

	result, err := HandleFaktTradeMethodsRequest(
		ctx,
		"test-operation",
		getMethodsFunc,
		responseBuilder,
		"Методы не найдены",
	)

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestHandleFaktTradeMethodsRequest_EmptyResult(t *testing.T) {
	ctx := t.Context()

	getMethodsFunc := func(_ context.Context) ([]string, error) {
		return []string{}, nil
	}

	responseBuilder := func(methods []string) []string {
		return methods
	}

	result, err := HandleFaktTradeMethodsRequest(
		ctx,
		"test-operation",
		getMethodsFunc,
		responseBuilder,
		"Методы не найдены",
	)

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestHandleFaktTradeMethodsRequest_EmptyResultAllowed(t *testing.T) {
	ctx := t.Context()

	getMethodsFunc := func(_ context.Context) ([]string, error) {
		return []string{}, nil
	}

	responseBuilder := func(methods []string) []string {
		return methods
	}

	result, err := HandleFaktTradeMethodsRequestOrEmpty(
		ctx,
		"test-operation",
		getMethodsFunc,
		responseBuilder,
		"Методы не найдены",
	)

	require.NoError(t, err)
	assert.Equal(t, []string{}, result)
}
