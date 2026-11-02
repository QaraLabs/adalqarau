package companyindicators

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
)

type rejectingGenerateService struct{ called bool }

func (s *rejectingGenerateService) GenerateCompanyReport(context.Context, companyindicatorsservice.GenerateReportCommand) (*companyindicatorsservice.GenerateReportResult, error) {
	s.called = true
	return nil, nil
}
func (*rejectingGenerateService) GetCompanyIndicators(context.Context, companyindicatorsservice.GetCompanyIndicatorsRequest) (*companyindicatorsservice.GetCompanyIndicatorsResult, error) {
	return nil, nil
}
func (*rejectingGenerateService) GetCompanyIndicatorsSummary(context.Context, companyindicatorsservice.GetCompanyIndicatorsSummaryRequest) (*companyindicatorsservice.GetCompanyIndicatorsSummaryResult, error) {
	return nil, nil
}
func (*rejectingGenerateService) ListFilterYears(context.Context) ([]int32, error) { return nil, nil }
func (*rejectingGenerateService) ListMyCompanyReports(context.Context) ([]companyindicatorsmodel.UserReportResult, error) {
	return nil, nil
}
func (*rejectingGenerateService) SearchCompanies(context.Context, companyindicatorsmodel.SearchCompaniesRequest) (*companyindicatorsmodel.SearchCompaniesResult, error) {
	return nil, nil
}

func TestGenerateCompanyReportRejectsUnknownTransportIndicator(t *testing.T) {
	t.Parallel()

	service := &rejectingGenerateService{}
	implementation := NewCompanyIndicatorsServiceServer(service)
	response, err := implementation.GenerateCompanyReport(t.Context(), connect.NewRequest(&pb.GenerateCompanyReportRequest{
		Bin: "123",
		Body: &pb.GenerateCompanyReportBody{
			Year: new(int32(2024)), Indicators: []pbshared.SortIndicator{pbshared.SortIndicator(999)},
		},
	}))

	require.Error(t, err)
	assert.Nil(t, response)
	assert.False(t, service.called)
	var appErr *apperror.Error
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.CategoryInvalidArgument, appErr.Category())
	assert.Equal(t, apperror.ReasonUnsupportedIndicator, appErr.Reason())
}
