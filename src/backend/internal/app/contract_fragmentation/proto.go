package contractfragmentation

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_fragmentation/v1"
	"github.com/samber/lo"
)

func toProtoContractFragmentation(item analysis.ContractFragmentation) *pb.ContractFragmentation {
	return &pb.ContractFragmentation{
		Id:                 item.ID,
		Customer:           protomapping.ToProtoCustomer(item.Customer),
		Supplier:           protomapping.ToProtoSupplier(item.Supplier),
		RefEnstruCode:      item.RefEnstruCode,
		RefEnstruName:      item.RefEnstruName,
		RefEnstruDesc:      item.RefEnstruDesc,
		RefEnstruExtraDesc: item.RefEnstruExtraDesc,
		FaktTradeMethod:    item.FaktTradeName,
		RegionId:           item.RegionID,
		Year:               item.Year,
		MonthStart:         item.MonthStart,
		MonthEnd:           item.MonthEnd,
		TotalSum:           item.TotalSum,
		AvgMonthSum:        item.AvgMonthSum,
		MonthsCount:        item.MonthsCount,
		ContractCount:      item.ContractCount,
		MonthSums:          item.MonthSums,
		Contracts:          toProtoContractFragmentationContracts(item.Contracts),
	}
}

func toProtoContractFragmentations(items []analysis.ContractFragmentation) []*pb.ContractFragmentation {
	return lo.Map(items, func(item analysis.ContractFragmentation, _ int) *pb.ContractFragmentation {
		return toProtoContractFragmentation(item)
	})
}

func toProtoContractFragmentationContracts(
	items []analysis.ContractFragmentationContract,
) []*pb.ContractFragmentationContract {
	if len(items) == 0 {
		return nil
	}

	return lo.Map(
		items,
		func(item analysis.ContractFragmentationContract, _ int) *pb.ContractFragmentationContract {
			return &pb.ContractFragmentationContract{
				Id:                item.ID,
				ContractNumberSys: item.ContractNumberSys,
				ContractDate:      item.ContractDate,
				ContractSum:       item.ContractSum,
				FaktSum:           item.FaktSum,
				PaySum:            item.PaySum,
				PayDate:           item.PayDate,
				Payments:          toProtoContractFragmentationPayments(item.Payments),
			}
		},
	)
}

func toProtoContractFragmentationPayments(
	items []analysis.ContractFragmentationPayment,
) []*pb.ContractFragmentationPayment {
	if len(items) == 0 {
		return nil
	}

	return lo.Map(
		items,
		func(item analysis.ContractFragmentationPayment, _ int) *pb.ContractFragmentationPayment {
			return &pb.ContractFragmentationPayment{
				PayDate: item.PayDate,
				PaySum:  item.PaySum,
			}
		},
	)
}
