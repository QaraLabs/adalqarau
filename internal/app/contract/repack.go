package contract

import (
	pb "github.com/RomanVassilchenko/DACA/internal/api/contract"
	"github.com/RomanVassilchenko/DACA/internal/tools"

	"github.com/RomanVassilchenko/DACA/internal/models"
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
