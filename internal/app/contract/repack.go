package contract

import (
	"strconv"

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
		LastContractUrl:            "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(diff.LastID, 10),
		FirstContractUrl:           "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(diff.FirstID, 10),
		CustomerBin:                diff.CustomerBIN,
		SupplierBin:                diff.SupplierBIN,
	}
}
