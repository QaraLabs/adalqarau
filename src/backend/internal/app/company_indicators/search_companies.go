package companyindicators

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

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
		code := connect.CodeInternal
		if errors.Is(err, companyindicatorsservice.ErrCompanySearchQueryTooShort) {
			code = connect.CodeInvalidArgument
		}
		return nil, fmt.Errorf("%s: %w", op, connect.NewError(code, err))
	}

	return connect.NewResponse(toProtoSearchCompaniesResult(resp)), nil
}
