package contract

import (
	pb "github.com/DACA-Project/daca-api/internal/api/contract"
	"github.com/DACA-Project/daca-api/internal/tools"

	"github.com/DACA-Project/daca-api/internal/models"
)

func repack(diff models.ContractDiff) *pb.ContractDiff {
	return &pb.ContractDiff{
		Id:                         diff.ID,
		LastId:                     diff.LastID,
		FirstId:                    diff.FirstID,
		ContractSumDiffPercent:     tools.Float64Value(diff.ContractSumDiffPercent),
		ContractSumWndsDiffPercent: tools.Float64Value(diff.ContractSumWndsDiffPercent),
		FaktSumDiffPercent:         tools.Float64Value(diff.FaktSumDiffPercent),
		FaktSumWndsDiffPercent:     tools.Float64Value(diff.FaktSumWndsDiffPercent),
		CalculatedAt:               diff.CalculatedAt,
		CustomerBin:                diff.CustomerBIN,
		SupplierBin:                diff.SupplierBIN,
	}
}
