package anomalous_prices

import (
	"context"

	anomalous_prices "github.com/DACA-Project/daca-api/internal/pb/anomalous_prices/v1"
	shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	anomalouspricesrepo "github.com/DACA-Project/daca-api/internal/repository/anomalous_prices"
	serviceconfigrepo "github.com/DACA-Project/daca-api/internal/repository/serviceconfig"
	anomalouspricesservice "github.com/DACA-Project/daca-api/internal/service/anomalous_prices"
	"github.com/DACA-Project/daca-api/internal/tools/database"
)

type Service struct {
	anomalous_prices.UnimplementedAnomalousPricesServiceServer
	svc *anomalouspricesservice.Service
}

func NewService(pool database.DBPool) *Service {
	repo := anomalouspricesrepo.NewRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	svc := anomalouspricesservice.NewService(repo, configRepo)

	return &Service{svc: svc}
}

func (s *Service) GetAnomalousPrices(
	ctx context.Context,
	req *anomalous_prices.GetAnomalousPricesRequest,
) (*anomalous_prices.GetAnomalousPricesResponse, error) {
	page := int(req.GetPage())
	if page == 0 {
		page = 1
	}
	limit := int(req.GetLimit())
	if limit == 0 {
		limit = 20
	}

	var year *int
	if req.Year != nil {
		y := int(*req.Year)
		year = &y
	}

	var search *string
	if req.Search != nil {
		search = req.Search
	}

	var searchVariant *string
	if req.SearchVariant != nil {
		searchVariant = req.SearchVariant
	}

	var sortField, sortOrder *string
	if req.Sort != nil {
		sf := req.Sort.SortField
		sortField = &sf
		so := "DESC"
		if req.Sort.SortOrder == shared.SortOrder_SORT_ORDER_ASC {
			so = "ASC"
		}
		sortOrder = &so
	}

	var deviationType *int
	if req.DeviationType != nil {
		dt := int(*req.DeviationType)
		deviationType = &dt
	}

	params := anomalouspricesrepo.GetParams{
		Page:          page,
		Limit:         limit,
		Year:          year,
		Search:        search,
		SearchVariant: searchVariant,
		DeviationType: deviationType,
		SortField:     sortField,
		SortOrder:     sortOrder,
	}

	prices, totalCount, err := s.svc.GetAnomalousPrices(ctx, params)
	if err != nil {
		return nil, err
	}

	totalPages := (totalCount + limit - 1) / limit

	response := &anomalous_prices.GetAnomalousPricesResponse{
		Prices: make([]*anomalous_prices.AnomalousPrice, len(prices)),
		Page: &shared.PageDescriptor{
			CurrentPage:  int32(page),
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: int32(limit),
		},
	}

	for i, price := range prices {
		status := shared.IndicatorStatus(price.Status)
		response.Prices[i] = &anomalous_prices.AnomalousPrice{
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

func (s *Service) UpdateAnomalousPrice(
	ctx context.Context,
	req *anomalous_prices.UpdateAnomalousPriceRequest,
) (*anomalous_prices.UpdateAnomalousPriceResponse, error) {
	var reason *string
	if req.Reason != nil {
		reason = req.Reason
	}

	err := s.svc.UpdateStatus(ctx, req.Id, int(req.Status), reason)
	if err != nil {
		return nil, err
	}

	return &anomalous_prices.UpdateAnomalousPriceResponse{Success: true}, nil
}

func (s *Service) GetAvailableYears(
	ctx context.Context,
	req *anomalous_prices.GetAvailableYearsRequest,
) (*shared.Years, error) {
	// TODO: implement query to get distinct years from anomalous_prices table
	// For now return hardcoded years
	return &shared.Years{
		Years: []int32{2024, 2023, 2022, 2021, 2020, 2019, 2018, 2017, 2016},
	}, nil
}
