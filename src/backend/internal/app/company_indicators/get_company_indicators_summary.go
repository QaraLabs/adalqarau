package companyindicators

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
)

func (impl *Implementation) GetCompanyIndicatorsSummary(
	ctx context.Context,
	req *connect.Request[pb.GetCompanyIndicatorsSummaryRequest],
) (*connect.Response[pb.GetCompanyIndicatorsSummaryResponse], error) {
	const op = "company_indicators.Implementation.GetCompanyIndicatorsSummary"

	resp, err := impl.svc.GetCompanyIndicatorsSummary(
		ctx,
		companyindicatorsservice.GetCompanyIndicatorsSummaryRequest{
			BIN:  req.Msg.GetBin(),
			Year: req.Msg.GetYear(),
		},
	)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonCompanySummaryFailed,
			apperror.Internal,
		)
	}
	return connect.NewResponse(toProtoCompanyIndicatorsSummaryResult(resp)), nil
}
