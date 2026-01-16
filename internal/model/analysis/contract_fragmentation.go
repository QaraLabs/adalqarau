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
	ID             int64
	CustomerBIN    string
	SupplierBIN    string
	Customer       company.Company
	Supplier       company.Company
	RefEnstruCode  string
	FaktTradeName  string
	RegionID       int32
	Year           int32
	MonthStart     int32
	MonthEnd       int32
	TotalSum       float64
	AvgMonthSum    float64
	MonthsCount    int32
	ContractCount  int32
	MonthSums      map[int32]float64
	Status         common.IndicatorStatus
	Reason         *string
	AssignedTo     *string
	AssignedToName *string
	AssignedAt     *time.Time
}

func (c *ContractFragmentation) ToProto() *pb.ContractFragmentation {
	var assignedAt *timestamppb.Timestamp
	if c.AssignedAt != nil {
		assignedAt = timestamppb.New(*c.AssignedAt)
	}

	return &pb.ContractFragmentation{
		Id:              c.ID,
		CustomerBin:     c.CustomerBIN,
		SupplierBin:     c.SupplierBIN,
		Customer:        c.Customer.ToProtoCustomer(),
		Supplier:        c.Supplier.ToProtoSupplier(),
		RefEnstruCode:   c.RefEnstruCode,
		FaktTradeMethod: c.FaktTradeName,
		RegionId:        c.RegionID,
		Year:            c.Year,
		MonthStart:      c.MonthStart,
		MonthEnd:        c.MonthEnd,
		TotalSum:        c.TotalSum,
		AvgMonthSum:     c.AvgMonthSum,
		MonthsCount:     c.MonthsCount,
		ContractCount:   c.ContractCount,
		MonthSums:       c.MonthSums,
		Status:          pbshared.IndicatorStatus(c.Status),
		Reason:          c.Reason,
		AssignedTo:      c.AssignedTo,
		AssignedToName:  c.AssignedToName,
		AssignedAt:      assignedAt,
	}
}

func (c *ContractFragmentation) ToProtoSlice(items []ContractFragmentation) []*pb.ContractFragmentation {
	result := make([]*pb.ContractFragmentation, 0, len(items))
	for _, item := range items {
		result = append(result, item.ToProto())
	}
	return result
}
