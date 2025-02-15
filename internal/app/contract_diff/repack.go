package contract_diff

import (
	pb "github.com/DACA-Project/daca-api/internal/api/contract_diff"
	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	"github.com/DACA-Project/daca-api/internal/tools"

	"github.com/DACA-Project/daca-api/internal/models"
)

func repack(diff models.ContractDiff) *pb.ContractDiff {
	return &pb.ContractDiff{
		Id:                     diff.ID,
		LastId:                 diff.LastID,
		FirstId:                diff.FirstID,
		ContractSumDiffPercent: tools.Float64Value(diff.ContractSumDiffPercent),
		FaktSumDiffPercent:     tools.Float64Value(diff.FaktSumDiffPercent),
		CustomerBin:            diff.CustomerBIN,
		SupplierBin:            diff.SupplierBIN,
		Customer:               repackCustomer(diff.Customer),
		Supplier:               repackSupplier(diff.Supplier),
		RegionId:               diff.RegionID,
		FaktTradeMethod:        diff.FaktTradeName,
	}
}

func repackCustomer(customer models.Company) *pb_shared.Customer {
	return &pb_shared.Customer{
		Pid:      customer.PID,
		Bin:      customer.BIN,
		Name:     customer.NameRu,
		FullName: customer.FullNameRu,
	}
}

func repackSupplier(supplier models.Company) *pb_shared.Supplier {
	return &pb_shared.Supplier{
		Pid:      supplier.PID,
		Bin:      supplier.BIN,
		Name:     supplier.NameRu,
		FullName: supplier.FullNameRu,
	}
}
