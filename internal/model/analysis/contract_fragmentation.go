package analysis

import (
	"time"

	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"
	pb "github.com/DACA-Project/daca-api/internal/pb/contract_fragmentation/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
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
	Status             common.IndicatorStatus
	Reason             *string
	AssignedTo         *string
	AssignedToName     *string
	AssignedAt         *time.Time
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
	var assignedAt *timestamppb.Timestamp
	if c.AssignedAt != nil {
		assignedAt = timestamppb.New(*c.AssignedAt)
	}

	return &pb.ContractFragmentation{
		Id:                 c.ID,
		CustomerBin:        c.CustomerBIN,
		SupplierBin:        c.SupplierBIN,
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
		Status:             pbshared.IndicatorStatus(c.Status),
		Reason:             c.Reason,
		AssignedTo:         c.AssignedTo,
		AssignedToName:     c.AssignedToName,
		AssignedAt:         assignedAt,
		Contracts:          contractFragmentationContractsToProto(c.Contracts),
	}
}

func (c *ContractFragmentation) ToProtoSlice(
	items []ContractFragmentation,
) []*pb.ContractFragmentation {
	result := make([]*pb.ContractFragmentation, 0, len(items))
	for _, item := range items {
		result = append(result, item.ToProto())
	}
	return result
}

func contractFragmentationContractsToProto(
	items []ContractFragmentationContract,
) []*pb.ContractFragmentationContract {
	if len(items) == 0 {
		return nil
	}

	result := make([]*pb.ContractFragmentationContract, 0, len(items))
	for _, item := range items {
		result = append(result, &pb.ContractFragmentationContract{
			Id:                item.ID,
			ContractNumberSys: item.ContractNumberSys,
			ContractDate:      item.ContractDate,
			ContractSum:       item.ContractSum,
			FaktSum:           item.FaktSum,
			PaySum:            item.PaySum,
			PayDate:           item.PayDate,
			Payments:          contractFragmentationPaymentsToProto(item.Payments),
		})
	}
	return result
}

func contractFragmentationPaymentsToProto(
	items []ContractFragmentationPayment,
) []*pb.ContractFragmentationPayment {
	if len(items) == 0 {
		return nil
	}

	result := make([]*pb.ContractFragmentationPayment, 0, len(items))
	for _, item := range items {
		result = append(result, &pb.ContractFragmentationPayment{
			PayDate: item.PayDate,
			PaySum:  item.PaySum,
		})
	}
	return result
}
