package handlers //nolint:testpackage // white-box testing requires access to internal functions

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca/src/backend/internal/model/common"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"
	"github.com/DACA-Project/daca/src/backend/internal/model/region"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcessContractUpdate_Success(t *testing.T) {
	t.Parallel()

	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1, 2},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	reason := "test reason"
	req := ContractUpdateRequest{
		ID:     123,
		Status: 2,
		Reason: &reason,
	}

	updateFunc := func(_ context.Context, _ common.UpdateRequest) error {
		return nil
	}

	responseBuilder := func() string {
		return "success"
	}

	result, err := ProcessContractUpdate(
		ctx,
		"test-operation",
		req,
		export.IndicatorDumpingContracts,
		updateFunc,
		responseBuilder,
		"Update failed",
	)

	require.NoError(t, err)
	assert.Equal(t, "success", result)
}

func TestProcessContractUpdate_NilReason(t *testing.T) {
	t.Parallel()

	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	req := ContractUpdateRequest{
		ID:     123,
		Status: 2,
		Reason: nil,
	}

	updateFunc := func(_ context.Context, _ common.UpdateRequest) error {
		return nil
	}

	responseBuilder := func() string {
		return "success"
	}

	result, err := ProcessContractUpdate(
		ctx,
		"test-operation",
		req,
		export.IndicatorDumpingContracts,
		updateFunc,
		responseBuilder,
		"Update failed",
	)

	require.NoError(t, err)
	assert.Equal(t, "success", result)
}

func TestProcessContractUpdate_MissingContextInfo(t *testing.T) {
	t.Parallel()

	ctx := t.Context() // No context info set

	req := ContractUpdateRequest{
		ID:     123,
		Status: 2,
	}

	updateFunc := func(_ context.Context, _ common.UpdateRequest) error {
		return nil
	}

	responseBuilder := func() string {
		return "success"
	}

	result, err := ProcessContractUpdate(
		ctx,
		"test-operation",
		req,
		export.IndicatorDumpingContracts,
		updateFunc,
		responseBuilder,
		"Update failed",
	)

	require.Error(t, err)
	assert.Equal(t, "", result)
}

func TestProcessContractUpdate_UpdateError(t *testing.T) {
	t.Parallel()

	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	req := ContractUpdateRequest{
		ID:     123,
		Status: 2,
	}

	expectedErr := errors.New("database error")
	updateFunc := func(_ context.Context, _ common.UpdateRequest) error {
		return expectedErr
	}

	responseBuilder := func() string {
		return "success"
	}

	result, err := ProcessContractUpdate(
		ctx,
		"test-operation",
		req,
		export.IndicatorDumpingContracts,
		updateFunc,
		responseBuilder,
		"Update failed",
	)

	require.Error(t, err)
	assert.Equal(t, "", result)
}

type testContract struct {
	ID   int64
	Name string
}

type testContractProto struct {
	ID   int64
	Name string
}

type testGetResponse struct {
	Contracts []*testContractProto
	Page      *pbshared.PageDescriptor
}

func TestProcessGetContracts_Success(t *testing.T) {
	t.Parallel()

	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1, 2},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	req := GetContractsRequest{
		Page:       1,
		Limit:      10,
		Year:       2023,
		Pagination: nil,
	}

	getContractsFunc := func(_ context.Context, _ export.GetIndicatorFilter) ([]testContract, int, error) {
		return []testContract{
			{ID: 1, Name: "Contract 1"},
			{ID: 2, Name: "Contract 2"},
		}, 2, nil
	}

	contractsToProto := func(contracts []testContract) []*testContractProto {
		result := make([]*testContractProto, len(contracts))
		for i, c := range contracts {
			result[i] = &testContractProto{ID: c.ID, Name: c.Name}
		}
		return result
	}

	responseBuilder := func(contracts []*testContractProto, page *pbshared.PageDescriptor) interface{} {
		return &testGetResponse{Contracts: contracts, Page: page}
	}

	result, err := ProcessGetContracts(
		ctx,
		"test-operation",
		req,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		getContractsFunc,
		contractsToProto,
		responseBuilder,
		"Contracts not found",
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	resp, ok := result.(*testGetResponse)
	require.True(t, ok)
	assert.Len(t, resp.Contracts, 2)
}

func TestProcessGetContracts_WithPagination(t *testing.T) {
	t.Parallel()

	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	req := GetContractsRequest{
		Pagination: &pbshared.PaginationRequest{
			Page:  2,
			Limit: 5,
		},
		Year: 2023,
	}

	getContractsFunc := func(_ context.Context, _ export.GetIndicatorFilter) ([]testContract, int, error) {
		return []testContract{{ID: 1, Name: "Contract 1"}}, 10, nil
	}

	contractsToProto := func(contracts []testContract) []*testContractProto {
		result := make([]*testContractProto, len(contracts))
		for i, c := range contracts {
			result[i] = &testContractProto{ID: c.ID, Name: c.Name}
		}
		return result
	}

	responseBuilder := func(contracts []*testContractProto, page *pbshared.PageDescriptor) interface{} {
		return &testGetResponse{Contracts: contracts, Page: page}
	}

	result, err := ProcessGetContracts(
		ctx,
		"test-operation",
		req,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		getContractsFunc,
		contractsToProto,
		responseBuilder,
		"Contracts not found",
	)

	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestProcessGetContracts_MissingContextInfo(t *testing.T) {
	t.Parallel()

	ctx := t.Context() // No context info

	req := GetContractsRequest{
		Page:  1,
		Limit: 10,
	}

	getContractsFunc := func(_ context.Context, _ export.GetIndicatorFilter) ([]testContract, int, error) {
		return nil, 0, nil
	}

	contractsToProto := func(_ []testContract) []*testContractProto {
		return nil
	}

	responseBuilder := func(_ []*testContractProto, _ *pbshared.PageDescriptor) interface{} {
		return nil
	}

	result, err := ProcessGetContracts(
		ctx,
		"test-operation",
		req,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		getContractsFunc,
		contractsToProto,
		responseBuilder,
		"Contracts not found",
	)

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestProcessGetContracts_GetContractsError(t *testing.T) {
	t.Parallel()

	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	req := GetContractsRequest{
		Page:  1,
		Limit: 10,
	}

	expectedErr := errors.New("database error")
	getContractsFunc := func(_ context.Context, _ export.GetIndicatorFilter) ([]testContract, int, error) {
		return nil, 0, expectedErr
	}

	contractsToProto := func(_ []testContract) []*testContractProto {
		return nil
	}

	responseBuilder := func(_ []*testContractProto, _ *pbshared.PageDescriptor) interface{} {
		return nil
	}

	result, err := ProcessGetContracts(
		ctx,
		"test-operation",
		req,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		getContractsFunc,
		contractsToProto,
		responseBuilder,
		"Contracts not found",
	)

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestProcessGetContracts_EmptyResult(t *testing.T) {
	t.Parallel()

	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	req := GetContractsRequest{
		Page:  1,
		Limit: 10,
	}

	getContractsFunc := func(_ context.Context, _ export.GetIndicatorFilter) ([]testContract, int, error) {
		return []testContract{}, 0, nil
	}

	contractsToProto := func(_ []testContract) []*testContractProto {
		return []*testContractProto{}
	}

	type testResponse struct {
		Contracts []*testContractProto
		Page      *pbshared.PageDescriptor
	}

	responseBuilder := func(contracts []*testContractProto, page *pbshared.PageDescriptor) interface{} {
		return &testResponse{Contracts: contracts, Page: page}
	}

	result, err := ProcessGetContracts(
		ctx,
		"test-operation",
		req,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		getContractsFunc,
		contractsToProto,
		responseBuilder,
		"Contracts not found",
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	response := result.(*testResponse)
	assert.Empty(t, response.Contracts)
	assert.Equal(t, int32(0), response.Page.GetTotalCount())
}

func TestProcessGetContracts_InvalidSortCriteria(t *testing.T) {
	t.Parallel()

	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	req := GetContractsRequest{
		Page:  1,
		Limit: 10,
		SortCriteria: []*pbshared.SortCriteria{
			{SortField: "", SortOrder: pbshared.SortOrder_SORT_ORDER_ASC}, // Empty field
		},
	}

	getContractsFunc := func(_ context.Context, _ export.GetIndicatorFilter) ([]testContract, int, error) {
		return nil, 0, nil
	}

	contractsToProto := func(_ []testContract) []*testContractProto {
		return nil
	}

	responseBuilder := func(_ []*testContractProto, _ *pbshared.PageDescriptor) interface{} {
		return nil
	}

	result, err := ProcessGetContracts(
		ctx,
		"test-operation",
		req,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		getContractsFunc,
		contractsToProto,
		responseBuilder,
		"Contracts not found",
	)

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestProcessGetContracts_WithSearchText(t *testing.T) {
	t.Parallel()

	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	req := GetContractsRequest{
		Page:  1,
		Limit: 10,
		SearchText: &pbshared.SortOptions{
			Customer: "Test Customer",
			Supplier: "Test Supplier",
		},
		Year: 2023,
	}

	getContractsFunc := func(_ context.Context, _ export.GetIndicatorFilter) ([]testContract, int, error) {
		return []testContract{{ID: 1, Name: "Contract 1"}}, 1, nil
	}

	contractsToProto := func(contracts []testContract) []*testContractProto {
		result := make([]*testContractProto, len(contracts))
		for i, c := range contracts {
			result[i] = &testContractProto{ID: c.ID, Name: c.Name}
		}
		return result
	}

	responseBuilder := func(contracts []*testContractProto, page *pbshared.PageDescriptor) interface{} {
		return &testGetResponse{Contracts: contracts, Page: page}
	}

	result, err := ProcessGetContracts(
		ctx,
		"test-operation",
		req,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		getContractsFunc,
		contractsToProto,
		responseBuilder,
		"Contracts not found",
	)

	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestProcessGetContracts_ZeroTotalCount(t *testing.T) {
	t.Parallel()

	ctxInfo := context_info.ContextInfo{
		Username: "testuser",
		Regions:  region.Regions{1},
	}
	ctx := context_info.SetContextInfo(t.Context(), ctxInfo)

	req := GetContractsRequest{
		Page:  1,
		Limit: 10,
	}

	// Return contracts but with total count 0 - edge case that should still return data
	getContractsFunc := func(_ context.Context, _ export.GetIndicatorFilter) ([]testContract, int, error) {
		return []testContract{{ID: 1, Name: "Contract 1"}}, 0, nil
	}

	contractsToProto := func(contracts []testContract) []*testContractProto {
		result := make([]*testContractProto, len(contracts))
		for i, c := range contracts {
			result[i] = &testContractProto{ID: c.ID, Name: c.Name}
		}
		return result
	}

	type testResponse struct {
		Contracts []*testContractProto
		Page      *pbshared.PageDescriptor
	}

	responseBuilder := func(contracts []*testContractProto, page *pbshared.PageDescriptor) interface{} {
		return &testResponse{Contracts: contracts, Page: page}
	}

	result, err := ProcessGetContracts(
		ctx,
		"test-operation",
		req,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		getContractsFunc,
		contractsToProto,
		responseBuilder,
		"Contracts not found",
	)

	require.NoError(t, err)
	require.NotNil(t, result)
	response := result.(*testResponse)
	assert.Len(t, response.Contracts, 1)
	assert.Equal(t, int32(0), response.Page.GetTotalCount())
}

func TestContractUpdateRequest_Fields(t *testing.T) {
	t.Parallel()

	reason := "test reason"
	req := ContractUpdateRequest{
		ID:     123,
		Status: 2,
		Reason: &reason,
	}

	assert.Equal(t, int64(123), req.ID)
	assert.Equal(t, int32(2), req.Status)
	assert.Equal(t, "test reason", *req.Reason)
}

func TestGetContractsRequest_Fields(t *testing.T) {
	t.Parallel()

	req := GetContractsRequest{
		Page:            1,
		Limit:           10,
		Year:            2023,
		FaktTradeMethod: "method1",
		Pagination: &pbshared.PaginationRequest{
			Page:  2,
			Limit: 20,
		},
		SortCriteria: []*pbshared.SortCriteria{
			{SortField: "name", SortOrder: pbshared.SortOrder_SORT_ORDER_ASC},
		},
		SearchText: &pbshared.SortOptions{
			Customer: "Test",
		},
	}

	assert.Equal(t, int32(1), req.Page)
	assert.Equal(t, int32(10), req.Limit)
	assert.Equal(t, int32(2023), req.Year)
	assert.Equal(t, "method1", req.FaktTradeMethod)
	assert.NotNil(t, req.Pagination)
	assert.Equal(t, int32(2), req.Pagination.GetPage())
	assert.NotNil(t, req.SortCriteria)
	assert.NotNil(t, req.SearchText)
}
