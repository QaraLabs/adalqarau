package companyindicators

import (
	"context"

	"connectrpc.com/connect"

	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetCompanyIndicators(
	ctx context.Context,
	req *connect.Request[pb.GetCompanyIndicatorsRequest],
) (*connect.Response[pb.GetCompanyIndicatorsResponse], error) {
	const op = "company_indicators.Implementation.GetCompanyIndicators"

	indicatorType, supported := toDomainIndicatorType(req.Msg.GetIndicatorType())
	if !supported {
		return nil, human_error.BadRequest(nil, "Неподдерживаемый тип индикатора")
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
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить индикаторы компании",
			human_error.Internal,
		)
	}
	return connect.NewResponse(toProtoCompanyIndicatorsResult(resp)), nil
}
