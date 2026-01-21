package joint_bidders_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/model/serviceconfig"
	frequent_cobidders "github.com/DACA-Project/daca-api/internal/service/joint_bidders"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockRepository mocks the frequent cobidders repository.
type MockRepository struct {
	getFrequentCobidders      func(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.FrequentCobidder, error)
	getTotalCount             func(ctx context.Context, filter export.GetIndicatorFilter) (int64, error)
	getAvailableYears         func(ctx context.Context) ([]int32, error)
	updateFrequentCobidder    func(ctx context.Context, updateRequest common.UpdateRequest) error
	processFrequentCobidders  func(ctx context.Context, threshold float64) error
	processFrequentCobidders3 func(ctx context.Context, threshold float64) error
	processFrequentCobidders4 func(ctx context.Context, threshold float64) error
}

func (m *MockRepository) GetFrequentCobidders(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, error) {
	if m.getFrequentCobidders != nil {
		return m.getFrequentCobidders(ctx, filter)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) GetTotalCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	if m.getTotalCount != nil {
		return m.getTotalCount(ctx, filter)
	}
	return 0, errors.New("not implemented")
}

func (m *MockRepository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	if m.getAvailableYears != nil {
		return m.getAvailableYears(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *MockRepository) UpdateFrequentCobidder(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	if m.updateFrequentCobidder != nil {
		return m.updateFrequentCobidder(ctx, updateRequest)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) ProcessFrequentCobidders(
	ctx context.Context,
	threshold float64,
) error {
	if m.processFrequentCobidders != nil {
		return m.processFrequentCobidders(ctx, threshold)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) ProcessFrequentCobidders3(
	ctx context.Context,
	threshold float64,
) error {
	if m.processFrequentCobidders3 != nil {
		return m.processFrequentCobidders3(ctx, threshold)
	}
	return errors.New("not implemented")
}

func (m *MockRepository) ProcessFrequentCobidders4(
	ctx context.Context,
	threshold float64,
) error {
	if m.processFrequentCobidders4 != nil {
		return m.processFrequentCobidders4(ctx, threshold)
	}
	return errors.New("not implemented")
}

// MockCompanyRepository mocks the company repository.
type MockCompanyRepository struct {
	getCompaniesByBINs func(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

func (m *MockCompanyRepository) GetCompaniesByBINs(
	ctx context.Context,
	bins []string,
) (map[string]*company.Company, error) {
	if m.getCompaniesByBINs != nil {
		return m.getCompaniesByBINs(ctx, bins)
	}
	return nil, errors.New("not implemented")
}

// MockTelegramService mocks the telegram service.
type MockTelegramService struct {
	notifyCloseIndicator func(ctx context.Context, updateReq common.UpdateRequest) error
}

func (m *MockTelegramService) NotifyCloseIndicator(
	ctx context.Context,
	updateReq common.UpdateRequest,
) error {
	if m.notifyCloseIndicator != nil {
		return m.notifyCloseIndicator(ctx, updateReq)
	}
	return nil
}

// MockConfigRepository mocks the config repository.
type MockConfigRepository struct {
	getBusinessConfig func(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

func (m *MockConfigRepository) GetBusinessConfig(
	ctx context.Context,
) (serviceconfig.BusinessConfig, error) {
	if m.getBusinessConfig != nil {
		return m.getBusinessConfig(ctx)
	}
	return serviceconfig.DefaultBusinessConfig(), nil
}

func TestNewService(t *testing.T) {
	t.Parallel()

	repo := &MockRepository{}
	companyRepo := &MockCompanyRepository{}
	configRepo := &MockConfigRepository{}
	telegramService := &MockTelegramService{}

	service := frequent_cobidders.NewService(
		repo,
		companyRepo,
		configRepo,
		telegramService,
		nil,
	)

	assert.NotNil(t, service)
}

func TestService_GetFrequentCobidders_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	filter := export.GetIndicatorFilter{
		Page:  1,
		Limit: 10,
	}

	cobidders := []analysis.FrequentCobidder{
		{
			ID:              1,
			ParticipantBIN1: "123456789012",
			ParticipantBIN2: "987654321098",
		},
		{
			ID:              2,
			ParticipantBIN1: "111111111111",
			ParticipantBIN2: "222222222222",
		},
	}

	companies := map[string]*company.Company{
		"123456789012": {BIN: "123456789012", NameRu: "Company 1"},
		"987654321098": {BIN: "987654321098", NameRu: "Company 2"},
		"111111111111": {BIN: "111111111111", NameRu: "Company 3"},
		"222222222222": {BIN: "222222222222", NameRu: "Company 4"},
	}

	repo := &MockRepository{
		getFrequentCobidders: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.FrequentCobidder, error) {
			return cobidders, nil
		},
		getTotalCount: func(_ context.Context, _ export.GetIndicatorFilter) (int64, error) {
			return 2, nil
		},
	}

	companyRepo := &MockCompanyRepository{
		getCompaniesByBINs: func(_ context.Context, bins []string) (map[string]*company.Company, error) {
			result := make(map[string]*company.Company)
			for _, bin := range bins {
				if c, exists := companies[bin]; exists {
					result[bin] = c
				}
			}
			return result, nil
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		companyRepo,
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, count, err := service.GetFrequentCobidders(ctx, filter)

	require.NoError(t, err)
	assert.Equal(t, 2, count)
	assert.Len(t, result, 2)

	// Check enrichment
	assert.Equal(t, "Company 1", result[0].Participant1.NameRu)
	assert.Equal(t, "Company 2", result[0].Participant2.NameRu)
	assert.Equal(t, "Company 3", result[1].Participant1.NameRu)
	assert.Equal(t, "Company 4", result[1].Participant2.NameRu)
}

func TestService_GetFrequentCobidders_RepositoryError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	filter := export.GetIndicatorFilter{}

	repo := &MockRepository{
		getFrequentCobidders: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.FrequentCobidder, error) {
			return nil, errors.New("repository error")
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, count, err := service.GetFrequentCobidders(ctx, filter)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, 0, count)
	assert.Contains(t, err.Error(), "repository error")
}

func TestService_GetFrequentCobidders_EnrichmentError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	filter := export.GetIndicatorFilter{}

	cobidders := []analysis.FrequentCobidder{
		{
			ID:              1,
			ParticipantBIN1: "123456789012",
			ParticipantBIN2: "987654321098",
		},
	}

	repo := &MockRepository{
		getFrequentCobidders: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.FrequentCobidder, error) {
			return cobidders, nil
		},
	}

	companyRepo := &MockCompanyRepository{
		getCompaniesByBINs: func(_ context.Context, _ []string) (map[string]*company.Company, error) {
			return nil, errors.New("enrichment error")
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		companyRepo,
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, count, err := service.GetFrequentCobidders(ctx, filter)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, 0, count)
	assert.Contains(t, err.Error(), "enrichment error")
}

func TestService_GetFrequentCobidders_CountError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	filter := export.GetIndicatorFilter{}

	cobidders := []analysis.FrequentCobidder{
		{
			ID:              1,
			ParticipantBIN1: "123456789012",
			ParticipantBIN2: "987654321098",
		},
	}

	repo := &MockRepository{
		getFrequentCobidders: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.FrequentCobidder, error) {
			return cobidders, nil
		},
		getTotalCount: func(_ context.Context, _ export.GetIndicatorFilter) (int64, error) {
			return 0, errors.New("count error")
		},
	}

	companyRepo := &MockCompanyRepository{
		getCompaniesByBINs: func(_ context.Context, _ []string) (map[string]*company.Company, error) {
			return map[string]*company.Company{}, nil
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		companyRepo,
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, count, err := service.GetFrequentCobidders(ctx, filter)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, 0, count)
	assert.Contains(t, err.Error(), "count error")
}

func TestService_GetFrequentCobidders_EmptyBINs(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	filter := export.GetIndicatorFilter{}

	cobidders := []analysis.FrequentCobidder{
		{
			ID:              1,
			ParticipantBIN1: "",
			ParticipantBIN2: "",
		},
	}

	repo := &MockRepository{
		getFrequentCobidders: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.FrequentCobidder, error) {
			return cobidders, nil
		},
		getTotalCount: func(_ context.Context, _ export.GetIndicatorFilter) (int64, error) {
			return 1, nil
		},
	}

	// Company repo should not be called when BINs are empty
	companyRepo := &MockCompanyRepository{}

	service := frequent_cobidders.NewService(
		repo,
		companyRepo,
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, count, err := service.GetFrequentCobidders(ctx, filter)

	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, 1, count)
}

func TestService_GetFrequentCobidders_EmptyResult(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	filter := export.GetIndicatorFilter{}

	repo := &MockRepository{
		getFrequentCobidders: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.FrequentCobidder, error) {
			return []analysis.FrequentCobidder{}, nil
		},
		getTotalCount: func(_ context.Context, _ export.GetIndicatorFilter) (int64, error) {
			return 0, nil
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, count, err := service.GetFrequentCobidders(ctx, filter)

	require.NoError(t, err)
	assert.Empty(t, result)
	assert.Equal(t, 0, count)
}

func TestService_GetFrequentCobidders_MissingCompany(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	filter := export.GetIndicatorFilter{}

	cobidders := []analysis.FrequentCobidder{
		{
			ID:              1,
			ParticipantBIN1: "123456789012",
			ParticipantBIN2: "987654321098",
		},
	}

	repo := &MockRepository{
		getFrequentCobidders: func(_ context.Context, _ export.GetIndicatorFilter) ([]analysis.FrequentCobidder, error) {
			return cobidders, nil
		},
		getTotalCount: func(_ context.Context, _ export.GetIndicatorFilter) (int64, error) {
			return 1, nil
		},
	}

	// Return only one company, the other is missing
	companyRepo := &MockCompanyRepository{
		getCompaniesByBINs: func(_ context.Context, _ []string) (map[string]*company.Company, error) {
			return map[string]*company.Company{
				"123456789012": {BIN: "123456789012", NameRu: "Found Company"},
			}, nil
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		companyRepo,
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, count, err := service.GetFrequentCobidders(ctx, filter)

	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, 1, count)
	// First participant should be enriched
	assert.Equal(t, "Found Company", result[0].Participant1.NameRu)
	// Second participant should have just the BIN
	assert.Equal(t, "987654321098", result[0].Participant2.BIN)
	assert.Empty(t, result[0].Participant2.NameRu)
}

func TestService_GetAvailableYears_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	expectedYears := []int32{2024, 2023, 2022}

	repo := &MockRepository{
		getAvailableYears: func(_ context.Context) ([]int32, error) {
			return expectedYears, nil
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	years, err := service.GetAvailableYears(ctx)

	require.NoError(t, err)
	assert.Equal(t, expectedYears, years)
}

func TestService_GetAvailableYears_Error(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &MockRepository{
		getAvailableYears: func(_ context.Context) ([]int32, error) {
			return nil, errors.New("years error")
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	years, err := service.GetAvailableYears(ctx)

	require.Error(t, err)
	assert.Nil(t, years)
	assert.Contains(t, err.Error(), "years error")
}

func TestService_UpdateFrequentCobidder_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	reason := "Test reason"
	updateReq := common.UpdateRequest{
		Indicator:   export.IndicatorFrequentCobidders,
		IndicatorID: 1,
		Status:      common.Done,
		Login:       "test-user",
		CreatedAt:   time.Now(),
		Reason:      &reason,
	}

	repo := &MockRepository{
		updateFrequentCobidder: func(_ context.Context, req common.UpdateRequest) error {
			assert.Equal(t, updateReq.IndicatorID, req.IndicatorID)
			assert.Equal(t, updateReq.Status, req.Status)
			return nil
		},
	}

	telegramService := &MockTelegramService{
		notifyCloseIndicator: func(_ context.Context, req common.UpdateRequest) error {
			assert.Equal(t, updateReq.IndicatorID, req.IndicatorID)
			return nil
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		&MockConfigRepository{},
		telegramService,
		nil,
	)

	err := service.UpdateFrequentCobidder(ctx, updateReq)

	require.NoError(t, err)
}

func TestService_UpdateFrequentCobidder_RepositoryError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	updateReq := common.UpdateRequest{
		Indicator:   export.IndicatorFrequentCobidders,
		IndicatorID: 1,
		Status:      common.Done,
		Login:       "test-user",
		CreatedAt:   time.Now(),
	}

	repo := &MockRepository{
		updateFrequentCobidder: func(_ context.Context, _ common.UpdateRequest) error {
			return errors.New("update error")
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	err := service.UpdateFrequentCobidder(ctx, updateReq)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "update error")
}

func TestService_UpdateFrequentCobidder_TelegramError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	updateReq := common.UpdateRequest{
		Indicator:   export.IndicatorFrequentCobidders,
		IndicatorID: 1,
		Status:      common.Done,
		Login:       "test-user",
		CreatedAt:   time.Now(),
	}

	repo := &MockRepository{
		updateFrequentCobidder: func(_ context.Context, _ common.UpdateRequest) error {
			return nil
		},
	}

	telegramService := &MockTelegramService{
		notifyCloseIndicator: func(_ context.Context, _ common.UpdateRequest) error {
			return errors.New("telegram error")
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		&MockConfigRepository{},
		telegramService,
		nil,
	)

	err := service.UpdateFrequentCobidder(ctx, updateReq)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "telegram error")
}

func TestService_ProcessFrequentCobidders_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	threshold := 5.0

	configRepo := &MockConfigRepository{
		getBusinessConfig: func(_ context.Context) (serviceconfig.BusinessConfig, error) {
			return serviceconfig.BusinessConfig{
				FrequentCobiddersThreshold: threshold,
			}, nil
		},
	}

	repo := &MockRepository{
		processFrequentCobidders: func(_ context.Context, th float64) error {
			assert.InDelta(t, threshold, th, 0.0001)
			return nil
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		configRepo,
		&MockTelegramService{},
		nil,
	)

	err := service.ProcessFrequentCobidders(ctx)

	require.NoError(t, err)
}

func TestService_ProcessFrequentCobidders_ConfigError_UsesDefault(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	configRepo := &MockConfigRepository{
		getBusinessConfig: func(_ context.Context) (serviceconfig.BusinessConfig, error) {
			return serviceconfig.BusinessConfig{}, errors.New("config error")
		},
	}

	defaultCfg := serviceconfig.DefaultBusinessConfig()

	repo := &MockRepository{
		processFrequentCobidders: func(_ context.Context, th float64) error {
			// Should use default threshold when config errors
			assert.InDelta(t, defaultCfg.FrequentCobiddersThreshold, th, 0.0001)
			return nil
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		configRepo,
		&MockTelegramService{},
		nil,
	)

	err := service.ProcessFrequentCobidders(ctx)

	require.NoError(t, err)
}

func TestService_ProcessFrequentCobidders_ProcessError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &MockRepository{
		processFrequentCobidders: func(_ context.Context, _ float64) error {
			return errors.New("process error")
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	err := service.ProcessFrequentCobidders(ctx)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "process frequent cobidders")
	assert.Contains(t, err.Error(), "process error")
}

func TestService_ProcessFrequentCobidders3_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	threshold := 5.0

	configRepo := &MockConfigRepository{
		getBusinessConfig: func(_ context.Context) (serviceconfig.BusinessConfig, error) {
			return serviceconfig.BusinessConfig{
				FrequentCobiddersThreshold: threshold,
			}, nil
		},
	}

	repo := &MockRepository{
		processFrequentCobidders3: func(_ context.Context, th float64) error {
			assert.InDelta(t, threshold, th, 0.0001)
			return nil
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		configRepo,
		&MockTelegramService{},
		nil,
	)

	err := service.ProcessFrequentCobidders3(ctx)

	require.NoError(t, err)
}

func TestService_ProcessFrequentCobidders3_ProcessError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &MockRepository{
		processFrequentCobidders3: func(_ context.Context, _ float64) error {
			return errors.New("process error")
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	err := service.ProcessFrequentCobidders3(ctx)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "process frequent cobidders triples")
	assert.Contains(t, err.Error(), "process error")
}

func TestService_ProcessFrequentCobidders4_Success(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	threshold := 5.0

	configRepo := &MockConfigRepository{
		getBusinessConfig: func(_ context.Context) (serviceconfig.BusinessConfig, error) {
			return serviceconfig.BusinessConfig{
				FrequentCobiddersThreshold: threshold,
			}, nil
		},
	}

	repo := &MockRepository{
		processFrequentCobidders4: func(_ context.Context, th float64) error {
			assert.InDelta(t, threshold, th, 0.0001)
			return nil
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		configRepo,
		&MockTelegramService{},
		nil,
	)

	err := service.ProcessFrequentCobidders4(ctx)

	require.NoError(t, err)
}

func TestService_ProcessFrequentCobidders4_ProcessError(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	repo := &MockRepository{
		processFrequentCobidders4: func(_ context.Context, _ float64) error {
			return errors.New("process error")
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		&MockCompanyRepository{},
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	err := service.ProcessFrequentCobidders4(ctx)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "process frequent cobidders quadruples")
	assert.Contains(t, err.Error(), "process error")
}

func TestService_GetFrequentCobidders_WithParticipantCount3(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	filter := export.GetIndicatorFilter{
		Page:             1,
		Limit:            10,
		ParticipantCount: 3,
	}

	bin3 := "333333333333"
	cobidders := []analysis.FrequentCobidder{
		{
			ID:              1,
			ParticipantBIN1: "111111111111",
			ParticipantBIN2: "222222222222",
			ParticipantBIN3: &bin3,
		},
	}

	companies := map[string]*company.Company{
		"111111111111": {BIN: "111111111111", NameRu: "Company 1"},
		"222222222222": {BIN: "222222222222", NameRu: "Company 2"},
		"333333333333": {BIN: "333333333333", NameRu: "Company 3"},
	}

	repo := &MockRepository{
		getFrequentCobidders: func(_ context.Context, f export.GetIndicatorFilter) ([]analysis.FrequentCobidder, error) {
			assert.Equal(t, int32(3), f.ParticipantCount)
			return cobidders, nil
		},
		getTotalCount: func(_ context.Context, f export.GetIndicatorFilter) (int64, error) {
			assert.Equal(t, int32(3), f.ParticipantCount)
			return 1, nil
		},
	}

	companyRepo := &MockCompanyRepository{
		getCompaniesByBINs: func(_ context.Context, bins []string) (map[string]*company.Company, error) {
			result := make(map[string]*company.Company)
			for _, bin := range bins {
				if c, exists := companies[bin]; exists {
					result[bin] = c
				}
			}
			return result, nil
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		companyRepo,
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, count, err := service.GetFrequentCobidders(ctx, filter)

	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Len(t, result, 1)

	// Check all three participants are enriched
	assert.Equal(t, "Company 1", result[0].Participant1.NameRu)
	assert.Equal(t, "Company 2", result[0].Participant2.NameRu)
	assert.Equal(t, "Company 3", result[0].Participant3.NameRu)
}

func TestService_GetFrequentCobidders_WithParticipantCount4(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	filter := export.GetIndicatorFilter{
		Page:             1,
		Limit:            10,
		ParticipantCount: 4,
	}

	bin3 := "333333333333"
	bin4 := "444444444444"
	cobidders := []analysis.FrequentCobidder{
		{
			ID:              1,
			ParticipantBIN1: "111111111111",
			ParticipantBIN2: "222222222222",
			ParticipantBIN3: &bin3,
			ParticipantBIN4: &bin4,
		},
	}

	companies := map[string]*company.Company{
		"111111111111": {BIN: "111111111111", NameRu: "Company 1"},
		"222222222222": {BIN: "222222222222", NameRu: "Company 2"},
		"333333333333": {BIN: "333333333333", NameRu: "Company 3"},
		"444444444444": {BIN: "444444444444", NameRu: "Company 4"},
	}

	repo := &MockRepository{
		getFrequentCobidders: func(_ context.Context, f export.GetIndicatorFilter) ([]analysis.FrequentCobidder, error) {
			assert.Equal(t, int32(4), f.ParticipantCount)
			return cobidders, nil
		},
		getTotalCount: func(_ context.Context, f export.GetIndicatorFilter) (int64, error) {
			assert.Equal(t, int32(4), f.ParticipantCount)
			return 1, nil
		},
	}

	companyRepo := &MockCompanyRepository{
		getCompaniesByBINs: func(_ context.Context, bins []string) (map[string]*company.Company, error) {
			result := make(map[string]*company.Company)
			for _, bin := range bins {
				if c, exists := companies[bin]; exists {
					result[bin] = c
				}
			}
			return result, nil
		},
	}

	service := frequent_cobidders.NewService(
		repo,
		companyRepo,
		&MockConfigRepository{},
		&MockTelegramService{},
		nil,
	)

	result, count, err := service.GetFrequentCobidders(ctx, filter)

	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Len(t, result, 1)

	// Check all four participants are enriched
	assert.Equal(t, "Company 1", result[0].Participant1.NameRu)
	assert.Equal(t, "Company 2", result[0].Participant2.NameRu)
	assert.Equal(t, "Company 3", result[0].Participant3.NameRu)
	assert.Equal(t, "Company 4", result[0].Participant4.NameRu)
}
