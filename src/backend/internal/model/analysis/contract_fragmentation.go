package analysis

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_fragmentation/v1"
	"github.com/samber/lo"
)

type ContractFragmentation struct {
	ID                 int64
	CustomerBIN        string
	SupplierBIN        string
	Customer           company.Company
	Supplier           company.Company
	RefEnstruCode      string
	RefEnstruName      *string
	RefEnstruDesc      *string
	RefEnstruExtraDesc *string
	FaktTradeName      string
	RegionID           int32
	Year               int32
	MonthStart         int32
	MonthEnd           int32
	TotalSum           float64
	AvgMonthSum        float64
	MonthsCount        int32
	ContractCount      int32
	MonthSums          map[int32]float64
	Contracts          []ContractFragmentationContract
}

type ContractFragmentationContract struct {
	ID                int64                          `json:"id"`
	ContractNumberSys string                         `json:"contract_number_sys"`
	ContractDate      string                         `json:"contract_date"`
	ContractSum       float64                        `json:"contract_sum"`
	FaktSum           float64                        `json:"fakt_sum"`
	PaySum            float64                        `json:"pay_sum"`
	PayDate           string                         `json:"pay_date"`
	Payments          []ContractFragmentationPayment `json:"payments"`
}

type ContractFragmentationPayment struct {
	PayDate string  `json:"pay_date"`
	PaySum  float64 `json:"pay_sum"`
}

func (c *ContractFragmentation) ToProto() *pb.ContractFragmentation {
	return &pb.ContractFragmentation{
		Id:                 c.ID,
		Customer:           c.Customer.ToProtoCustomer(),
		Supplier:           c.Supplier.ToProtoSupplier(),
		RefEnstruCode:      c.RefEnstruCode,
		RefEnstruName:      c.RefEnstruName,
		RefEnstruDesc:      c.RefEnstruDesc,
		RefEnstruExtraDesc: c.RefEnstruExtraDesc,
		FaktTradeMethod:    c.FaktTradeName,
		RegionId:           c.RegionID,
		Year:               c.Year,
		MonthStart:         c.MonthStart,
		MonthEnd:           c.MonthEnd,
		TotalSum:           c.TotalSum,
		AvgMonthSum:        c.AvgMonthSum,
		MonthsCount:        c.MonthsCount,
		ContractCount:      c.ContractCount,
		MonthSums:          c.MonthSums,
		Contracts:          contractFragmentationContractsToProto(c.Contracts),
	}
}

func (c *ContractFragmentation) ToProtoSlice(
	items []ContractFragmentation,
) []*pb.ContractFragmentation {
	return lo.Map(items, func(item ContractFragmentation, _ int) *pb.ContractFragmentation {
		return item.ToProto()
	})
}

func contractFragmentationContractsToProto(
	items []ContractFragmentationContract,
) []*pb.ContractFragmentationContract {
	if len(items) == 0 {
		return nil
	}

	return lo.Map(
		items,
		func(item ContractFragmentationContract, _ int) *pb.ContractFragmentationContract {
			return &pb.ContractFragmentationContract{
				Id:                item.ID,
				ContractNumberSys: item.ContractNumberSys,
				ContractDate:      item.ContractDate,
				ContractSum:       item.ContractSum,
				FaktSum:           item.FaktSum,
				PaySum:            item.PaySum,
				PayDate:           item.PayDate,
				Payments:          contractFragmentationPaymentsToProto(item.Payments),
			}
		},
	)
}

func contractFragmentationPaymentsToProto(
	items []ContractFragmentationPayment,
) []*pb.ContractFragmentationPayment {
	if len(items) == 0 {
		return nil
	}

	return lo.Map(
		items,
		func(item ContractFragmentationPayment, _ int) *pb.ContractFragmentationPayment {
			return &pb.ContractFragmentationPayment{
				PayDate: item.PayDate,
				PaySum:  item.PaySum,
			}
		},
	)
}
