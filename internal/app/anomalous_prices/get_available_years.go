package anomalous_prices

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/anomalous_prices/v1"
)

func (i *Implementation) GetAvailableYears(
	_ context.Context,
	_ *pb.GetAvailableYearsRequest,
) (*pb.GetAvailableYearsResponse, error) {
	// TODO: implement query to get distinct years from anomalous_prices table
	// For now return hardcoded years
	return &pb.GetAvailableYearsResponse{
		Years: []int32{2025, 2024, 2023, 2022, 2021, 2020, 2019, 2018, 2017, 2016},
	}, nil
}
