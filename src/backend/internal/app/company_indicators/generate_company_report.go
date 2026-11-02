package companyindicators

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
)

func (impl *Implementation) GenerateCompanyReport(
	ctx context.Context,
	req *connect.Request[pb.GenerateCompanyReportRequest],
) (*connect.Response[pb.GenerateCompanyReportResponse], error) {
	const op = "company_indicators.Implementation.GenerateCompanyReport"

	command, err := toGenerateReportCommand(req.Msg)
	if err != nil {
		return nil, apperror.BadRequest(err, apperror.ReasonUnsupportedIndicator)
	}
	resp, err := impl.svc.GenerateCompanyReport(ctx, command)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonCompanyReportFailed,
			apperror.Internal,
		)
	}

	return connect.NewResponse(&pb.GenerateCompanyReportResponse{Url: resp.URL}), nil
}

func toGenerateReportCommand(request *pb.GenerateCompanyReportRequest) (companyindicatorsservice.GenerateReportCommand, error) {
	indicators := make([]companyindicatorsmodel.IndicatorType, 0)
	if request.GetBody() != nil {
		indicators = make([]companyindicatorsmodel.IndicatorType, 0, len(request.GetBody().GetIndicators()))
		for _, indicator := range request.GetBody().GetIndicators() {
			domainIndicator, supported := toDomainIndicatorType(indicator)
			if !supported {
				return companyindicatorsservice.GenerateReportCommand{}, errors.New("unsupported indicator")
			}
			indicators = append(indicators, domainIndicator)
		}
	}
	return companyindicatorsservice.GenerateReportCommand{
		BIN: request.GetBin(), Year: request.GetBody().GetYear(), Indicators: indicators,
	}, nil
}
