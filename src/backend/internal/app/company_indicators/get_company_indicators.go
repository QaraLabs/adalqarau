package companyindicators

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
)

func (impl *Implementation) GetCompanyIndicators(
	ctx context.Context,
	req *connect.Request[pb.GetCompanyIndicatorsRequest],
) (*connect.Response[pb.GetCompanyIndicatorsResponse], error) {
	const op = "company_indicators.Implementation.GetCompanyIndicators"

	indicatorType, supported := toDomainIndicatorType(req.Msg.GetIndicatorType())
	if !supported {
		return nil, apperror.BadRequest(nil, apperror.ReasonUnsupportedIndicator)
	}
	var indicatorTypeFilter *companyindicatorsmodel.IndicatorType
	if indicatorType != companyindicatorsmodel.IndicatorUnspecified {
		indicatorTypeFilter = &indicatorType
	}

	resp, err := impl.svc.GetCompanyIndicators(ctx, companyindicatorsservice.GetCompanyIndicatorsRequest{
		BIN: req.Msg.GetBin(), Year: firstYear(req.Msg.GetCommonFilters().GetYears()),
		IndicatorType: indicatorTypeFilter,
		Page:          req.Msg.GetPagination().GetPage(), Limit: req.Msg.GetPagination().GetLimit(),
	})
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonCompanyIndicatorsFailed,
			apperror.Internal,
		)
	}
	return connect.NewResponse(toProtoCompanyIndicatorsResult(resp)), nil
}
