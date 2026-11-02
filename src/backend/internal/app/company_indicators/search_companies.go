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

func (impl *Implementation) SearchCompanies(
	ctx context.Context,
	req *connect.Request[pb.SearchCompaniesRequest],
) (*connect.Response[pb.SearchCompaniesResponse], error) {
	const op = "company_indicators.Implementation.SearchCompanies"

	query := req.Msg.GetCommonFilters().GetSearch().GetCustomer()
	if query == "" {
		query = req.Msg.GetCommonFilters().GetSearch().GetCustomerBin()
	}

	resp, err := impl.svc.SearchCompanies(ctx, companyindicatorsmodel.SearchCompaniesRequest{
		Query:              query,
		IncludedIndicators: toDomainSearchIndicators(req.Msg.GetIndicators()),
		Sort:               toDomainCompanySearchSort(req.Msg.GetSort()),
		MinimumSignalCount: req.Msg.GetMinimumSignalCount(),
		Page:               req.Msg.GetPagination().GetPage(),
		Limit:              req.Msg.GetPagination().GetLimit(),
	})
	if err != nil {
		if errors.Is(err, companyindicatorsservice.ErrCompanySearchQueryTooShort) {
			return nil, apperror.Wrap(op, err, apperror.ReasonCompanySearchQueryTooShort, apperror.BadRequest)
		}
		return nil, apperror.Wrap(op, err, apperror.ReasonCompanySearchFailed, apperror.Internal)
	}

	return connect.NewResponse(toProtoSearchCompaniesResult(resp)), nil
}
