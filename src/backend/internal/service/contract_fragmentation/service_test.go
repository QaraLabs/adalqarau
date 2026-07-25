package contractfragmentation_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	contractfragmentationrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_fragmentation"
	contractfragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
)

type customerSupplierMock struct {
	getByBINsFunc func(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

func (m *customerSupplierMock) GetCompanyByBIN(
	context.Context,
	string,
) (*company.Company, error) {
	return &company.Company{}, nil
}

func (m *customerSupplierMock) GetCompaniesByBINs(
	ctx context.Context,
	bins []string,
) (map[string]*company.Company, error) {
	if m.getByBINsFunc != nil {
		return m.getByBINsFunc(ctx, bins)
	}
	return map[string]*company.Company{}, nil
}

type configMock struct {
	config serviceconfig.BusinessConfig
	err    error
}

func (m *configMock) GetBusinessConfig(context.Context) (serviceconfig.BusinessConfig, error) {
	return m.config, m.err
}

type fragmentationQueriesMock struct {
	contractfragmentationrepo.Queries
	maxID           int64
	lastIDs         map[string]int64
	processCalls    int
	processParams   db.ProcessContractFragmentationsParams
	upserts         []db.UpsertLastProcessedIDParams
	invalidateCalls int
}

func (m *fragmentationQueriesMock) GetMaxContractID(context.Context) (int64, error) {
	return m.maxID, nil
}

func (m *fragmentationQueriesMock) GetLastProcessedID(_ context.Context, entityType string) (*int64, error) {
	value := m.lastIDs[entityType]
	return &value, nil
}

func (m *fragmentationQueriesMock) ProcessContractFragmentations(
	_ context.Context,
	params db.ProcessContractFragmentationsParams,
) (db.ProcessContractFragmentationsRow, error) {
	m.processCalls++
	m.processParams = params
	return db.ProcessContractFragmentationsRow{}, nil
}

func (m *fragmentationQueriesMock) UpsertLastProcessedID(
	_ context.Context,
	params db.UpsertLastProcessedIDParams,
) error {
	m.upserts = append(m.upserts, params)
	return nil
}

func (m *fragmentationQueriesMock) DeleteIndicatorResponseCacheByIndicator(context.Context, string) error {
	m.invalidateCalls++
	return nil
}

type telegramMock struct{}

func (m *telegramMock) NotifyCloseIndicator(context.Context, common.UpdateRequest) error {
	return nil
}

func TestNewContractFragmentationService(t *testing.T) {
	t.Parallel()

	service := contractfragmentation.NewContractFragmentationService(
		nil,
		&customerSupplierMock{},
		&configMock{},
		&telegramMock{},
		nil,
	)

	assert.NotNil(t, service)
}

func TestService_ProcessContractFragmentationsSkipsCompletedDailyRun(t *testing.T) {
	t.Parallel()

	today, err := strconv.ParseInt(time.Now().UTC().Format("20060102"), 10, 64)
	require.NoError(t, err)
	queries := &fragmentationQueriesMock{maxID: 10, lastIDs: map[string]int64{
		"contract_fragmentation": 10, "contract_fragmentation_full": today,
	}}
	service := contractfragmentation.NewContractFragmentationService(contractfragmentationrepo.NewRepository(queries), nil, nil, nil, nil)

	require.NoError(t, service.ProcessContractFragmentations(t.Context()))
	assert.Zero(t, queries.processCalls)
	assert.Empty(t, queries.upserts)
	assert.Zero(t, queries.invalidateCalls)
}

func TestService_ProcessContractFragmentationsFullRunCommitsBothCheckpoints(t *testing.T) {
	t.Parallel()

	queries := &fragmentationQueriesMock{maxID: 12, lastIDs: map[string]int64{
		"contract_fragmentation": 10, "contract_fragmentation_full": 0,
	}}
	configRepo := &configMock{config: serviceconfig.BusinessConfig{
		ContractFragmentationMonthRange: 0,
		ContractFragmentationMinSum:     25,
		ContractFragmentationMaxSum:     100,
	}}
	service := contractfragmentation.NewContractFragmentationService(contractfragmentationrepo.NewRepository(queries), nil, configRepo, nil, nil)

	require.NoError(t, service.ProcessContractFragmentations(t.Context()))
	assert.Equal(t, 1, queries.processCalls)
	assert.Equal(t, int32(serviceconfig.DefaultContractFragmentationMonthRange), queries.processParams.MonthRange)
	assert.Equal(t, 25.0, queries.processParams.MinSum)
	assert.Equal(t, 100.0, queries.processParams.MaxSum)
	require.Len(t, queries.upserts, 2)
	assert.Equal(t, "contract_fragmentation", queries.upserts[0].EntityType)
	assert.Equal(t, int64(12), *queries.upserts[0].LastProcessedID)
	assert.Equal(t, "contract_fragmentation_full", queries.upserts[1].EntityType)
	assert.Equal(t, 1, queries.invalidateCalls)
}

func TestService_EnrichContractFragmentations_Empty(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	service := contractfragmentation.NewContractFragmentationService(nil, nil, nil, nil, nil)

	result, err := service.EnrichContractFragmentations(ctx, []analysis.ContractFragmentation{})

	require.NoError(t, err)
	assert.Empty(t, result)
}

func TestService_EnrichContractFragmentations_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	items := []analysis.ContractFragmentation{
		{ID: 1, SupplierBIN: "111111111111", CustomerBIN: "222222222222"},
		{ID: 2, SupplierBIN: "333333333333", CustomerBIN: "444444444444"},
	}

	companies := map[string]*company.Company{
		"111111111111": {BIN: "111111111111", NameRu: "Supplier 1"},
		"222222222222": {BIN: "222222222222", NameRu: "Customer 1"},
		"333333333333": {BIN: "333333333333", NameRu: "Supplier 2"},
		"444444444444": {BIN: "444444444444", NameRu: "Customer 2"},
	}

	customerSupplierRepo := &customerSupplierMock{
		getByBINsFunc: func(context.Context, []string) (map[string]*company.Company, error) {
			return companies, nil
		},
	}

	service := contractfragmentation.NewContractFragmentationService(
		nil,
		customerSupplierRepo,
		nil,
		nil,
		nil,
	)

	result, err := service.EnrichContractFragmentations(ctx, items)

	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Supplier 1", result[0].Supplier.NameRu)
	assert.Equal(t, "Customer 1", result[0].Customer.NameRu)
}

func TestService_EnrichContractFragmentations_SupplierError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	items := []analysis.ContractFragmentation{
		{ID: 1, SupplierBIN: "111111111111", CustomerBIN: "222222222222"},
	}

	customerSupplierRepo := &customerSupplierMock{
		getByBINsFunc: func(context.Context, []string) (map[string]*company.Company, error) {
			return nil, errors.New("supplier fetch error")
		},
	}

	service := contractfragmentation.NewContractFragmentationService(
		nil,
		customerSupplierRepo,
		nil,
		nil,
		nil,
	)

	_, err := service.EnrichContractFragmentations(ctx, items)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "supplier fetch error")
}
