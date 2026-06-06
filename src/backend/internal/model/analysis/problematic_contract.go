package analysis

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/accelerated_payments/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

type ProblematicContract struct {
	ID                int64                  `json:"id"                           db:"id"`
	ContractNumberSys string                 `json:"contract_number_sys"          db:"contract_number_sys"`
	CrDate            string                 `json:"crdate"                       db:"crdate"`
	PayDate           string                 `json:"pay_date"                     db:"pay_date"`
	ActTypes          []string               `json:"act_types"                    db:"act_types"`
	PaySum            float64                `json:"pay_sum"`
	CustomerBIN       string                 `json:"customer_bin"                 db:"customer_bin"`
	SupplierBIN       string                 `json:"supplier_bin"                 db:"supplier_bin"`
	Customer          company.Company        `json:"customer"`
	Supplier          company.Company        `json:"supplier"`
	RegionID          int32                  `json:"region_id"                    db:"region_id"`
	Year              int32                  `json:"year"                         db:"year"`
	FaktTradeName     string                 `json:"fakt_trade_name"              db:"fakt_trade_name"`
	Status            common.IndicatorStatus `json:"status"`
	Reason            *string                `json:"reason,omitempty"`
	AssignedTo        *string                `json:"assigned_to,omitempty"`
	AssignedToName    *string                `json:"assigned_to_name,omitempty"`
	LastContractDate  *string                `json:"last_contract_date,omitempty"`
}

func (p *ProblematicContract) ToProto() *pb.AcceleratedPayment {
	return &pb.AcceleratedPayment{
		Id:                p.ID,
		ContractNumberSys: p.ContractNumberSys,
		Crdate:            p.CrDate,
		PayDate:           p.PayDate,
		ActTypes:          p.ActTypes,
		PaySum:            p.PaySum,
		Supplier:          p.Supplier.ToProtoSupplier(),
		Customer:          p.Customer.ToProtoCustomer(),
		RegionId:          p.RegionID,
		FaktTradeMethod:   p.FaktTradeName,
		Status:            pbshared.IndicatorStatus(p.Status),
		Reason:            p.Reason,
		AssignedTo:        p.AssignedTo,
		AssignedToName:    p.AssignedToName,
	}
}

func (p *ProblematicContract) ToProtoSlice(
	contracts []ProblematicContract,
) []*pb.AcceleratedPayment {
	if len(contracts) == 0 {
		return nil
	}

	pbContracts := make([]*pb.AcceleratedPayment, 0, len(contracts))
	for _, contract := range contracts {
		pbContracts = append(pbContracts, contract.ToProto())
	}
	return pbContracts
}
