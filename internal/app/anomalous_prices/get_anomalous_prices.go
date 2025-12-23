package anomalous_prices

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/anomalous_prices/v1"
	shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	anomalouspricesrepo "github.com/DACA-Project/daca-api/internal/repository/anomalous_prices"
)

func buildGetParams(req *pb.GetAnomalousPricesRequest) (anomalouspricesrepo.GetParams, int, int) {
	page := int(req.GetPage())
	if page == 0 {
		page = 1
	}
	limit := int(req.GetLimit())
	if limit == 0 {
		limit = 20
	}

	var year *int
	if reqYear := req.GetYear(); reqYear != 0 {
		y := int(reqYear)
		year = &y
	}

	var search *string
	if reqSearch := req.GetSearch(); reqSearch != "" {
		search = &reqSearch
	}

	var searchVariant *string
	if reqSearchVariant := req.GetSearchVariant(); reqSearchVariant != "" {
		searchVariant = &reqSearchVariant
	}

	var sortField, sortOrder *string
	if reqSort := req.GetSort(); reqSort != nil {
		sf := reqSort.GetSortField()
		sortField = &sf
		so := "DESC"
		if reqSort.GetSortOrder() == shared.SortOrder_SORT_ORDER_ASC {
			so = "ASC"
		}
		sortOrder = &so
	}

	var deviationType *int
	if reqDeviationType := req.GetDeviationType(); reqDeviationType != 0 {
		dt := int(reqDeviationType)
		deviationType = &dt
	}

	var status *int
	if reqStatus := req.GetStatus(); reqStatus != 0 {
		s := int(reqStatus)
		status = &s
	}

	return anomalouspricesrepo.GetParams{
		Page:          page,
		Limit:         limit,
		Year:          year,
		Search:        search,
		SearchVariant: searchVariant,
		DeviationType: deviationType,
		SortField:     sortField,
		SortOrder:     sortOrder,
		Status:        status,
	}, page, limit
}

func (i *Implementation) GetAnomalousPrices(
	ctx context.Context,
	req *pb.GetAnomalousPricesRequest,
) (*pb.GetAnomalousPricesResponse, error) {
	params, page, limit := buildGetParams(req)

	prices, totalCount, err := i.svc.GetAnomalousPrices(ctx, params)
	if err != nil {
		return nil, err
	}

	totalPages := (totalCount + limit - 1) / limit

	response := &pb.GetAnomalousPricesResponse{
		Prices: make([]*pb.AnomalousPrice, len(prices)),
		Page: &shared.PageDescriptor{
			CurrentPage:  int32(page),
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: int32(limit),
		},
	}

	for idx, price := range prices {
		status := shared.IndicatorStatus(price.Status)
		response.Prices[idx] = &pb.AnomalousPrice{
			Id:                  price.ID,
			ContractId:          price.ContractID,
			RefEnstruCode:       price.RefEnstruCode,
			RefEnstruName:       price.RefEnstruCode, // TODO: get actual name
			Unit:                price.RefUnitsCode,
			ActualPrice:         price.ActualPrice,
			MedianPrice:         price.MedianPrice,
			DeviationPercentage: price.DeviationPercentage,
			Customer: &shared.Customer{
				Bin:  price.CustomerBin,
				Name: price.CustomerBin, // TODO: fetch from company table
			},
			Supplier: &shared.Supplier{
				Bin:  price.SupplierBin,
				Name: price.SupplierBin, // TODO: fetch from company table
			},
			Year:   int32(price.Year),
			Status: status,
		}
	}

	return response, nil
}
